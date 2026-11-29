package machine

import (
	"bytes"
	"encoding/json"
	"maps"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/Sawmonabo/workbench/internal/jsonc"
	"github.com/Sawmonabo/workbench/internal/operation"
	"github.com/tailscale/hujson"
)

// terminalProfileGUID is the form Windows Terminal writes a profile's guid in.
var terminalProfileGUID = regexp.MustCompile(
	`^\{[0-9A-Fa-f]{8}-[0-9A-Fa-f]{4}-[0-9A-Fa-f]{4}-[0-9A-Fa-f]{4}-[0-9A-Fa-f]{12}\}$`,
)

// SetTerminalDefault returns existing, the text of a Windows Terminal
// settings.json, with its defaultProfile set to guid and nothing else changed:
// comments, key order, indentation, a byte order mark and line endings stay.
// A defaultProfile that already opens that profile counts as set, and
// existing itself is returned: its guid in any case, the name of the profile
// in the file's own list that has it, or name, the profile's name where it
// lives only in a fragment the file does not list ("" for none). Text that
// is blank, is not a JSON object with comments, repeats a key, or whose edit
// cannot be proven to change that one value is refused with a reason, and the
// caller leaves the file as it is.
func SetTerminalDefault(existing []byte, guid, name string) ([]byte, error) {
	if !terminalProfileGUID.MatchString(guid) {
		return nil, operation.Fail(
			operation.ExitInvalid,
			"terminal_settings",
			"the profile is not a Windows Terminal guid such as {00000000-0000-0000-0000-000000000000}",
		)
	}
	doc, have, err := readTerminalSettings(existing)
	if err != nil {
		return nil, err
	}
	if opensProfile(have, guid, name) {
		return existing, nil
	}
	body := bytes.TrimPrefix(existing, byteOrderMark)
	prefix := existing[:len(existing)-len(body)]
	root, _ := doc.Value.(*hujson.Object)
	lay := jsonc.RootLayout(doc, vscodeUnit)
	if index := jsonc.Index(root, "defaultProfile"); index >= 0 {
		err = jsonc.SetValue(&root.Members[index], lay, guid)
	} else {
		err = jsonc.AppendMember(root, lay, "defaultProfile", guid)
	}
	if err != nil {
		return nil, refuseTerminal("it could not be updated (" + oneLine(err.Error()) + ")")
	}
	want := maps.Clone(have)
	want["defaultProfile"] = guid
	edited := slices.Concat(prefix, doc.Pack())
	if !yieldsSettings(edited[len(prefix):], want) {
		return nil, refuseTerminal("the edit would change more than defaultProfile")
	}
	return edited, nil
}

// TerminalDefault is the defaultProfile of existing, a Windows Terminal
// settings.json, as JSON text, or "" when it has none or one that is not a
// string. It refuses what [SetTerminalDefault] refuses.
func TerminalDefault(existing []byte) (string, error) {
	_, have, err := readTerminalSettings(existing)
	if err != nil {
		return "", err
	}
	current, isString := have["defaultProfile"].(string)
	if !isString {
		return "", nil
	}
	// Written as Terminal writes it (see [jsonc.Marshal]), so a script that
	// puts it back gives the same bytes.
	text, err := jsonc.Marshal(current)
	return string(text), err
}

// TerminalLists is the profiles and color schemes of existing, a Windows
// Terminal settings.json, as standard JSON: {"profiles": [...], "schemes":
// [...]}, each entry as the file has it, in its order and with its own key
// order, without comments. A list the file does not have is empty. It
// refuses what [SetTerminalDefault] refuses, and a "profiles" (or its
// "list") or "schemes" that is not a list, which leaves nothing to carry
// over without a guess.
func TerminalLists(existing []byte) ([]byte, error) {
	doc, _, err := readTerminalSettings(existing)
	if err != nil {
		return nil, err
	}
	doc.Standardize()
	root, _ := doc.Value.(*hujson.Object)
	// "profiles" is an object with a "list", or the list itself.
	profiles, name := root, "profiles"
	if index := jsonc.Index(root, "profiles"); index >= 0 {
		if object, isObject := root.Members[index].Value.Value.(*hujson.Object); isObject {
			profiles, name = object, "list"
		}
	}
	lists := []byte(`{"profiles":`)
	for i, list := range []struct {
		in         *hujson.Object
		name, what string
	}{{profiles, name, "profiles"}, {root, "schemes", "color schemes"}} {
		if i > 0 {
			lists = append(lists, `,"schemes":`...)
		}
		entries := jsonc.Entries(list.in, list.name)
		switch {
		case entries != nil:
			lists = append(lists, hujson.Value{Value: entries}.Pack()...)
		case jsonc.Index(list.in, list.name) >= 0:
			return nil, refuseTerminal("its " + list.what + " are not a list")
		default:
			lists = append(lists, "[]"...)
		}
	}
	return append(lists, '}'), nil
}

// terminalRenamed is, by setting, the values Windows Terminal still reads
// under an older name and writes back under the one it uses now.
var terminalRenamed = map[string]map[string]string{
	"firstWindowPreference": {"persistedWindowLayout": "persistedLayoutAndContent"},
}

// terminalUnordered is the lists Windows Terminal writes back in an order of
// its own. An entry names its action by id, so the order says nothing.
var terminalUnordered = []string{"actions", "keybindings"}

// TerminalNormal is the settings of existing, a Windows Terminal
// settings.json, as one line of standard JSON that two files with the same
// settings share, whatever their layout. Terminal writes the file again, in
// its own layout, after it reads a value under an older name and whenever a
// setting is changed in its window, so the bytes Workbench wrote do not stay
// and comparing bytes would replace the file on every apply. Left out is
// only what such a rewrite changes: comments, a byte order mark, spacing and
// line endings, the order of an object's keys, the order of the lists in
// terminalUnordered, and a value's older name (terminalRenamed). Every other
// difference shows, the order of the profiles and color schemes included. It
// refuses what [SetTerminalDefault] refuses.
func TerminalNormal(existing []byte) ([]byte, error) {
	_, have, err := readTerminalSettings(existing)
	if err != nil {
		return nil, err
	}
	for name, renamed := range terminalRenamed {
		if value, isString := have[name].(string); isString {
			if current, was := renamed[value]; was {
				have[name] = current
			}
		}
	}
	for _, name := range terminalUnordered {
		list, isList := have[name].([]any)
		if !isList {
			continue
		}
		entries := make([]json.RawMessage, len(list))
		for i, entry := range list {
			if entries[i], err = json.Marshal(entry); err != nil {
				return nil, refuseTerminal(
					"its " + name + " could not be read (" + oneLine(err.Error()) + ")",
				)
			}
		}
		slices.SortFunc(entries, func(a, b json.RawMessage) int { return bytes.Compare(a, b) })
		have[name] = entries
	}
	normal, err := json.Marshal(have)
	if err != nil {
		return nil, refuseTerminal("it could not be read (" + oneLine(err.Error()) + ")")
	}
	return normal, nil
}

// readTerminalSettings parses a Windows Terminal settings.json, which is
// JSON with comments, into its document and its plain settings.
func readTerminalSettings(existing []byte) (hujson.Value, map[string]any, error) {
	body := bytes.TrimPrefix(existing, byteOrderMark)
	switch {
	case !utf8.Valid(body):
		return hujson.Value{}, nil, refuseTerminal("it is not valid UTF-8")
	case len(bytes.Trim(body, " \t\r\n")) == 0:
		// Terminal writes a fresh file in place of a blank one; this edits
		// only a file Terminal has written.
		return hujson.Value{}, nil, refuseTerminal("it is empty")
	}
	var have map[string]any
	doc, err := jsonc.DecodeObject(body, &have)
	if err != nil {
		return hujson.Value{}, nil, refuseTerminal(settingsReason(err))
	}
	return doc, have, nil
}

// opensProfile reports that the defaultProfile in settings opens the profile
// guid, which its fragment calls name. Terminal accepts a guid or a name, and
// a name means what the settings' own list calls it: the default is that
// guid, in any case; or the list has profiles of that name, every one of them
// with that guid; or the list has none of that name and does not give this
// profile another one, and it is name, which only the fragment holds.
func opensProfile(settings map[string]any, guid, name string) bool {
	current, isString := settings["defaultProfile"].(string)
	if !isString {
		return false
	}
	if strings.EqualFold(current, guid) {
		return true
	}
	// "profiles" is an object with a "list", or the list itself.
	profiles := settings["profiles"]
	if object, isObject := profiles.(map[string]any); isObject {
		profiles = object["list"]
	}
	list, _ := profiles.([]any)
	named, renamed := 0, false
	for _, entry := range list {
		profile, _ := entry.(map[string]any)
		listed, _ := profile["name"].(string)
		id, _ := profile["guid"].(string)
		switch {
		case listed == current && !strings.EqualFold(id, guid):
			return false
		case listed == current:
			named++
		case listed != "" && strings.EqualFold(id, guid):
			renamed = true
		}
	}
	return named > 0 || (name != "" && current == name && !renamed)
}

// refuseTerminal is a Terminal settings file Workbench leaves as it is, with
// the reason.
func refuseTerminal(reason string) error {
	return operation.Fail(operation.ExitBlocked, "terminal_settings", reason)
}

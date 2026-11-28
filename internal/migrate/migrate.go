// Package migrate holds Workbench's numbered, idempotent migrations: moves of
// files Workbench itself wrote outside its runtime folders into them, and
// deletes of the caches, logs (or a log's lines in an old format), locks,
// sockets and empty files it wrote and of an old copy whose new copy holds the
// same bytes, and 0005's move of the work tokens saved as machine answers into
// a new work.env, deleting them from machine.toml only once work.env holds
// them, 0006's rename of a step in machine.toml's saved choices, 0007's move
// of the costs and guard folders under agent/ inside the runtime folders, each
// swapped with a small file that stays at its old path until the machine
// restarts, and 0008's delete of the downloaded price lists once the ledger
// holds their prices. A move of another package's files is done by that
// package; this package holds the list, the check and run loop, and the run
// record.
package migrate

import (
	"context"
	"encoding/json"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/Sawmonabo/workbench/internal/agent/costs"
	"github.com/Sawmonabo/workbench/internal/display"
	"github.com/Sawmonabo/workbench/internal/operation"
)

// Status is where one migration stands.
type Status int

// The statuses. A held lock or an open ledger is no status: Run says so and
// fails, and the next apply tries again. The exception is 0007's folders: one
// a guard watcher or a costs import works in is moved by that watcher, or the
// next import, so 0007 is Done and says so.
const (
	Done       Status = iota // no old file the migration knows remains
	Pending                  // an old file exists and its new path does not, or a path can't be read
	Unfinished               // a stopped run left its marks
	Conflict                 // old and new data both exist, or old data can't be found
)

func (s Status) String() string {
	if s < Done || s > Conflict {
		return "Status(" + strconv.Itoa(int(s)) + ")"
	}
	return [...]string{"done", "pending", "unfinished", "conflict"}[s]
}

// Locations holds both sets of paths: the new ones from operation.Resolve and
// the old ones as the old code resolved them. A relative old value can't be
// found again; its location is "" and Notes says so.
type Locations struct {
	Home     string
	Runtime  operation.Paths
	Costs    costs.Paths
	OldCosts costs.OldPaths
	// OldCache is ${XDG_CACHE_HOME:-$HOME/.cache}, where the old startup files
	// saved the completion script; OldScriptCache is
	// ${CLAUDE_COSTS_CACHE:-$HOME/.cache/claude-costs}, the old script's cache.
	OldCache, OldScriptCache string
	Notes                    []string
}

// Migration is one numbered migration. Check changes nothing; what it found
// (see [Found]) says what a run would do, or, for a Done migration, what it
// found and leaves. A path it can't inspect counts as there, so nothing is
// called done that isn't: Check gives why as its refusal, and the run
// refuses the same way. Run finishes whatever is left, and
// running it twice only completes the remaining moves. Run returns the files,
// home-relative, it found and left because Workbench didn't write them, or,
// for a migration with Leaves, what Leaves turns into the text naming what it
// left and why.
type Migration struct {
	ID       string // "0001-costs-folders"; names it in the plan and output
	Title    string // "Move the costs files into Workbench's folders"
	Doing    string // "moving the costs files into Workbench's folders"
	What     string // one paragraph naming every path it touches
	Recovery string // how to undo it, for the plan
	Check    func(Locations) Found
	Run      func(context.Context, Locations) ([]string, error)
	Leaves   func(left []string) string // nil: Run's files are named with keeps
}

// registry lists every migration in number order. A released migration is
// never renumbered or removed; adding one is a numbered file and a line here.
var registry = []Migration{
	costsFolders,
	completionCache,
	oldCostsCache,
	oldGuardLog,
	WorkTokens,
	stepNames,
	AgentFolders,
	priceLists,
}

// OldLocationVariables are the variables the old locations were read from.
// The apply passes their names to its scripts as WORKBENCH_OLD_NAMES and each
// one that is set as WORKBENCH_OLD_<NAME>; home/.chezmoitemplates/old-locations.sh
// loops over the names and hands each value back under its own name to the
// installed workbench only.
var OldLocationVariables = []string{
	"XDG_DATA_HOME", "XDG_STATE_HOME", "XDG_CONFIG_HOME", "XDG_CACHE_HOME",
	"CLAUDE_COSTS_LEDGER", "CLAUDE_COSTS_STATE", "CLAUDE_COSTS_CACHE",
}

// IDs are the registry's IDs, which the apply passes to the installed binary
// as WORKBENCH_MIGRATIONS so it can say which ones it doesn't know.
func IDs() []string {
	ids := make([]string, len(registry))
	for i, m := range registry {
		ids[i] = m.ID
	}
	return ids
}

// Locate resolves both sets of paths. It reads paths only.
func Locate() (Locations, error) {
	c, err := operation.Resolve(operation.Options{ReadOnly: true})
	if err != nil {
		return Locations{}, err
	}
	l := Locations{
		Home:     c.Home,
		Runtime:  c.Paths,
		Costs:    costs.LocationsIn(c.Home, c.Paths),
		OldCosts: costs.OldLocations(c.Home),
	}
	l.Notes = append(l.Notes, l.OldCosts.Notes...)
	l.OldCache = l.shellDefault("XDG_CACHE_HOME", filepath.Join(c.Home, ".cache"))
	l.OldScriptCache = l.shellDefault(
		"CLAUDE_COSTS_CACHE",
		filepath.Join(c.Home, ".cache", "claude-costs"),
	)
	return l, nil
}

// shellDefault is [costs.ShellDefault], noting a relative value.
func (l *Locations) shellDefault(name, fallback string) string {
	path, relative := costs.ShellDefault(l.Home, name, fallback)
	if relative != "" {
		l.Notes = append(l.Notes, relative+": the files it names can't be found")
	}
	return path
}

// Found is what a migration's Check found: its status; Headline, one clause
// saying what a run would do, what it found and leaves, or what is wrong
// ("" for nothing); the body under it, what a headline of what is wrong or
// what stays needs said apart (why, and what to do); and, for a Pending one
// that reads a file it is refused or cannot read, Refusal, which a run gives
// the same way. The plan's warning, the migrate --dry-run line and a run's
// refusal draw the headline and the body; a probe line and a run's progress
// line say them in one line (see [Finding.Said]).
type Found struct {
	Status   Status
	Headline string
	operation.Body
	Refusal error
}

// Finding is one migration with what its Check found.
type Finding struct {
	Migration
	Found
}

// Said is the finding in one line: the headline and body (see
// [operation.Body.Sentence]), then the refusal.
func (f Finding) Said() string {
	said := f.Sentence(f.Headline)
	if f.Refusal == nil {
		return said
	}
	return strings.TrimPrefix(said+"; "+f.Refusal.Error(), "; ")
}

// Check runs every migration's Check, in number order.
func Check(l Locations) []Finding {
	findings := make([]Finding, len(registry))
	for i, m := range registry {
		findings[i] = Finding{m, m.Check(l)}
	}
	return findings
}

func due(f Finding) bool { return f.Status == Pending || f.Status == Unfinished }

// Run runs every migration with something to do, in number order, and says
// what it does through say, one line at a time: "checking", then for each
// migration "<ID>: <Doing>" and "<ID>: done", or "nothing to migrate". It
// checks first, and takes no lock when nothing has anything to do. Otherwise
// it holds [operation.Paths.MigrateLock], so one run moves files at a time,
// and checks again under it. A migration that can't finish says why and the
// others still run; the error then names those that didn't finish. wanted
// names the migrations the caller expects (see [Probe]); one this binary
// doesn't know is named, and the run then fails as blocked.
func Run(
	ctx context.Context,
	l Locations,
	wanted []string,
	say func(string),
	refusal func(error) string,
) error {
	say("checking")
	newer := unknown(wanted)
	for _, id := range newer {
		say(id + ": " + needsNewer)
	}
	findings := Check(l)
	if slices.ContainsFunc(findings, due) {
		release, held, err := operation.TryLock(l.Runtime.State, l.Runtime.MigrateLock())
		if operation.Category(err) != "" {
			// The lock's folder is refused, as its own refusal says.
			return err
		}
		if err != nil {
			return operation.Fail(
				operation.ExitBlocked,
				"busy",
				"The migration lock can't be taken",
				operation.Cause(err.Error()),
				operation.Line{Label: "next run", Text: "the next apply tries again"},
			)
		}
		if held {
			failed := conflicts(findings, say)
			say("another migration run is moving files")
			say("the next apply tries again")
			if len(failed) > 0 {
				return unfinished(failed)
			}
			return operation.Fail(
				operation.ExitBlocked,
				"busy",
				"Another migration run holds the lock",
			)
		}
		defer release()
		findings = Check(l)
	}
	failed := conflicts(findings, say)
	if !slices.ContainsFunc(findings, due) && len(failed) == 0 && len(newer) == 0 {
		say("nothing to migrate")
		return nil
	}
	for _, f := range findings {
		if !due(f) {
			continue
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := runOne(ctx, l, f, say, refusal); err != nil {
			failed = append(failed, Refused{Finding: f, Err: err})
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	switch {
	case len(failed) > 0:
		return unfinished(failed)
	case len(newer) > 0:
		return operation.Fail(operation.ExitBlocked, "migrate",
			strings.Join(newer, ", ")+" "+needsNewer,
			// Only a home apply runs the migrate step, so its apply line has
			// no --destination; the step is not told whether the apply had
			// --local-build, so the line is a release's apply.
			operation.WorkbenchFix("update"),
			operation.WorkbenchFix("apply"))
	}
	return nil
}

// conflicts says what each migration in conflict leaves, and returns them.
func conflicts(findings []Finding, say func(string)) []Refused {
	var refused []Refused
	for _, f := range findings {
		if f.Status == Conflict {
			say(f.ID + ": " + f.Said())
			refused = append(refused, Refused{Finding: f})
		}
	}
	return refused
}

// runOne runs one migration and says how it ended; the error is why it didn't
// finish.
func runOne(
	ctx context.Context,
	l Locations,
	f Finding,
	say func(string),
	refusal func(error) string,
) error {
	say(f.ID + ": " + f.Doing)
	left, err := f.Run(ctx, l)
	switch {
	case len(left) == 0:
	case f.Leaves != nil:
		say(f.ID + ": " + f.Leaves(left))
	default:
		say(f.ID + ": " + keeps(left))
	}
	if err != nil {
		for _, part := range Parts(err) {
			say(f.ID + ": " + refusal(part))
		}
		return err
	}
	say(f.ID + ": done")
	if err = markDone(l, f.ID); err != nil {
		say(f.ID + ": the migration record wasn't saved: " + err.Error())
	}
	return nil
}

// Refused is a migration a run didn't finish: Err is why, or nil for one in
// conflict, which its finding says.
type Refused struct {
	Finding
	Err error
}

// Conflict reports whether r waits for the owner: it was in conflict, or
// its run was refused as one.
func (r Refused) Conflict() bool {
	return r.Err == nil || operation.ExitCode(r.Err) == operation.ExitConflict
}

// NotFinished is the error of a run some migrations didn't finish, with each
// of them (see [Refused]). A conflict waits for the owner, who must deal
// with each file the output named as it says, and ends the run as one
// (exit 4); anything else the next apply tries again (exit 3).
type NotFinished struct {
	Refused []Refused
	summary error
}

func (u *NotFinished) Error() string { return u.summary.Error() }

func (u *NotFinished) Unwrap() error { return u.summary }

func unfinished(refused []Refused) error {
	ids := make([]string, len(refused))
	conflict := false
	for i, r := range refused {
		ids[i] = r.ID
		conflict = conflict || r.Conflict()
	}
	names := strings.Join(ids, ", ")
	summary := operation.Fail(operation.ExitBlocked, "migrate", names+" didn't finish",
		operation.Cause("the output above says why"),
		nextRun(refused))
	if conflict {
		summary = operation.Fail(operation.ExitConflict, "conflict", names+" can't finish",
			operation.Cause("the output above says what each leaves and how to clear it"))
	}
	return &NotFinished{Refused: refused, summary: summary}
}

// Sentence is a refusal as one progress line, with its cause and fix: for a
// run whose progress lines are all it prints of a refusal, the apply's step.
func Sentence(err error) string { return strings.Join(strings.Fields(err.Error()), " ") }

// Headline is a refusal's headline alone: for a run that shows each refusal
// afterwards with its cause and fix lines, workbench migrate.
func Headline(err error) string {
	headline, _ := operation.Explained(err)
	return headline
}

// NextRun says when the migrations u names run again: at the next apply,
// which for one whose refusal gives fix lines is the one after they are done.
func (u *NotFinished) NextRun() operation.Line {
	return nextRun(u.Refused)
}

func nextRun(refused []Refused) operation.Line {
	text := "the next apply tries again"
	for _, r := range refused {
		if r.Err == nil {
			continue
		}
		for _, part := range Parts(r.Err) {
			if _, body := operation.Explained(part); len(body.Fix) > 0 {
				text = "the next apply tries again, once the fixes above are done"
			}
		}
	}
	return operation.Line{Label: "next run", Text: text}
}

// Parts is err as the refusals it joins (see [errors.Join]), each as it was
// joined, or err alone.
func Parts(err error) []error {
	joined, ok := err.(interface{ Unwrap() []error })
	if !ok {
		return []error{err}
	}
	var parts []error
	for _, part := range joined.Unwrap() {
		parts = append(parts, Parts(part)...)
	}
	return parts
}

// needsNewer is what is said of a migration the installed binary doesn't know.
const needsNewer = "needs a newer installed workbench"

// unknown are the IDs in wanted that this binary's registry doesn't hold.
func unknown(wanted []string) []string {
	return slices.DeleteFunc(slices.Clone(wanted), func(id string) bool {
		return slices.Contains(IDs(), id)
	})
}

// keeps is the text naming the files a migration leaves because Workbench
// didn't write them, "" when there are none.
func keeps(names []string) string {
	switch len(names) {
	case 0:
		return ""
	case 1:
		return "keeps " + names[0] + " (Workbench didn't write it)"
	}
	return "keeps " + strings.Join(names, ", ") + " (Workbench didn't write them)"
}

// Probe is what `workbench migrate --probe` prints for the apply's plan: one
// "migrations: <ID>: <paths>" line per migration with something to do,
// "migrations: ? …" for one that conflicts or that this binary doesn't know
// (wanted names the planning binary's migrations, from WORKBENCH_MIGRATIONS),
// "migrations: = 0005-work-tokens: …" when 0005 has nothing to run but asks
// the owner to delete the tokens, or the one line "migrations: = none to run".
// No line holds "; ", which the plan uses to join one step's lines: a
// detail's own "; ", such as a refused read's advice, is written ", ".
func Probe(l Locations, wanted []string) []string {
	var lines []string
	for _, f := range Check(l) {
		detail := strings.ReplaceAll(f.Said(), "; ", ", ")
		switch {
		case due(f):
			lines = append(lines, "migrations: "+f.ID+": "+detail)
		case f.Status == Conflict:
			lines = append(lines, "migrations: ? "+f.ID+": "+detail)
		case f.ID == WorkTokens.ID && detail != "":
			lines = append(lines, "migrations: = "+f.ID+": "+detail)
		}
	}
	for _, id := range unknown(wanted) {
		lines = append(lines, "migrations: ? "+id+" "+needsNewer+" (workbench update)")
	}
	if len(lines) == 0 {
		return []string{"migrations: = none to run"}
	}
	return lines
}

// Plan is what `workbench migrate` asks approval for: one fixed effect
// per migration with something to do, named by its ID and described by the
// paths it moves or deletes, and Workbench's folders they move into as an
// input, so the digest changes when either does. A migration in conflict is
// a warning.
func Plan(scope operation.Scope, l Locations, findings []Finding) operation.Plan {
	folders := strings.Join(
		[]string{l.Runtime.Config, l.Runtime.Data, l.Runtime.State, l.Runtime.Cache},
		"\n",
	)
	plan := operation.Plan{
		Scope: scope,
		Inputs: []operation.Input{
			{Name: "folders", Digest: operation.SHA256Hex([]byte(folders))},
		},
		Edits:         []operation.Edit{},
		Prerequisites: []operation.Warning{},
		Effects:       []operation.Effect{},
		RecoveryLimits: []string{
			"Migrations are not checkpointed",
			"Their moves keep every ledger row and every other file's bytes",
			"They delete only caches, logs, locks, sockets and empty files Workbench wrote",
			"From a log they delete only its old-format lines",
			"They delete an old copy only when its new copy holds the same bytes",
			"Migration 0007 moves each folder whole, in one swap",
			"A small file stays at each folder's old path until the machine restarts",
			"Migration 0005 deletes the work tokens from machine.toml only once work.env holds them",
			"Migration 0005 never replaces an existing work.env",
		},
		Complete: true,
	}
	for _, f := range findings {
		switch {
		case due(f):
			plan.Effects = append(plan.Effects, operation.Effect{
				Name:        f.ID,
				Description: f.Said(),
				Privilege:   "user",
				Recovery:    f.Recovery,
				Title:       f.Title,
				Summary:     f.Said(),
				What:        f.What,
				RunsAs:      "you",
				Fixed:       true,
				Checked:     true,
			})
		case f.Status == Conflict:
			plan.Warnings = append(plan.Warnings, operation.Warning{
				Message: f.ID + ": " + f.Headline,
				Body:    f.Body,
			})
		}
	}
	return plan
}

// record is migrations.json in Workbench's state folder: when each migration
// reached Done in a `workbench migrate` or apply run. Only `workbench migrate`
// reads it, to say when; correctness never depends on it.
type record struct {
	SchemaVersion int               `json:"schema_version"`
	Done          map[string]string `json:"done"`
}

func recordPath(l Locations) string { return filepath.Join(l.Runtime.State, "migrations.json") }

// readRecord reads the record; a missing one is empty. One it can't read, or
// of a schema version other than 1, is empty too, with an error, so a run
// never replaces it.
func readRecord(l Locations) (record, error) {
	empty := record{SchemaVersion: 1, Done: map[string]string{}}
	data, found, err := operation.ReadPrivateRecord(recordPath(l), 1<<20, "the migration record")
	if !found || err != nil {
		return empty, err
	}
	var r record
	if operation.DecodeStrict(data, &r) != nil || r.SchemaVersion != 1 || r.Done == nil {
		return empty, operation.Fail(
			operation.ExitInvalid,
			"record",
			display.PathFrom(l.Home, recordPath(l))+" is not a schema 1 migration record",
			operation.Kept("the record as it is"),
		)
	}
	return r, nil
}

// DoneAt is when the record says id reached Done, on this machine's clock
// ("Oct 14 6:33 PM", see [display.DayTime]), "" when it doesn't say.
func DoneAt(l Locations, id string) string {
	r, _ := readRecord(l)
	at, err := time.Parse(time.RFC3339, r.Done[id])
	if err != nil {
		return ""
	}
	return at.Local().Format(display.DayTime)
}

// markDone records id as done in the migration record, the state folder's
// migrations.json, deleting first the temporary files killed writes left in
// that folder (see [operation.RemoveStaleWrites]).
func markDone(l Locations, id string) error {
	r, err := readRecord(l)
	if err != nil {
		return err
	}
	r.Done[id] = time.Now().UTC().Format(time.RFC3339)
	data, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	if _, err = operation.PrivateDirectory(l.Runtime.State, ""); err != nil {
		return err
	}
	operation.RemoveStaleWrites(l.Runtime.State)
	return operation.ReplacePrivateFile(recordPath(l), append(data, '\n'))
}

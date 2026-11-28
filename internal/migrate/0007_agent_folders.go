package migrate

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"

	"github.com/Sawmonabo/workbench/internal/agent/costs"
	"github.com/Sawmonabo/workbench/internal/agent/guard"
	"github.com/Sawmonabo/workbench/internal/display"
	"github.com/Sawmonabo/workbench/internal/operation"
	"github.com/Sawmonabo/workbench/internal/platform"
)

// AgentFolders moves the costs folders of the data and state folders and the
// guard folder of the state folder under agent/, the path of the commands
// that keep them. The moves belong to internal/agent/costs and
// internal/agent/guard, whose entries also move them by themselves, each when
// it holds the folder's lock (see [costs.MoveAgentFolders] and [guard.Move]);
// this migration looks at where each folder stands, runs those moves, waiting
// about 100 ms for a lock an entry asking about it holds for an instant (see
// [costs.MigrateMoveAgentFolders] and [guard.MigrateMove]), and clears an old
// folder left beside one already in use.
var AgentFolders = Migration{
	ID:    "0007-agent-folders",
	Title: "Move the costs and guard folders under agent/",
	Doing: "moving the costs and guard folders under agent/",
	What: "Moves costs/ in Workbench's data folder (the ledger and its price lists) and " +
		"costs/ and guard/ in its state folder (the costs import log and lock, and the agent " +
		"guard's notes, log, lock and socket) to agent/costs/ and agent/guard/ beside them. " +
		"Each folder moves whole, in one swap with a small file that stays at its old path " +
		"until the machine restarts, so a process of the release before fails there instead " +
		"of making a new, empty folder. A folder a guard watcher or a costs import is working " +
		"in stays, and that watcher, or the next import, moves it. On a file system that " +
		"can't swap two names the folders stay and are used where they are. From an old " +
		"folder beside one already in use it deletes the logs, output files, locks, sockets, " +
		"downloaded price lists and empty folders, then the folder once it is empty; anything " +
		"else, such as a ledger or a note, stays, and is named.",
	Recovery: "each folder moves whole, and what it deletes beside one in use is made again",
	Check: func(l Locations) Found {
		found := Found{Status: Done}
		var actions []string
		for _, s := range inspectAgentFolders(l) {
			if s.due() {
				found.Status = Pending
			}
			if s.standing == refused && found.Refusal == nil {
				// The first folder refused is said as its refusal, with its
				// cause and fix; any other is named in its lines.
				found.Refusal = s.err
				continue
			}
			action, lines := s.said(l.Home)
			if action != "" {
				actions = append(actions, action)
			}
			found.Lines = append(found.Lines, lines...)
		}
		found.Headline = strings.Join(actions, " and ")
		return found
	},
	Run: func(_ context.Context, l Locations) ([]string, error) {
		// A move whose only failure is a file system that can't swap two
		// names leaves its folders in use where they are: that is no error,
		// and the run says why they stay. Check can't tell it before a move
		// tried, as an overlay file system refuses only a folder of a lower
		// layer; the move marks that folder (see [operation.MoveFolder]), so
		// Check, and every entry, says from then on that it stays.
		var errs []error
		_, costsErr := costs.MigrateMoveAgentFolders(l.Home, l.Runtime)
		costsRefused := errors.Is(costsErr, platform.ErrSwapUnsupported)
		if costsErr != nil && !costsRefused {
			errs = append(errs, costsErr)
		}
		_, guardErr := guard.MigrateMove(l.Runtime.State)
		guardRefused := errors.Is(guardErr, platform.ErrSwapUnsupported)
		if guardErr != nil && !guardRefused {
			old, root, _ := guard.Folder(l.Runtime.State)
			errs = append(errs, fmt.Errorf("moving %s to %s: %w",
				display.PathFrom(l.Home, old), display.PathFrom(l.Home, root), guardErr))
		}
		failed := len(errs) > 0
		var left []string
		for _, s := range inspectAgentFolders(l) {
			if s.standing == besideNew {
				if err := s.clear(); err != nil {
					errs = append(errs, err)
				}
				s = s.inspect()
			}
			// Every folder of a move that only met refusals was tried, so
			// one still free to move is one its file system refused and
			// that could not take the mark.
			if s.standing == movable && (s.guard && guardRefused || !s.guard && costsRefused) {
				s.standing = noSwap
			}
			switch {
			case s.standing == unread:
				errs = append(errs, s.err)
			case s.standing == refused && operation.IsFolder(s.new):
				// Beside a folder in use nothing moves it, so no move said why.
				errs = append(errs, s.err)
			case s.standing == movable && !failed:
				// Its lock was free a moment ago and taken when the move tried it.
				errs = append(errs, operation.Fail(
					operation.ExitBlocked,
					"busy",
					display.PathFrom(l.Home, s.old)+" didn't move",
					operation.Line{Label: "next run", Text: "the next apply tries again"},
				))
			case s.standing == refused && saidBy(errs, s.err):
				// The move that met this refusal already says it.
			case s.standing != movable:
				action, lines := s.said(l.Home)
				if t := (operation.Body{Lines: lines}).Sentence(action); t != "" {
					left = append(left, t)
				}
			}
		}
		return left, errors.Join(errs...)
	},
	Leaves: func(left []string) string { return strings.Join(left, "; ") },
}

// saidBy reports whether one of errs is the refusal err: the same headline.
func saidBy(errs []error, err error) bool {
	headline, _ := operation.Explained(err)
	for _, said := range errs {
		for _, part := range Parts(said) {
			if h, _ := operation.Explained(part); h == headline {
				return true
			}
		}
	}
	return false
}

// AgentFoldersLeft is doctor's line for 0007: the old folders that stay, each
// named as Check names it, as a headline of what a run does with them and
// the lines that say what stays and why, both empty when none does, and the
// line's status: pending while a run has something to do, conflict when an
// old folder keeps files beside the folder in use, and skipped when a watcher
// or an import works in one or its file system can't swap two names, which
// needs nothing done.
func AgentFoldersLeft(l Locations) (operation.Status, string, operation.Body) {
	status := operation.StatusSkipped
	var actions []string
	var body operation.Body
	for _, s := range inspectAgentFolders(l) {
		action, lines := s.said(l.Home)
		if action == "" && len(lines) == 0 {
			continue
		}
		if action != "" {
			actions = append(actions, action)
		}
		body.Lines = append(body.Lines, lines...)
		switch {
		case s.due():
			status = operation.StatusPending
		case s.standing == besideNew && status != operation.StatusPending:
			status = operation.StatusConflict
		}
	}
	return status, strings.Join(actions, " and "), body
}

// agentFolder is one folder 0007 moves: its old path, its path under agent/,
// the lock a process working in it at its old path holds ("" when none can),
// and that process, for the text.
type agentFolder struct {
	old, new, lock string
	guard          bool
}

// agentFolderPaths are the folders 0007 moves, in the order it moves them:
// the costs data folder, the costs state folder, then the guard folder.
func agentFolderPaths(l Locations) []agentFolder {
	moves, lock := costs.AgentFolders(l.Runtime)
	old, root, watchLock := guard.Folder(l.Runtime.State)
	return []agentFolder{
		{old: moves[0][0], new: moves[0][1], lock: lock},
		{old: moves[1][0], new: moves[1][1], lock: lock},
		{old: old, new: root, lock: watchLock, guard: true},
	}
}

// standing is where one old folder stands.
type standing int

const (
	moved     standing = iota // no folder at the old path
	movable                   // a run moves it
	inUse                     // a watcher or an import works in it, and moves it
	noSwap                    // its file system can't swap two names, so it stays in use
	besideNew                 // a folder is in use at the new path
	unread                    // it, or a folder in it, can't be read
	refused                   // others can write in it, so nothing in it is used
)

// folderState is what [agentFolder.inspect] found. For a folder beside the
// one in use, gone lists what a run deletes from it, in the order it does,
// and stays the rest.
type folderState struct {
	agentFolder
	standing    standing
	gone, stays []string
	err         error
}

func inspectAgentFolders(l Locations) []folderState {
	var states []folderState
	for _, f := range agentFolderPaths(l) {
		states = append(states, f.inspect())
	}
	return states
}

// inspect says where the folder stands. It writes nothing; to tell a folder
// a watcher or an import works in, it tries that process's lock without
// waiting (see [operation.LockHeld]). A folder with no folder at its new path
// whose file system can't swap it stays where it is whether or not a watcher
// or an import works in it, which then never moves it either (see
// [operation.CanMoveFolder]). An old folder others can write in is refused,
// whether it would move or is beside the folder in use, so a run neither moves
// it nor deletes from it.
func (f agentFolder) inspect() folderState {
	s := folderState{agentFolder: f}
	_, swapErr := operation.CanMoveFolder(f.old, f.new)
	switch {
	case !operation.IsFolder(f.old):
		s.standing = moved
	case swapErr != nil && !errors.Is(swapErr, platform.ErrSwapUnsupported):
		s.standing, s.err = refused, swapErr
	case errors.Is(swapErr, platform.ErrSwapUnsupported):
		s.standing = noSwap
	case f.lock != "" && operation.IsLockHeld(f.lock):
		s.standing = inUse
	case operation.IsFolder(f.new):
		s.standing = besideNew
		if s.err = operation.CheckPrivateDirectory(
			filepath.Dir(f.old),
			filepath.Base(f.old),
		); s.err != nil {
			s.standing = refused
		} else if s.gone, s.stays, s.err = sortOut(
			f.old,
		); s.err != nil {
			s.standing = unread
		}
	default:
		s.standing = movable
	}
	return s
}

// due reports whether a run has something to do with the folder. A lock is
// no reason by itself: a guard hook that moves an old folder makes one in it
// (see [guard.Move]).
func (s folderState) due() bool {
	switch s.standing {
	case movable, unread, refused:
		return true
	case besideNew:
		return len(s.stays) == 0 || slices.ContainsFunc(s.gone, func(path string) bool {
			return filepath.Ext(path) != ".lock"
		})
	case moved, inUse, noSwap:
	}
	return false
}

// said is what Check says of the folder, home-relative: what a run does
// with it, one action of the headline, or the lines that say what stays and
// why; both empty once it has moved.
func (s folderState) said(home string) (string, []operation.Line) {
	old, root := display.PathFrom(home, s.old), display.PathFrom(home, s.new)
	leaves := func(text string) operation.Line { return operation.Line{Label: "leaves", Text: text} }
	switch s.standing {
	case movable:
		return "moves " + old + " to " + root, nil
	case unread:
		return operation.Unread(home, s.old, s.err), nil
	case refused:
		headline, _ := operation.Explained(s.err)
		return "", []operation.Line{leaves(old + " where it is"), operation.Cause(headline)}
	case noSwap:
		return "", []operation.Line{
			leaves(old + " in use where it is (its file system can't swap two names)"),
		}
	case inUse:
		who := "an import"
		if s.guard {
			who = "a watcher"
		}
		switch {
		case operation.IsFolder(s.new):
			return "", []operation.Line{
				leaves(old + " beside " + root + " while " + who + " works in it"),
			}
		case s.guard:
			return "", []operation.Line{
				leaves(old + " to the watcher running in it"),
				{
					Label: "then",
					Text:  "once it ends, the next watcher, guard hook or migrate run moves it to " + root,
				},
			}
		}
		return "", []operation.Line{
			leaves(old + " to the import running in it"),
			{Label: "then", Text: "the next import moves it to " + root},
		}
	case besideNew:
		return s.sorted(old, root)
	case moved:
	}
	return "", nil
}

// sorted is what Check says of an old folder beside the one in use: what a
// run deletes from it, and the lines naming what it keeps there and why.
func (s folderState) sorted(old, root string) (string, []operation.Line) {
	var parts []string
	if s.due() {
		var names []string
		for _, path := range s.gone {
			switch {
			case path == s.old:
			case operation.IsFolder(path):
				names = append(names, "the empty folder "+s.inside(path))
			default:
				names = append(names, s.inside(path))
			}
		}
		if len(names) > 0 {
			parts = append(parts, "deletes "+strings.Join(names, ", ")+" from "+old)
		}
		if len(s.stays) == 0 {
			parts = append(parts, "removes "+old+" once it is empty")
		}
	}
	var lines []operation.Line
	if len(s.stays) > 0 {
		kept := make([]string, len(s.stays))
		for i, path := range s.stays {
			kept[i] = s.inside(path)
		}
		lines = append(lines,
			operation.Line{Label: "keeps", Text: strings.Join(kept, ", ") + " in " + old},
			operation.Cause("nothing is merged into "+root+", the folder in use"))
	}
	return strings.Join(parts, " and "), lines
}

// inside is path relative to the old folder.
func (s folderState) inside(path string) string {
	if rel, err := filepath.Rel(s.old, path); err == nil {
		return rel
	}
	return path
}

// sortOut sorts what the folder at path holds into what a run deletes from an
// old folder beside the one in use and what stays. gone lists the logs and
// output files (.log, .err and their .1 copies), locks (.lock), sockets and
// downloaded price lists (rates-official.json), and each folder those leave
// empty after its files, ending with path itself when nothing stays. A link
// is never followed: it stays.
func sortOut(path string) (gone, stays []string, err error) {
	entries, err := os.ReadDir(path)
	if err != nil {
		return nil, nil, err
	}
	for _, entry := range entries {
		child := filepath.Join(path, entry.Name())
		switch {
		case entry.IsDir():
			g, s, err := sortOut(child)
			if err != nil {
				return nil, nil, err
			}
			gone, stays = append(gone, g...), append(stays, s...)
		case entry.Type()&fs.ModeSocket != 0, entry.Type().IsRegular() && deletable(entry.Name()):
			gone = append(gone, child)
		default:
			stays = append(stays, child)
		}
	}
	if len(stays) == 0 {
		gone = append(gone, path)
	}
	return gone, stays, nil
}

// deletable reports whether a file of that name in an old folder is one a
// run deletes (see sortOut).
func deletable(name string) bool {
	switch filepath.Ext(strings.TrimSuffix(name, ".1")) {
	case ".log", ".err", ".lock":
		return true
	}
	return name == "rates-official.json"
}

// clear deletes from an old folder beside the one in use what sortOut lists
// to go, holding the lock of the process that would work in it (a guard
// watcher or a costs import), so none starts there meanwhile and finds its
// lock, log or socket deleted under it. It holds that lock shared (see
// [operation.TryLockInShared]): the process takes it exclusively, which the
// shared lock refuses, while an entry asking whether one works in the old
// folder asks with a shared lock too and is not refused, so it never takes
// clear for that process. A pre hook asking meanwhile therefore writes its
// note in the guard folder in use, at the new path, and starts a watcher
// there when none runs, and a costs entry works in the costs folders in use.
// When a process holds that lock, clear deletes nothing. A folder something
// was added to meanwhile stays.
func (s folderState) clear() error {
	if s.lock != "" {
		lock, held, err := operation.TryLockInShared(s.lock)
		switch {
		case errors.Is(err, fs.ErrNotExist), errors.Is(err, syscall.ENOTDIR):
		case err != nil:
			return err
		case held:
			return nil
		default:
			defer func() { _ = lock.Close() }()
		}
	}
	gone, _, err := sortOut(s.old)
	if err != nil {
		return err
	}
	for _, path := range gone {
		if err := operation.RemoveIfEmpty(path); err != nil {
			return err
		}
	}
	return nil
}

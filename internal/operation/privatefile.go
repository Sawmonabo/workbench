package operation

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/Sawmonabo/workbench/internal/display"
	"github.com/Sawmonabo/workbench/internal/platform"
)

// ErrNotRegular is what [OpenRegularFile] and [ReadRegularFile] return,
// wrapped with the path, for a path that holds something other than a
// regular file: a link, a folder, a device, a FIFO or a socket. A log's open
// returns it too, for all of them but a link (see [NotRegularLog]).
var ErrNotRegular = errors.New("not a regular file")

// ErrTooLarge is what [ReadRegularFile] returns, wrapped with the path, for a
// file over the size it may read.
var ErrTooLarge = errors.New("larger than it may be read")

// OpenRegularFile opens the regular file at path for reading. It looks at
// path first and opens nothing else there; it then opens path without
// following a link or waiting for a FIFO's writer and checks what it opened,
// so a file put there after it looked is refused too. A link, folder, device,
// FIFO or socket fails it with an error matching [ErrNotRegular], a missing
// path with one matching fs.ErrNotExist.
func OpenRegularFile(path string) (*os.File, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, &fs.PathError{Op: "open", Path: path, Err: ErrNotRegular}
	}
	f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if errors.Is(err, syscall.ELOOP) || errors.Is(err, syscall.ENXIO) ||
		errors.Is(err, syscall.EOPNOTSUPP) {
		return nil, &fs.PathError{Op: "open", Path: path, Err: ErrNotRegular}
	}
	if err != nil {
		return nil, err
	}
	if info, err = f.Stat(); err == nil && !info.Mode().IsRegular() {
		err = &fs.PathError{Op: "open", Path: path, Err: ErrNotRegular}
	}
	if err != nil {
		_ = f.Close()
		return nil, err
	}
	return f, nil
}

// ReadRegularFile reads the regular file at path as [OpenRegularFile] opens
// it, at most limit bytes: a larger file fails it with an error matching
// [ErrTooLarge].
func ReadRegularFile(path string, limit int64) ([]byte, error) {
	f, err := OpenRegularFile(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, &fs.PathError{Op: "read", Path: path, Err: ErrTooLarge}
	}
	return data, nil
}

// ReadPrivateInput reads the private file at path, at most limit bytes, once
// it passes the private-file checks: it never creates missing state and
// withholds unsafe or oversized input. what names the file as its reader
// knows it, such as "the current Workbench state": every refusal of the file
// is the headline "Cannot read" what, with what is wrong as its cause and the
// refusal's own lines and fix, and the code and category of the check that
// refused it.
func ReadPrivateInput(path string, limit int64, what string) ([]byte, error) {
	if limit < 1 || limit > 16<<20 {
		return nil, Fail(ExitInvalid, "input", "Invalid private input bound")
	}
	refuse := func(code Exit, category, problem string, body Body) error {
		return FailWith(code, category, "Cannot read "+what, Explain(Cause(problem)).With(body))
	}
	if err := checkPrivateFile(path); err != nil {
		if problem, ok := errors.AsType[*Error](err); ok {
			return nil, refuse(problem.Code, problem.Category, problem.Message, problem.Body)
		}
		return nil, err
	}
	data, err := ReadRegularFile(path, limit)
	switch {
	case errors.Is(err, ErrTooLarge):
		return nil, refuse(
			ExitInvalid,
			"input",
			display.Path(path)+" is larger than its "+display.Limit(limit)+" bound",
			Body{},
		)
	case err != nil:
		return nil, refuse(ExitInvalid, "input", FileError(path, err).Error(), Body{})
	}
	return data, nil
}

// ReadPrivateRecord is [ReadPrivateInput] for a record that may not be there
// yet, such as state.json or machine.toml: found is false, with no data and
// no error, when nothing is at path, and anything at path is read as
// ReadPrivateInput reads it.
func ReadPrivateRecord(
	path string,
	limit int64,
	what string,
) (data []byte, found bool, err error) {
	if _, err := os.Lstat(path); errors.Is(err, fs.ErrNotExist) {
		return nil, false, nil
	}
	data, err = ReadPrivateInput(path, limit, what)
	return data, true, err
}

// WritePrivate is for bounded private metadata, not target files or checkpoint
// images. It uses same-directory create/fsync/rename/fsync and mode 0600. It
// first deletes the temporary files writes that were killed left in the
// folder (see [RemoveStaleWrites]): the configuration and state folders are
// written this way by more than one lock's holder, so a file is taken for a
// killed write's only once it is over a minute old.
func (m *Mutation) WritePrivate(path string, data []byte) error {
	if err := m.Check(); err != nil {
		return err
	}
	if !filepath.IsAbs(path) || filepath.Clean(path) != path {
		return Fail(
			ExitInvalid,
			"scope",
			"Private metadata targets must be canonical absolute paths",
		)
	}
	// Atomic replacement of a lock file would leave flock on the old inode.
	// Compare filesystem identities: config and state overrides may themselves
	// alias the same directory under different spellings or mount paths.
	lockDirectory, err := os.Stat(m.context.Paths.Locks())
	if err != nil || !lockDirectory.IsDir() {
		return Fail(
			ExitConflict,
			"lock",
			"Cannot find the folder of the operation lock Workbench holds",
			Cause("Workbench writes no record without it"),
		)
	}
	for ancestor := path; ; ancestor = filepath.Dir(ancestor) {
		info, err := os.Stat(ancestor)
		if err == nil && os.SameFile(lockDirectory, info) {
			return Fail(
				ExitInvalid,
				"scope",
				"Operation lock files are reserved and cannot be replaced by metadata writes",
			)
		}
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return Fail(ExitInvalid, "scope", "Cannot inspect private metadata target ancestry")
		}
		if ancestor == filepath.Dir(ancestor) {
			break
		}
	}
	if len(data) > 1024*1024 {
		return Fail(ExitInvalid, "state", "Private metadata exceeds its 1 MiB limit")
	}
	allowed := false
	for _, base := range []string{m.context.Paths.Config, m.context.Paths.State} {
		if path != base && Within(base, path) {
			allowed = true
			if err := ensureRoot(base); err != nil {
				return err
			}
		}
	}
	if !allowed {
		return Fail(
			ExitInvalid,
			"scope",
			"Private metadata write is outside config/state directories",
		)
	}
	if err := ensurePrivateDirectory(filepath.Dir(path)); err != nil {
		return err
	}
	RemoveStaleWrites(filepath.Dir(path))
	return ReplacePrivateFile(path, data)
}

// ReplacePrivateFile writes data to path, in an existing private folder,
// through a same-folder temporary file: create 0600, write, fsync, rename,
// fsync the folder. An existing path must already be a private file. It is
// for Workbench's own small records written outside a [Mutation], such as the
// migration record; [Mutation.WritePrivate] ends with it.
func ReplacePrivateFile(path string, data []byte) error {
	if _, err := os.Lstat(path); err == nil {
		if err := checkPrivateFile(path); err != nil {
			return err
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return Fail(ExitInvalid, "state", "Cannot inspect private metadata target")
	}
	return writePrivateFile(path, data, false)
}

// CreatePrivateFile is [ReplacePrivateFile] for a path that must not exist:
// it puts the temporary file in place with [RenameNoReplace], so an existing
// path fails it with an error matching fs.ErrExist and keeps its content.
// Where the filesystem lacks the no-replace flag, a crash between its link and
// unlink leaves the temporary file as a second link, which
// [RemoveStaleWrites] deletes.
func CreatePrivateFile(path string, data []byte) error {
	return writePrivateFile(path, data, true)
}

// pendingWrite starts the name of the temporary file a private write puts
// its data in before it renames it into place.
const pendingWrite = ".write-"

// PendingWrite reports whether a file named name in a folder Workbench writes
// privately is the temporary file of a write in progress or one that was
// killed (see [RemoveStaleWrites]), not a file of the folder's own.
func PendingWrite(name string) bool { return strings.HasPrefix(name, pendingWrite) }

// writePrivateFile writes data through a same-folder temporary file and puts
// it in place at path, never replacing a file there when create is set.
func writePrivateFile(path string, data []byte, create bool) error {
	root, err := os.OpenRoot(filepath.Dir(path))
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	id, err := NewID()
	if err != nil {
		return err
	}
	temporary := pendingWrite + id
	f, err := root.OpenFile(temporary, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	defer func() { _ = root.Remove(temporary) }()
	_, writeErr := f.Write(data)
	if writeErr == nil {
		writeErr = f.Sync()
	}
	closeErr := f.Close()
	if writeErr != nil {
		return writeErr
	}
	if closeErr != nil {
		return closeErr
	}
	if create {
		err = RenameNoReplace(filepath.Join(filepath.Dir(path), temporary), path)
	} else {
		err = root.Rename(temporary, filepath.Base(path))
	}
	if err != nil {
		return err
	}
	directory, err := root.Open(".")
	if err != nil {
		return err
	}
	defer func() { _ = directory.Close() }()
	return syncDirectory(directory)
}

// RemoveStaleWrites deletes the temporary files [ReplacePrivateFile] and
// [CreatePrivateFile] left in folder when their process was killed before the
// rename finished: those starting ".write-" and over a minute old, so a write
// still in progress keeps its file. It is best effort; a folder it can't read
// has nothing it deletes.
func RemoveStaleWrites(folder string) { removeWrites(folder, time.Minute) }

// RemoveWrites is [RemoveStaleWrites] whatever the files' age, for the only
// writer of folder, which holds the lock every writer there takes: none of
// its own writes is in progress, so each such file is left by a write that
// was killed.
func RemoveWrites(folder string) { removeWrites(folder, 0) }

// removeWrites deletes the temporary files of private writes in folder that
// are over age old, every one when age is 0.
func removeWrites(folder string, age time.Duration) {
	entries, _ := os.ReadDir(folder)
	for _, entry := range entries {
		if !PendingWrite(entry.Name()) {
			continue
		}
		if info, err := entry.Info(); err == nil && (age == 0 || time.Since(info.ModTime()) > age) {
			_ = os.Remove(filepath.Join(folder, entry.Name()))
		}
	}
}

// SyncDirectory makes the entries of the folder at path durable: a file
// created, renamed or removed in it. A filesystem that cannot sync a folder
// (EINVAL or EBADF, as some network and Windows mounts answer) counts as
// synced, as PostgreSQL's fsync_fname does.
func SyncDirectory(path string) error {
	directory, err := os.Open(path)
	if err != nil {
		return err
	}
	defer func() { _ = directory.Close() }()
	return syncDirectory(directory)
}

func syncDirectory(directory *os.File) error {
	err := directory.Sync()
	if errors.Is(err, syscall.EINVAL) || errors.Is(err, syscall.EBADF) {
		return nil
	}
	return err
}

// RemoveIfThere deletes the file or empty folder at path; a path already gone
// is not an error.
func RemoveIfThere(path string) error {
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}

// RemoveIfEmpty is [RemoveIfThere] keeping a folder that holds something,
// which is no error either: rmdir refuses it with ENOTEMPTY, or EEXIST, which
// POSIX allows in its place.
func RemoveIfEmpty(path string) error {
	err := RemoveIfThere(path)
	if errors.Is(err, syscall.ENOTEMPTY) || errors.Is(err, syscall.EEXIST) {
		return nil
	}
	return err
}

// RenameNoReplace renames from to to and never replaces a file already at to.
// A file at to fails it with an error matching fs.ErrExist, or, when from and
// to are on different filesystems, possibly syscall.EXDEV instead, whichever
// the system checks first. Neither moves anything; a caller that copies on
// EXDEV puts its copy in place with RenameNoReplace too, which then fails with
// fs.ErrExist. Where the filesystem lacks the no-replace flag, it links to and
// unlinks from, which fails the same way; where links are unsupported too, it
// checks to and renames, which is safe only under the caller's own lock, and
// an error checking to stops it.
func RenameNoReplace(from, to string) error {
	err := platform.RenameNoReplace(from, to)
	if err == nil {
		return nil
	}
	if !unsupported(err) {
		return &os.LinkError{Op: "rename", Old: from, New: to, Err: err}
	}
	if err = os.Link(from, to); err == nil {
		return os.Remove(from)
	}
	if errors.Is(err, fs.ErrExist) || errors.Is(err, syscall.EXDEV) || !unsupported(err) &&
		!errors.Is(err, syscall.EPERM) {
		return err
	}
	if _, err = os.Lstat(to); !errors.Is(err, fs.ErrNotExist) {
		if err == nil {
			err = &fs.PathError{Op: "rename", Path: to, Err: fs.ErrExist}
		}
		return err
	}
	return os.Rename(from, to)
}

// unsupported reports an error a filesystem gives for a call or flag it
// does not implement.
func unsupported(err error) bool {
	return errors.Is(err, syscall.EINVAL) || errors.Is(err, syscall.ENOTSUP) ||
		errors.Is(err, syscall.EOPNOTSUPP) || errors.Is(err, syscall.ENOSYS)
}

// ownNameFix is the fix lines that give the file at path a name of its own
// and keep what it holds: a copy of it beside it, under the first free name
// (see [freeName]), then the copy moved over it. The file its other names
// share stays theirs, as it is.
func ownNameFix(path string) Part {
	copied := freeName(path + ".copy")
	return fixLines{
		FixText("cp -p " + shellHomePath(path) + " " + shellHomePath(copied)),
		FixText("mv " + shellHomePath(copied) + " " + shellHomePath(path)),
	}
}

// checkPrivateFile refuses what at path is not a private file: one that is
// not there, not a regular file, not the user's, with other hard links or
// open to other users. A refusal of a parent folder or a link comes first
// (see [safeParents]).
func checkPrivateFile(path string) error {
	if err := safeParents(path); err != nil {
		return err
	}
	info, err := os.Lstat(path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		// No fix line brings back a file that is not there: answers import
		// reads a path the person typed, mcp-gate the env file the apply's
		// env-files step writes, and every other caller looks for path first
		// or has just made it.
		return Fail(ExitInvalid, "state", display.Path(path)+" does not exist")
	case err != nil:
		parts := unreachable(path, false, err)
		if parts == nil {
			parts = []Part{Cause(causeAt(path, err))}
		}
		return Fail(ExitInvalid, "state", "Cannot read "+display.Path(path), parts...)
	case !info.Mode().IsRegular():
		return Fail(
			ExitInvalid,
			"state",
			display.Path(path)+" is "+fileKind(info)+", not a file",
			MoveAsideFix(path),
		)
	}
	if err := owned(path, info); err != nil {
		return err
	}
	if stat, ok := info.Sys().(*syscall.Stat_t); !ok || stat.Nlink != 1 {
		return Fail(
			ExitInvalid,
			"permissions",
			display.Path(path)+" has other hard links",
			Cause("each other name for it holds what it holds too"),
			ownNameFix(path),
		)
	}
	if mode := info.Mode().Perm(); mode&0o077 != 0 {
		return Fail(
			ExitInvalid,
			"permissions",
			fmt.Sprintf("%s is open to other users (mode %04o)", display.Path(path), mode),
			FixPath(path, "chmod", "600"),
		)
	}
	return nil
}

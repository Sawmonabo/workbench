package operation

import (
	"errors"
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"strconv"

	"github.com/Sawmonabo/workbench/internal/display"
	"github.com/Sawmonabo/workbench/internal/platform"
	"golang.org/x/sys/unix"
)

// groupGiven refuses an image of path that is there and names no group.
func groupGiven(path string, image Image) error {
	if image.Kind != ImageAbsent && image.Group == nil {
		return Fail(ExitInvalid, "image", "An image of "+display.Path(path)+" has no group")
	}
	return nil
}

// groupSettable reports whether Workbench can give a file it writes at path
// group: the user is a member of it, or a new file there gets it.
func groupSettable(c Context, path string, group uint32) (bool, error) {
	permitted, err := canSetGroup(group)
	if err != nil || permitted {
		return permitted, err
	}
	inherited, err := creationGroup(c, path)
	return err == nil && inherited == group, nil
}

// validateImageGroup refuses an image of path, read from the target or
// planned from it, whose group Workbench could not give a file it writes
// there (groupSettable): the target gets a group of the user's first.
func validateImageGroup(c Context, path string, image Image) error {
	if err := groupGiven(path, image); err != nil || image.Kind == ImageAbsent {
		return err
	}
	permitted, err := groupSettable(c, path, *image.Group)
	if err != nil {
		return err
	}
	if !permitted {
		h := replacedFile
		if image.Kind == ImageSymlink {
			h = replacedLink
		}
		return Fail(
			ExitBlocked,
			"metadata",
			display.Path(path)+" has group "+groupName(*image.Group),
			Cause(
				"you are not a member of it, so Workbench cannot give it that group when it writes it",
			),
			h.fix([]string{"chgrp", groupName(groupID(os.Getegid()))}, path),
		)
	}
	return nil
}

// validateRecordedGroup is validateImageGroup for an image a checkpoint
// holds, which a revert is about to write at path. A new file there got its
// group when the checkpoint was made; where the folder above gives another
// now and the user is not a member, no change to the target clears that:
// the folder gets the group back, from root, since only a member may give
// it, and the set-group-ID bit where a new file takes the folder's group
// only with it.
func validateRecordedGroup(c Context, path string, image Image) error {
	if err := groupGiven(path, image); err != nil || image.Kind == ImageAbsent {
		return err
	}
	permitted, err := groupSettable(c, path, *image.Group)
	if err != nil || permitted {
		return err
	}
	folder, stat, err := creationParent(c, path)
	if err != nil {
		return err
	}
	group := groupName(*image.Group)
	fixes := fixLines{FixPath(folder, "sudo", "chgrp", group)}
	stat.Gid = *image.Group
	if inheritedGroup(stat) != *image.Group {
		fixes = append(fixes, FixPath(folder, "sudo", "chmod", "g+s"))
	}
	return Fail(
		ExitBlocked,
		"metadata",
		display.Path(path)+" needs group "+group,
		Cause("you are not a member of it, and "+display.Path(folder)+
			" does not give a new file that group"),
		fixes,
	)
}

// ImageWithGroup makes group ownership explicit without granting ownership
// changes. Existing targets retain their group, and a folder its set-group-ID
// bit; new targets use native parent inheritance: the group a new file at
// path gets, and on a folder the set-group-ID bit where a new folder takes it
// from the folder it is made in (platform.FolderTakesSetgid). A folder keeps
// the bit only where the write leaves it (keepsSetgid). Callers bind the
// completed image into their plan digest.
func ImageWithGroup(c Context, path string, image Image) (Image, error) {
	if image.Kind == ImageAbsent {
		image.Group = nil
		return image, nil
	}
	before, err := ReadImage(c, path)
	if err != nil {
		return Image{}, err
	}
	return imageWithGroup(c, path, before, image)
}

// imageWithGroup is [ImageWithGroup] of image at path, which holds before.
func imageWithGroup(c Context, path string, before, image Image) (Image, error) {
	if image.Kind == ImageAbsent {
		image.Group = nil
		return image, nil
	}
	if before.Kind != ImageAbsent {
		image.Group = before.Group
		if before.Kind == ImageDirectory && image.Kind == ImageDirectory &&
			before.Mode&unix.S_ISGID != 0 {
			kept, err := keepsSetgid(*before.Group, image.Mode, before.Mode&0o777)
			if err != nil || !kept {
				return image, err
			}
			image.Mode |= unix.S_ISGID
		}
		return image, nil
	}
	_, parent, err := creationParent(c, path)
	if err != nil {
		return Image{}, err
	}
	group := inheritedGroup(parent)
	image.Group = &group
	if image.Kind == ImageDirectory && platform.FolderTakesSetgid && parent.Mode&unix.S_ISGID != 0 {
		made, err := platform.NewFolderMode(image.Mode)
		if err != nil {
			return Image{}, err
		}
		kept, err := keepsSetgid(group, image.Mode, made)
		if err != nil || !kept {
			return image, err
		}
		image.Mode |= unix.S_ISGID
	}
	return image, nil
}

// keepsSetgid reports whether a folder of group, which holds the
// set-group-ID bit and the permission bits held, keeps the bit once
// Workbench gives it mode (setImageMode): a member of group keeps it, as its
// chmod may set it; any other user only where held is mode already, so no
// chmod comes, since a chmod by a user who is not a member takes the bit
// off on Linux (setattr_copy in fs/attr.c) and fails for a mode that holds
// it on macOS (vnode_authattr in xnu's vfs_subr.c). held is what the folder
// holds, or for a new one what mkdir gives it (platform.NewFolderMode).
func keepsSetgid(group, mode, held uint32) (bool, error) {
	if held == mode&0o777 {
		return true, nil
	}
	return canSetGroup(group)
}

// imageMode is the part of mode, a file's, that an image keeps: its
// permission bits, and on a folder the set-group-ID bit, which passes the
// folder's group on to what is made in it.
func imageMode(mode uint32) uint32 {
	kept := uint32(0o777)
	if mode&unix.S_IFMT == unix.S_IFDIR {
		kept |= unix.S_ISGID
	}
	return mode & kept
}

// specialBits are the set-user-ID, set-group-ID and sticky bits of mode, a
// file's, that an image does not keep (imageMode).
func specialBits(mode uint32) uint32 { return mode & 0o7000 &^ imageMode(mode) }

// canSetGroup reports whether the current user may give a file group: chown(2)
// allows only its effective group and its supplementary groups.
func canSetGroup(group uint32) (bool, error) {
	groups, err := os.Getgroups()
	if err != nil {
		return false, err
	}
	permitted := groupID(os.Getegid()) == group
	for _, member := range groups {
		permitted = permitted || groupID(member) == group
	}
	return permitted, nil
}

// creationGroup is the group a new file at path gets. [CheckPreservable] also
// asks it: an atomic native replacement must not silently change an existing
// group.
func creationGroup(c Context, path string) (uint32, error) {
	_, parent, err := creationParent(c, path)
	if err != nil {
		return 0, err
	}
	return inheritedGroup(parent), nil
}

// creationParent is the nearest existing folder above path, where a new file
// at path would be created, and its status.
func creationParent(c Context, path string) (string, unix.Stat_t, error) {
	if err := c.validateImagePath(path); err != nil {
		return "", unix.Stat_t{}, err
	}
	unknown := "Cannot tell which group a new " + display.Path(path) + " gets"
	for parent := filepath.Dir(path); ; parent = filepath.Dir(parent) {
		var stat unix.Stat_t
		err := unix.Lstat(parent, &stat)
		if err == nil {
			if stat.Mode&unix.S_IFMT != unix.S_IFDIR {
				return "", unix.Stat_t{}, Fail(
					ExitBlocked,
					"metadata",
					display.Path(
						parent,
					)+" is "+kindName(
						uint32(stat.Mode&unix.S_IFMT),
					)+", not a folder",
					Cause("Workbench cannot make "+display.Path(path)+" under it"),
					MoveAsideFix(parent),
				)
			}
			return parent, stat, nil
		}
		if !errors.Is(err, unix.ENOENT) {
			return "", unix.Stat_t{}, Fail(
				ExitBlocked,
				"metadata",
				unknown,
				unreadParts(parent, err)...,
			)
		}
		if parent == c.Scope.Root {
			return "", unix.Stat_t{}, Fail(
				ExitBlocked,
				"metadata",
				unknown,
				Cause(display.Path(parent)+" does not exist"),
			)
		}
	}
}

// inheritedGroup is the group a new file in folder gets: the folder's on macOS
// and below a set-group-ID folder, else the effective group.
func inheritedGroup(folder unix.Stat_t) uint32 {
	if platform.GroupFromFolder || folder.Mode&unix.S_ISGID != 0 {
		return uint32(folder.Gid)
	}
	return groupID(os.Getegid())
}

// checkStagedGroup refuses a file target whose group, the one a new file at
// path gets, native's atomic write cannot keep. Native chezmoi writes a file
// through renameio, which stages it in the temporary folder (TMPDIR) whenever a
// file renames from there to path. Workbench gives native its private staging
// folder as TMPDIR, so the file arrives with staging's group and Workbench
// gives it the approved group afterwards. When the two differ and the user
// cannot set the approved group, that correction would fail after native
// wrote, so the plan stops first.
func checkStagedGroup(c Context, path, staging string) error {
	folder, parent, err := creationParent(c, path)
	if err != nil {
		return err
	}
	group := inheritedGroup(parent)
	if permitted, err := canSetGroup(group); err != nil || permitted {
		return err
	}
	var temporary unix.Stat_t
	if err = unix.Stat(staging, &temporary); err != nil {
		return Fail(
			ExitBlocked,
			"metadata",
			"Cannot read Workbench's temporary folder "+display.Path(staging),
			unreadParts(staging, err)...,
		)
	}
	staged := inheritedGroup(temporary)
	if temporary.Dev != parent.Dev || staged == group {
		return nil
	}
	return Fail(
		ExitBlocked,
		"metadata",
		c.ShowPath(
			folder,
		)+" gives new files group "+groupName(
			group,
		)+", and you are not a member of it",
		Cause(fmt.Sprintf(
			"chezmoi stages %s in Workbench's temporary folder, of group %s, and only a member can give it group %s",
			c.ShowPath(path),
			groupName(staged),
			groupName(group),
		)),
		FixText(
			shellWords([]string{"chgrp", groupName(groupID(os.Getegid()))})+" "+c.ShellPath(folder),
		),
		FixText("or set TMPDIR to a folder that gives new files group "+groupName(group)),
	)
}

// unreadParts are the cause of reading the folder path with err, and where
// the user may not search a folder on the way to it, or a file stands in
// its place, the fix (unreachable).
func unreadParts(path string, err error) []Part {
	if parts := unreachable(path, true, err); parts != nil {
		return parts
	}
	return []Part{Cause("Workbench cannot read " + display.Path(path) + ": " + err.Error())}
}

// userName is the name of the user with ID uid, or its number when it has
// none.
func userName(uid uint32) string {
	id := strconv.FormatUint(uint64(uid), 10)
	if named, err := user.LookupId(id); err == nil {
		return named.Username
	}
	return id
}

// groupName is the name of group, or its number when it has none.
func groupName(group uint32) string {
	id := strconv.FormatUint(uint64(group), 10)
	if named, err := user.LookupGroupId(id); err == nil {
		return named.Name
	}
	return id
}

func setImageGroup(fd int, group uint32) error {
	var stat unix.Stat_t
	if err := unix.Fstat(fd, &stat); err != nil {
		return err
	}
	if uint32(stat.Gid) == group {
		return nil
	}
	return unix.Fchown(fd, -1, int(group))
}

// setImageMode gives fd the mode of an image (imageMode), read from fd itself
// and changed only where it differs. Its callers give the group first, then
// the mode: macOS clears a folder's set-group-ID bit at every group change
// ("chown always clears setuid/gid bits", vnode_authattr in xnu's
// vfs_subr.c), so the mode is read after the group: a mode read before it
// would put back a bit the group change takes off. And it changes nothing
// where the mode is right: a chmod by a user who is not a member of the
// folder's group takes the bit off on Linux (setattr_copy in fs/attr.c,
// in_group_or_capable in fs/inode.c) and fails with EPERM on macOS for a mode
// that holds it (vnode_authattr), while a folder made in a set-group-ID
// folder holds it already (inode_init_owner).
func setImageMode(fd int, mode uint32) error {
	var stat unix.Stat_t
	if err := unix.Fstat(fd, &stat); err != nil {
		return err
	}
	if imageMode(uint32(stat.Mode)) == mode {
		return nil
	}
	return unix.Fchmod(fd, mode)
}

// groupID converts a group ID from the os package, which uses int. Group IDs
// are 32-bit on macOS and Linux, so the conversion is exact.
func groupID(id int) uint32 { return uint32(id) }

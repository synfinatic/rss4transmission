package main

/*
 * Copyright (c) 2023 Aaron Turner  <aturner at synfin dot net>
 *
 * This program is free software: you can redistribute it
 * and/or modify it under the terms of the GNU General Public License as
 * published by the Free Software Foundation, either version 3 of the
 * License, or with the authors permission any later version.
 *
 * This program is distributed in the hope that it will be useful,
 * but WITHOUT ANY WARRANTY; without even the implied warranty of
 * MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
 * GNU General Public License for more details.
 *
 * You should have received a copy of the GNU General Public License
 * along with this program.  If not, see <http://www.gnu.org/licenses/>.
 */

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"time"
)

// writeStateFile saves a state file (history, seen cache, speed results)
// atomically, so that a process killed in the middle of a save leaves the old
// file intact rather than an empty or truncated one. The mode of an existing
// file is kept, and a symlink is followed.
//
// Some setups cannot replace the file at all, such as a single file
// bind-mounted into a container. Those get the in-place write instead.
func writeStateFile(path string, data []byte) error {
	if target, err := filepath.EvalSymlinks(path); err == nil {
		path = target
	}
	mode := os.FileMode(0644)
	if fi, err := os.Stat(path); err == nil {
		mode = fi.Mode().Perm()
	}
	err := writeFileAtomic(path, data, mode)
	if err != nil && cannotReplace(err) {
		log.WithError(err).Debugf("Unable to replace %s, writing it in place", path)
		return os.WriteFile(path, data, mode) //nolint:gosec
	}
	return err
}

// cannotReplace reports whether err means the file's location does not allow a
// rename over it. Any other error, a full disk above all, must not lead to an
// in-place write: that would truncate the good copy.
func cannotReplace(err error) bool {
	return errors.Is(err, fs.ErrPermission) ||
		errors.Is(err, syscall.EBUSY) ||
		errors.Is(err, syscall.EROFS)
}

// backupCorruptFile moves a damaged state file aside and returns its new name.
func backupCorruptFile(path string) (string, error) {
	backup := path + ".corrupt-" + time.Now().UTC().Format("20060102T150405.000Z")
	return backup, os.Rename(path, backup)
}

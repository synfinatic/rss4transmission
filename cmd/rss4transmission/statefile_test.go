package main

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func corruptBackups(t *testing.T, path string) []string {
	t.Helper()
	matches, err := filepath.Glob(path + ".corrupt-*")
	if err != nil {
		t.Fatal(err)
	}
	return matches
}

func TestOpenHistory_EmptyFileRecovers(t *testing.T) {
	for name, content := range map[string]string{"zero bytes": "", "whitespace": " \n"} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "history.json")
			if err := os.WriteFile(path, []byte(content), 0600); err != nil {
				t.Fatal(err)
			}
			h, err := OpenHistory(path)
			if err != nil {
				t.Fatalf("OpenHistory: %v", err)
			}
			if got := corruptBackups(t, path); len(got) != 0 {
				t.Errorf("an empty file needs no backup, got %v", got)
			}
			assertHistoryUsable(t, h, path)
		})
	}
}

func TestOpenHistory_CorruptFileIsBackedUp(t *testing.T) {
	for name, content := range map[string]string{
		"truncated":  `{"Version": 1, "Records": [{"Feed": "f", "GU`,
		"wrong type": `{"Version": 1, "Records": [{"Feed": "f", "GUID": "g"}, {"Feed": 7}]}`,
	} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "history.json")
			if err := os.WriteFile(path, []byte(content), 0600); err != nil {
				t.Fatal(err)
			}
			h, err := OpenHistory(path)
			if err != nil {
				t.Fatalf("OpenHistory: %v", err)
			}
			if len(h.Records) != 0 {
				t.Errorf("expected no records from a corrupt file, got %d", len(h.Records))
			}
			backups := corruptBackups(t, path)
			if len(backups) != 1 {
				t.Fatalf("expected 1 backup, got %v", backups)
			}
			got, err := os.ReadFile(backups[0])
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != content {
				t.Errorf("backup = %q, want the original content", got)
			}
			assertHistoryUsable(t, h, path)
		})
	}
}

// If the damaged file cannot be moved aside, a fresh history would overwrite
// it on the next save, so OpenHistory must refuse instead.
func TestOpenHistory_CorruptFileBackupFails(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root ignores directory permissions")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "history.json")
	if err := os.WriteFile(path, []byte("{bad"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0500); err != nil { //nolint:gosec
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0700) }) //nolint:gosec

	if _, err := OpenHistory(path); err == nil {
		t.Error("expected an error when the backup cannot be made")
	}
}

func assertHistoryUsable(t *testing.T, h *HistoryFile, path string) {
	t.Helper()
	h.AddOrUpdateRecord(NewHistoryRecord("feed", makeGofeedItem("Show", "guid1"), "dispatched", "", nil))
	if err := h.SaveHistory(time.Hour); err != nil {
		t.Fatalf("SaveHistory: %v", err)
	}
	again, err := OpenHistory(path)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	if len(again.Records) != 1 {
		t.Errorf("expected 1 record after reopen, got %d", len(again.Records))
	}
}

// Each save must replace the file, not truncate it: a hard link to the old
// file keeps the old content only when the save goes through a rename.
func TestStateFiles_SaveReplacesFile(t *testing.T) {
	saves := map[string]func(path string) error{
		"history": func(path string) error {
			return (&HistoryFile{filename: path, guidIndex: map[string]int{}}).SaveHistory(time.Hour)
		},
		"cache": func(path string) error {
			return (&CacheFile{filename: path, needSave: true}).SaveCache(time.Hour, nil)
		},
		"speedtest": func(path string) error {
			return (&SpeedFile{filename: path}).Save(time.Hour)
		},
	}
	for name, save := range saves {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			path, link := filepath.Join(dir, "state.json"), filepath.Join(dir, "old")
			if err := os.WriteFile(path, []byte("old"), 0600); err != nil {
				t.Fatal(err)
			}
			if err := os.Link(path, link); err != nil {
				t.Fatal(err)
			}
			if err := save(path); err != nil {
				t.Fatalf("save: %v", err)
			}
			if got, _ := os.ReadFile(link); string(got) != "old" {
				t.Errorf("save wrote in place: old file now holds %q", got)
			}
			if fi, err := os.Stat(path); err != nil || fi.Mode().Perm() != 0600 {
				t.Errorf("mode not preserved: %v, %v", fi, err)
			}
		})
	}
}

func TestWriteStateFile_FollowsSymlink(t *testing.T) {
	dir := t.TempDir()
	target, link := filepath.Join(dir, "target"), filepath.Join(dir, "link")
	if err := os.WriteFile(target, []byte("old"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	if err := writeStateFile(link, []byte("new")); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(target); string(got) != "new" {
		t.Errorf("target = %q, want new", got)
	}
}

// A read-only directory with a writable file worked before saves were atomic.
func TestWriteStateFile_ReadOnlyDirFallsBack(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root ignores directory permissions")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "state.json")
	if err := os.WriteFile(path, []byte("old"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0500); err != nil { //nolint:gosec
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0700) }) //nolint:gosec
	if err := writeStateFile(path, []byte("new")); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(path); string(got) != "new" {
		t.Errorf("content = %q, want new", got)
	}
}

// A full disk must not fall back: the in-place write would truncate the file.
func TestCannotReplace(t *testing.T) {
	for err, want := range map[error]bool{
		syscall.EBUSY:       true, // a single file bind-mounted into a container
		syscall.EACCES:      true,
		syscall.EROFS:       true,
		syscall.ENOSPC:      false,
		errors.New("other"): false,
	} {
		if got := cannotReplace(&os.PathError{Op: "rename", Err: err}); got != want {
			t.Errorf("cannotReplace(%v) = %v, want %v", err, got, want)
		}
	}
}

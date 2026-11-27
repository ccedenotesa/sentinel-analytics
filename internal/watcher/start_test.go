package watcher

import (
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"testing"
	"time"

	"sentinel-analytics/internal/models"
)

// syncCapture records lines emitted from the Start goroutine.
type syncCapture struct {
	mu    sync.Mutex
	lines []string
	paths []string
	pos   []Position
}

func (c *syncCapture) handler(line, path string, pos Position) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.lines = append(c.lines, line)
	c.paths = append(c.paths, path)
	c.pos = append(c.pos, pos)
}

func (c *syncCapture) snapshot() ([]string, []string, []Position) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]string(nil), c.lines...),
		append([]string(nil), c.paths...),
		append([]Position(nil), c.pos...)
}

// waitFor polls until cond holds over the captured lines or fails the test.
func (c *syncCapture) waitFor(t *testing.T, what string, cond func([]string) bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		lines, _, _ := c.snapshot()
		if cond(lines) {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	lines, _, _ := c.snapshot()
	t.Fatalf("timeout waiting for %s; got %v", what, lines)
}

func hasLine(want string) func([]string) bool {
	return func(lines []string) bool {
		for _, l := range lines {
			if l == want {
				return true
			}
		}
		return false
	}
}

// runWatcher starts w in the background and stops it when the test ends.
func runWatcher(t *testing.T, w *Watcher) {
	t.Helper()
	errc := make(chan error, 1)
	go func() { errc <- w.Start() }()
	t.Cleanup(func() {
		w.Stop()
		select {
		case err := <-errc:
			if err != nil {
				t.Errorf("Start returned %v", err)
			}
		case <-time.After(5 * time.Second):
			t.Error("watcher did not stop")
		}
	})
}

// settle gives fsnotify time to deliver events for writes that must be
// ignored, so a missing filter would show up before the assertions.
func settle() { time.Sleep(300 * time.Millisecond) }

func TestIsTargetOnlyMatchesLogFile(t *testing.T) {
	dir := t.TempDir()
	w := New(dir, func(string, string, Position) {})
	cases := map[string]bool{
		filepath.Join(dir, "auth.log"):        true,
		filepath.Join(dir, ".", "auth.log"):   true,
		filepath.Join(dir, "auth.log.1"):      false,
		filepath.Join(dir, "auth.log.2.gz"):   false,
		filepath.Join(dir, "syslog"):          false,
		filepath.Join(dir, "sub", "auth.log"): false,
	}
	for name, want := range cases {
		if got := w.isTarget(name); got != want {
			t.Errorf("isTarget(%q) = %v, want %v", name, got, want)
		}
	}
}

// A rotated auth.log.1 in the directory is read neither at startup nor when
// it changes; only auth.log is ingested.
func TestStartIgnoresOtherFilesInDir(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "auth.log")
	writeFile(t, logPath, "current-1\n", false)
	writeFile(t, filepath.Join(dir, "auth.log.1"), "rotated-1\nrotated-2\n", false)
	writeFile(t, filepath.Join(dir, "other.log"), "other-1\n", false)

	c := &syncCapture{}
	w := New(dir, c.handler)
	runWatcher(t, w)
	c.waitFor(t, "current-1", hasLine("current-1"))

	// Events on other files must be ignored, including a new one.
	writeFile(t, filepath.Join(dir, "auth.log.1"), "rotated-3\n", true)
	writeFile(t, filepath.Join(dir, "auth.log.2"), "new-file\n", false)
	settle()
	writeFile(t, logPath, "current-2\n", true)
	c.waitFor(t, "current-2", hasLine("current-2"))
	settle()

	lines, paths, _ := c.snapshot()
	if want := []string{"current-1", "current-2"}; !reflect.DeepEqual(lines, want) {
		t.Fatalf("got lines %v, want %v", lines, want)
	}
	for _, p := range paths {
		if p != logPath {
			t.Errorf("line emitted with source %q, want %q", p, logPath)
		}
	}
}

// Reproduces the 2026-11-26 report while running: mv auth.log auth.log.1
// and a new auth.log. The 3 stored lines must not come back from auth.log.1;
// the new inode of auth.log is read from the start.
func TestRotationByRenameDoesNotDuplicate(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "auth.log")
	writeFile(t, logPath, "old-1\nold-2\nold-3\n", false)

	c := &syncCapture{}
	w := New(dir, c.handler)
	runWatcher(t, w)
	c.waitFor(t, "old-3", hasLine("old-3"))
	_, _, pos := c.snapshot()
	oldInode := pos[0].Inode

	if err := os.Rename(logPath, logPath+".1"); err != nil {
		t.Fatalf("rename: %v", err)
	}
	settle()
	writeFile(t, logPath, "new-1\n", false)
	c.waitFor(t, "new-1", hasLine("new-1"))
	settle()

	lines, _, pos := c.snapshot()
	if want := []string{"old-1", "old-2", "old-3", "new-1"}; !reflect.DeepEqual(lines, want) {
		t.Fatalf("got lines %v, want %v (no duplicates)", lines, want)
	}
	if oldInode != 0 && pos[3].Inode == oldInode {
		t.Errorf("new auth.log reported the old inode %d", oldInode)
	}
	if pos[3].Offset != int64(len("new-1\n")) {
		t.Errorf("new auth.log offset = %d, want %d", pos[3].Offset, len("new-1\n"))
	}
}

// Same rotation, but the receiver restarts afterwards with the persisted
// offset of the old inode: only the new line is ingested.
func TestRestartAfterRotationDoesNotDuplicate(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "auth.log")
	writeFile(t, logPath, "old-1\nold-2\nold-3\n", false)

	first := &captured{}
	New(dir, first.handler).tailFile(logPath)
	last := first.pos[len(first.pos)-1]
	if last.Inode == 0 {
		t.Skip("inode not available on this platform")
	}

	if err := os.Rename(logPath, logPath+".1"); err != nil {
		t.Fatalf("rename: %v", err)
	}
	writeFile(t, logPath, "new-1\n", false)

	c := &syncCapture{}
	w := New(dir, c.handler)
	w.SetOffsets(map[string]models.FileOffset{
		logPath: {Inode: last.Inode, Offset: last.Offset},
	})
	runWatcher(t, w)
	c.waitFor(t, "new-1", hasLine("new-1"))
	settle()

	lines, _, _ := c.snapshot()
	if want := []string{"new-1"}; !reflect.DeepEqual(lines, want) {
		t.Fatalf("after restart got %v, want %v", lines, want)
	}
}

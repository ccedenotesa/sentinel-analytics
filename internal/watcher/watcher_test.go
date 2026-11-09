package watcher

import (
	"os"
	"path/filepath"
	"testing"

	"sentinel-analytics/internal/models"
)

type captured struct {
	lines []string
	pos   []Position
}

func (c *captured) handler(line, _ string, pos Position) {
	c.lines = append(c.lines, line)
	c.pos = append(c.pos, pos)
}

func writeFile(t *testing.T, path, content string, appendMode bool) {
	t.Helper()
	flags := os.O_CREATE | os.O_WRONLY
	if appendMode {
		flags |= os.O_APPEND
	} else {
		flags |= os.O_TRUNC
	}
	f, err := os.OpenFile(path, flags, 0o644)
	if err != nil {
		t.Fatalf("open %s: %v", path, err)
	}
	defer f.Close()
	if _, err := f.WriteString(content); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func TestTailFileReadsOnlyNewLines(t *testing.T) {
	path := filepath.Join(t.TempDir(), "auth.log")
	writeFile(t, path, "a\nb\n", false)

	c := &captured{}
	w := New(filepath.Dir(path), c.handler)
	w.tailFile(path)
	writeFile(t, path, "c\n", true)
	w.tailFile(path)

	want := []string{"a", "b", "c"}
	if len(c.lines) != len(want) {
		t.Fatalf("got lines %v, want %v", c.lines, want)
	}
	for i := range want {
		if c.lines[i] != want[i] {
			t.Errorf("line %d = %q, want %q", i, c.lines[i], want[i])
		}
	}
	if got := c.pos[2].Offset; got != 6 {
		t.Errorf("offset after third line = %d, want 6", got)
	}
}

// A restart seeded with the persisted offset must not re-emit old lines.
func TestTailFileResumesFromPersistedOffset(t *testing.T) {
	path := filepath.Join(t.TempDir(), "auth.log")
	writeFile(t, path, "a\nb\n", false)

	first := &captured{}
	w1 := New(filepath.Dir(path), first.handler)
	w1.tailFile(path)
	last := first.pos[len(first.pos)-1]

	writeFile(t, path, "c\n", true)

	second := &captured{}
	w2 := New(filepath.Dir(path), second.handler)
	w2.SetOffsets(map[string]models.FileOffset{
		path: {Inode: last.Inode, Offset: last.Offset},
	})
	w2.tailFile(path)

	if len(second.lines) != 1 || second.lines[0] != "c" {
		t.Fatalf("after restart got %v, want [c]", second.lines)
	}
}

// A line still being written (no trailing newline) is processed once, complete.
func TestTailFileWaitsForCompleteLine(t *testing.T) {
	path := filepath.Join(t.TempDir(), "auth.log")
	writeFile(t, path, "a\npart", false)

	c := &captured{}
	w := New(filepath.Dir(path), c.handler)
	w.tailFile(path)
	if len(c.lines) != 1 {
		t.Fatalf("partial line must not be emitted, got %v", c.lines)
	}

	writeFile(t, path, "ial\n", true)
	w.tailFile(path)
	if len(c.lines) != 2 || c.lines[1] != "partial" {
		t.Fatalf("got %v, want [a partial]", c.lines)
	}
}

func TestTailFileRestartsAfterTruncation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "auth.log")
	writeFile(t, path, "old-1\nold-2\n", false)

	c := &captured{}
	w := New(filepath.Dir(path), c.handler)
	w.tailFile(path)

	writeFile(t, path, "new\n", false) // truncate
	w.tailFile(path)

	if got := c.lines[len(c.lines)-1]; got != "new" {
		t.Fatalf("after truncation last line = %q, want %q", got, "new")
	}
}

func TestTailFileRestartsAfterRotation(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "auth.log")
	writeFile(t, path, "before-rotation-line\n", false)

	c := &captured{}
	w := New(dir, c.handler)
	w.tailFile(path)
	oldInode := c.pos[0].Inode

	// Rotate: move old file away, create a new one that is longer
	if err := os.Rename(path, path+".1"); err != nil {
		t.Fatalf("rename: %v", err)
	}
	writeFile(t, path, "rotated-1\nrotated-2\nrotated-3\n", false)
	w.tailFile(path)

	if oldInode == 0 {
		t.Skip("inode not available on this platform")
	}
	if len(c.lines) != 4 || c.lines[1] != "rotated-1" {
		t.Fatalf("after rotation got %v, want all three new lines", c.lines)
	}
}

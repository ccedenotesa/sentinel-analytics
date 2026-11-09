package watcher

import (
	"bufio"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/fsnotify/fsnotify"

	"sentinel-analytics/internal/models"
)

// Position identifies where a line ends inside a specific file.
// Inode distinguishes a rotated file from the previous one at the same path.
type Position struct {
	Inode  uint64
	Offset int64 // byte offset just after the line's trailing newline
}

// LineHandler is called for each new complete line detected in a watched file.
type LineHandler func(line string, sourcePath string, pos Position)

// Watcher monitors a directory for new/modified log files and tails them.
// Read positions survive restarts when the caller seeds them with
// SetOffsets (the storage layer persists them together with the events).
type Watcher struct {
	dir     string
	handler LineHandler
	offsets map[string]models.FileOffset
	mu      sync.Mutex
	done    chan struct{}
}

// New creates a Watcher for the given directory.
func New(dir string, handler LineHandler) *Watcher {
	return &Watcher{
		dir:     dir,
		handler: handler,
		offsets: make(map[string]models.FileOffset),
		done:    make(chan struct{}),
	}
}

// SetOffsets seeds the read positions (e.g. loaded from SQLite). Must be
// called before Start.
func (w *Watcher) SetOffsets(offsets map[string]models.FileOffset) {
	w.mu.Lock()
	defer w.mu.Unlock()
	for path, off := range offsets {
		w.offsets[path] = off
	}
}

// Start begins watching the directory. It blocks until Stop() is called.
func (w *Watcher) Start() error {
	fsw, err := fsnotify.NewWatcher()
	if err != nil {
		return err
	}
	defer fsw.Close()

	// Process existing files on startup (from the persisted offset, if any)
	entries, err := os.ReadDir(w.dir)
	if err != nil {
		log.Printf("[watcher] warning: cannot read dir %s: %v", w.dir, err)
	} else {
		for _, e := range entries {
			if !e.IsDir() {
				w.tailFile(filepath.Join(w.dir, e.Name()))
			}
		}
	}

	if err := fsw.Add(w.dir); err != nil {
		return err
	}
	log.Printf("[watcher] monitoring %s", w.dir)

	for {
		select {
		case event, ok := <-fsw.Events:
			if !ok {
				return nil
			}
			if event.Has(fsnotify.Write) || event.Has(fsnotify.Create) {
				w.tailFile(event.Name)
			}
		case err, ok := <-fsw.Errors:
			if !ok {
				return nil
			}
			log.Printf("[watcher] error: %v", err)
		case <-w.done:
			return nil
		}
	}
}

// Stop signals the watcher to shut down gracefully.
func (w *Watcher) Stop() {
	close(w.done)
}

// tailFile reads new complete lines from the file starting at the last known
// offset. A changed inode (rotation) or a file shorter than the offset
// (truncation) restarts reading from the beginning. A trailing line without
// '\n' is left for the next call, so partial writes are never processed twice.
func (w *Watcher) tailFile(path string) {
	f, err := os.Open(path)
	if err != nil {
		log.Printf("[watcher] cannot open %s: %v", path, err)
		return
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return
	}
	inode := fileInode(info)

	w.mu.Lock()
	prev, known := w.offsets[path]
	w.mu.Unlock()

	offset := prev.Offset
	if known && (prev.Inode != inode || info.Size() < prev.Offset) {
		log.Printf("[watcher] %s rotated or truncated; reading from start", path)
		offset = 0
	}

	if offset > 0 {
		if _, err := f.Seek(offset, io.SeekStart); err != nil {
			log.Printf("[watcher] seek error %s: %v", path, err)
			return
		}
	}

	reader := bufio.NewReader(f)
	for {
		chunk, err := reader.ReadString('\n')
		if err != nil {
			// EOF (or read error): an incomplete line stays unread until
			// the writer finishes it.
			if err != io.EOF {
				log.Printf("[watcher] read error %s: %v", path, err)
			}
			break
		}
		offset += int64(len(chunk))
		line := strings.TrimRight(chunk, "\r\n")
		if line != "" {
			w.handler(line, path, Position{Inode: inode, Offset: offset})
		}
	}

	w.mu.Lock()
	w.offsets[path] = models.FileOffset{Inode: inode, Offset: offset}
	w.mu.Unlock()
}

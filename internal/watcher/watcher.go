package watcher

import (
	"bufio"
	"io"
	"log"
	"os"
	"path/filepath"
	"sync"

	"github.com/fsnotify/fsnotify"
)

// LineHandler is called for each new line detected in a watched file.
type LineHandler func(line string, sourcePath string)

// Watcher monitors a directory for new/modified log files and tails them.
// It uses fsnotify (inotify on Linux) for kernel-level file change notification,
// avoiding the polling overhead of Python's watchdog.
type Watcher struct {
	dir     string
	handler LineHandler
	offsets map[string]int64 // track read position per file to avoid re-processing
	mu      sync.Mutex
	done    chan struct{}
}

// New creates a Watcher for the given directory.
func New(dir string, handler LineHandler) *Watcher {
	return &Watcher{
		dir:     dir,
		handler: handler,
		offsets: make(map[string]int64),
		done:    make(chan struct{}),
	}
}

// Start begins watching the directory. It blocks until Stop() is called or ctx is canceled.
func (w *Watcher) Start() error {
	fsw, err := fsnotify.NewWatcher()
	if err != nil {
		return err
	}
	defer fsw.Close()

	// Process existing files on startup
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

// tailFile reads new lines from the file starting at the last known offset.
func (w *Watcher) tailFile(path string) {
	w.mu.Lock()
	offset := w.offsets[path]
	w.mu.Unlock()

	f, err := os.Open(path)
	if err != nil {
		log.Printf("[watcher] cannot open %s: %v", path, err)
		return
	}
	defer f.Close()

	// Seek to last known position
	if offset > 0 {
		if _, err := f.Seek(offset, io.SeekStart); err != nil {
			log.Printf("[watcher] seek error %s: %v", path, err)
			return
		}
	}

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		if line != "" {
			w.handler(line, path)
		}
	}

	// Update offset to current position
	newOffset, _ := f.Seek(0, io.SeekCurrent)
	w.mu.Lock()
	w.offsets[path] = newOffset
	w.mu.Unlock()
}

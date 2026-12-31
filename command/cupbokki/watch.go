package main

import (
	"crypto/rand"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"sync"
	"time"
)

// Stage all requested artifacts before publishing any of them. A missing,
// unwritable or incomplete companion must not replace a working module.
type artifact struct {
	path string
	data []byte
	temp string
}

func (a *artifact) stage() error {
	path := a.path
	mode := os.FileMode(outputFilePermission)
	if info, err := os.Lstat(path); err == nil {
		if !info.Mode().IsRegular() || info.Mode().Perm()&0222 == 0 {
			return fmt.Errorf("not a writable regular file")
		}
		mode = info.Mode().Perm()
	} else if !os.IsNotExist(err) {
		return err
	}
	temp := filepath.Join(filepath.Dir(path), ".cupbokki-"+rand.Text())
	f, err := os.OpenFile(temp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
	if err != nil {
		return err
	}
	a.temp = temp
	_, err = f.Write(a.data)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	return closeErr
}

type watchState struct {
	// Each entry records its complete last read set, even after a syntax
	// error. Missing candidates matter when a nearer import appears.
	byInput      map[string]map[string]string
	failedWrites map[string]writeFailure
	reads        sync.Map
}

type writeFailure struct {
	modes map[string]os.FileMode
	retry time.Time
}

func outputMode(path string) os.FileMode {
	info, err := os.Lstat(path)
	if err != nil {
		return os.ModeIrregular
	}
	return info.Mode()
}

func (f writeFailure) ready() bool {
	for path, mode := range f.modes {
		if outputMode(path) != mode {
			return true
		}
	}
	return time.Now().After(f.retry)
}

type watchedFile struct {
	bytes []byte
	ok    bool
}

func fingerprint(data []byte, ok bool) string {
	if !ok {
		return ""
	}
	digest := sha256.Sum256(data)
	return string(digest[:])
}

func (w *watchState) read(path string) ([]byte, bool) {
	v, _ := w.reads.LoadOrStore(path, sync.OnceValue(func() watchedFile {
		b, ok := readFileFromDisk(path)
		return watchedFile{b, ok}
	}))
	f := v.(func() watchedFile)()
	return f.bytes, f.ok
}

func (w *watchState) record(p plannedInput, o inputOutcome, code int) {
	deps := o.inputs
	if deps == nil {
		deps = make(map[string]string)
	}
	delete(w.failedWrites, p.path)
	if code == exitInputOutputError && o.readFailure == nil {
		// Unreadable directories and absent files have the same fingerprint.
		// Watch permissions and types separately. Locks and a full disk can
		// clear without changing metadata, so retry those at a slower rate.
		if w.failedWrites == nil {
			w.failedWrites = make(map[string]writeFailure)
		}
		failure := writeFailure{modes: make(map[string]os.FileMode), retry: time.Now().Add(5 * time.Second)}
		for _, path := range outputsOf(p) {
			failure.modes[path] = outputMode(path)
			failure.modes[filepath.Dir(path)] = outputMode(filepath.Dir(path))
		}
		w.failedWrites[p.path] = failure
	} else if code == exitSuccess {
		for _, path := range outputsOf(p) {
			b, ok := readFileFromDisk(path)
			deps[path] = fingerprint(b, ok)
		}
	}
	w.byInput[p.path] = deps
}

func (w *watchState) dirty(plan outputPlan) outputPlan {
	w.reads.Clear()
	dirty := outputPlan{folder: plan.folder}
	digests := make(map[string]string)
	for _, p := range plan.inputs {
		deps, known := w.byInput[p.path]
		changed := !known
		if f, ok := w.failedWrites[p.path]; ok && f.ready() {
			changed = true
		}
		for path, previous := range deps {
			digest, ok := digests[path]
			if !ok {
				b, present := w.read(path)
				digest = fingerprint(b, present)
				digests[path] = digest
			}
			if digest != previous {
				changed = true
				break
			}
		}
		if changed {
			dirty.inputs = append(dirty.inputs, p)
		}
	}
	return dirty
}

func watchInputs(compilers toolchain, plan outputPlan, command commandLine, out, errOut io.Writer) int {
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt)
	defer signal.Stop(stop)
	ticker := time.NewTicker(350 * time.Millisecond)
	defer ticker.Stop()
	command.changes = &watchState{byInput: make(map[string]map[string]string)}
	reporter := &errorReporter{output: errOut}
	for {
		dirty := command.changes.dirty(plan)
		if len(dirty.inputs) > 0 {
			code := buildPlan(compilers, dirty, command, out, reporter, 0)
			fmt.Fprintf(errOut, "cupbokki: %d input(s) processed, status %d. Watching for changes.\n", len(dirty.inputs), code)
		}
		select {
		case <-stop:
			return 0
		case <-ticker.C:
		}
	}
}

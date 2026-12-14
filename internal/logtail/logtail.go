// Package logtail keeps a host-local tail file beside a running job's log.
package logtail

import (
	"bytes"
	"context"
	"io"
	"os"
	"time"
)

// Suffix names the host-local file the controller keeps beside a running
// job's log: the newest part of the raw log, refreshed while the job runs
// and removed when it ends. It is NOT redacted (an owner-approved exception,
// see docs/proposal.md). It is read only by the local terminal UI and is never
// committed, posted or sent anywhere.
const Suffix = ".tail"

const (
	// tailBytes is how much of the log's end the tail file keeps.
	tailBytes = 64 << 10
	// defaultEvery is the refresh interval when every is not positive.
	defaultEvery = 2 * time.Second
)

// Write copies the last tailBytes of src to src+Suffix (0600, temp
// file and rename). When the copy starts mid-file the partial first line is
// dropped. A missing src is not an error.
func Write(src string) error {
	f, err := os.Open(src)
	if err != nil {
		return nil
	}
	defer func() { _ = f.Close() }() // read-only file: close error is not actionable
	fi, err := f.Stat()
	if err != nil {
		return err
	}
	off, cut := int64(0), false
	if fi.Size() > tailBytes {
		off, cut = fi.Size()-tailBytes, true
	}
	buf := make([]byte, fi.Size()-off)
	n, err := f.ReadAt(buf, off)
	if err != nil && err != io.EOF {
		return err
	}
	buf = buf[:n]
	if cut {
		if i := bytes.IndexByte(buf, '\n'); i >= 0 {
			buf = buf[i+1:]
		} else {
			buf = nil
		}
	}
	tmp := src + Suffix + ".tmp"
	if err := os.WriteFile(tmp, buf, 0o600); err != nil {
		return err
	}
	if err := os.Chmod(tmp, 0o600); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, src+Suffix); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

// Start refreshes src's tail file every interval until the returned stop
// function is called. stop waits for the goroutine, then removes the tail file,
// so it is safe to call before redaction and more than once. An empty src does
// nothing.
func Start(ctx context.Context, src string, every time.Duration) (stop func()) {
	if src == "" {
		return func() {}
	}
	if every <= 0 {
		every = defaultEvery
	}
	done, quit := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(done)
		t := time.NewTicker(every)
		defer t.Stop()
		_ = Write(src)
		for {
			select {
			case <-quit:
				return
			case <-ctx.Done():
				return
			case <-t.C:
				_ = Write(src)
			}
		}
	}()
	stopped := false
	return func() {
		if stopped {
			return
		}
		stopped = true
		close(quit)
		<-done
		_ = os.Remove(src + Suffix)
		_ = os.Remove(src + Suffix + ".tmp")
	}
}

package servecmd

import (
	"errors"
	"fmt"
	"slices"
)

// forceScanner marks a scanner to run on the next scanners tick.
func (w *wiring) forceScanner(name string) error {
	l := w.scanLoop.Load()
	if l == nil {
		return errors.New("the scanners loop is not running")
	}
	return l.Force(name)
}

// runNowFn returns the UI's run-now action. A scanner is forced for the next
// scanners tick and the loop is woken; a loop is only woken. The controller
// logs the wake as controller.wake reason=manual.
func runNowFn(force func(name string) error, wake func(reason string, names ...string), loops []string) func(kind, name string) (string, error) {
	return func(kind, name string) (string, error) {
		switch kind {
		case "scanner":
			if err := force(name); err != nil {
				return "", err
			}
			wake("manual", "scanners")
			return fmt.Sprintf("scanner %s queued; runs on the next scanners tick", name), nil
		case "loop":
			if !slices.Contains(loops, name) {
				return "", fmt.Errorf("unknown loop %q", name)
			}
			wake("manual", name)
			return "woke " + name, nil
		}
		return "", fmt.Errorf("unknown run-now kind %q", kind)
	}
}

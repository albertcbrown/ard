package servecmd

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

func TestRunNow(t *testing.T) {
	var forced, woke []string
	var reason string
	force := func(n string) error {
		if n == "bad" {
			return errors.New("unknown scanner")
		}
		forced = append(forced, n)
		return nil
	}
	wake := func(r string, names ...string) { reason, woke = r, append(woke, names...) }
	run := runNowFn(force, wake, []string{"scanners", "triage"})

	if line, err := run("scanner", "cve"); err != nil || !strings.Contains(line, "cve") {
		t.Fatalf("scanner: %q %v", line, err)
	}
	if !reflect.DeepEqual(forced, []string{"cve"}) || !reflect.DeepEqual(woke, []string{"scanners"}) || reason != "manual" {
		t.Errorf("forced %v woke %v reason %q", forced, woke, reason)
	}
	woke = nil
	if _, err := run("loop", "triage"); err != nil || !reflect.DeepEqual(woke, []string{"triage"}) {
		t.Errorf("loop: %v %v", err, woke)
	}
	woke = nil
	run2 := runNowFn(force, wake, knownLoops)
	if _, err := run2("loop", "issues"); err != nil || !reflect.DeepEqual(woke, []string{"issues"}) || reason != "manual" {
		t.Errorf("issues: %v %v %q", err, woke, reason)
	}
	woke = nil
	for _, c := range [][2]string{{"loop", "nope"}, {"scanner", "bad"}, {"other", "x"}} {
		if _, err := run(c[0], c[1]); err == nil {
			t.Errorf("%v: no error", c)
		}
	}
	if len(woke) != 0 {
		t.Errorf("woke %v on errors", woke)
	}
}

func TestForceScannerBeforeLoop(t *testing.T) {
	w := &wiring{}
	if err := w.forceScanner("cve"); err == nil {
		t.Error("no error before the loop exists")
	}
}

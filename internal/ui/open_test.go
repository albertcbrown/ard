package ui

import (
	"go/build"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/albertcbrown/ard/internal/snapshot"
)

func openSnap() snapshot.Snapshot {
	s := fixed()
	s.Open = []snapshot.OpenIssue{{Number: 12, Title: "\x1b[31mred\x1b[0m title",
		Block: &snapshot.BlockReason{Code: snapshot.BlockHeld, Clear: "remove ard:hold"}}}
	s.OpenAsOf = time.Date(2026, 11, 25, 12, 0, 0, 0, time.UTC)
	return s
}

func TestOpenIssuesTitlesCleaned(t *testing.T) {
	om := model(160, 50, openSnap())
	om.view = 5 // the shared body until view 4 lands (#673)
	out := Render(om)
	if strings.Contains(out, "\x1b[31m") {
		t.Fatal("raw escape in output")
	}
	plain := ansi.Strip(out)
	for _, want := range []string{"#12", "held: red title -> remove ard:hold", "as of 12:00:00Z"} {
		if !strings.Contains(plain, want) {
			t.Errorf("missing %q in:\n%s", want, plain)
		}
	}
}

func TestIdleAndNeedsYouShown(t *testing.T) {
	s := snapshot.Snapshot{
		Idle: snapshot.Idle{Code: snapshot.IdleNothing, Text: "nothing to do", NextScan: time.Date(2026, 11, 25, 13, 0, 0, 0, time.UTC)},
		NeedsYou: []snapshot.NeedsItem{{Code: "needs-human", Issue: 4, Title: "\x1b[1mT", Text: "stuck", Clear: "remove label"},
			{Code: "host-untrusted", Text: "no container", Clear: "set image"}},
	}
	im := model(80, 24, s)
	im.view = 5 // the shared body until view 4 lands (#673)
	plain := ansi.Strip(Render(im))
	for _, want := range []string{"idle nothing to do (next scan 13:00Z)", "Needs you (2)", "#4", "host", "host-untrusted"} {
		if !strings.Contains(plain, want) {
			t.Errorf("missing %q in:\n%s", want, plain)
		}
	}
}

func TestHelpHasGlossary(t *testing.T) {
	m := model(160, 50, fixed())
	m.help = true
	plain := ansi.Strip(Render(m))
	if !strings.Contains(plain, "Blocking reasons") {
		t.Fatal("no glossary heading")
	}
	for _, g := range snapshot.Glossary {
		if !strings.Contains(plain, g.Code+":") {
			t.Errorf("glossary lacks %s", g.Code)
		}
	}
}

func TestNoGitHubImport(t *testing.T) {
	pkg, err := build.ImportDir(".", 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, imp := range pkg.Imports {
		if strings.HasSuffix(imp, "/internal/github") || strings.Contains(imp, "/internal/github/") {
			t.Errorf("ui imports %s", imp)
		}
	}
}

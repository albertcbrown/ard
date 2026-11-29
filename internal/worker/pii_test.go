package worker

import (
	"io"
	"log/slog"
	"testing"

	"github.com/albertcbrown/ard/internal/closeout"
	"github.com/albertcbrown/ard/internal/executor"
	"github.com/albertcbrown/ard/internal/redact"
)

func piiJob() *job {
	d := Deps{Secrets: redact.NewSecrets, Scanner: redact.Builtin(), PII: redact.DefaultPII()}
	return &job{l: &Loop{d: d}, log: slog.New(slog.NewTextHandler(io.Discard, nil))}
}

func TestSummaryPII(t *testing.T) {
	cases := []struct {
		name, in, want string
	}{
		{"email and ip", "Fixed; ask bob@corp.test (10.1.2.3)", "Fixed; ask <email> (<ip>)"},
		{"allow-listed", "Co-Authored-By: noreply@anthropic.com", "Co-Authored-By: noreply@anthropic.com"},
		{"plain", "nothing here", "nothing here"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			jb := piiJob()
			jb.setSummary(t.Context(), executor.Handle{}, c.in)
			if jb.withheld || jb.summary != c.want {
				t.Errorf("summary %q withheld=%v, want %q", jb.summary, jb.withheld, c.want)
			}
		})
	}
}

func TestSummaryPIIFailsClosed(t *testing.T) {
	jb := piiJob()
	long := make([]byte, redact.DefaultMaxBytes+10)
	for i := range long {
		long[i] = 'a'
	}
	jb.setSummary(t.Context(), executor.Handle{}, string(long))
	if !jb.withheld || jb.summary != "" {
		t.Errorf("summary kept: withheld=%v len=%d", jb.withheld, len(jb.summary))
	}
}

func TestFetchedPII(t *testing.T) {
	cases := []struct {
		name string
		f    closeout.Fetched
		kept bool
	}{
		{"clean", closeout.Fetched{URL: "https://example.org/a", Path: "x/a"}, true},
		{"email in url", closeout.Fetched{URL: "https://example.org/bob@corp.test", Path: "x/a"}, false},
		{"ip in url", closeout.Fetched{URL: "http://10.1.2.3/a", Path: "x/a"}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			jb := piiJob()
			jb.setFetched(t.Context(), executor.Handle{}, []closeout.Fetched{c.f})
			if (jb.fetched != nil) != c.kept {
				t.Errorf("kept = %v, want %v", jb.fetched != nil, c.kept)
			}
		})
	}
}

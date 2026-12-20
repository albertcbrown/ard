package scanner

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/albertcbrown/ard/internal/executor"
	"github.com/albertcbrown/ard/internal/redact"
)

type errRedactor struct{}

func (errRedactor) Log(context.Context, string, string) (redact.LogResult, error) {
	return redact.LogResult{}, errors.New("boom")
}

func TestRedactRunLogs(t *testing.T) {
	tok := "gh" + "s_" + strings.Repeat("aB3dE5gH", 5)
	// Built from parts so no key block is ever a literal in the source.
	key := "-----BEGIN " + "RSA PRIVATE" + " KEY-----"
	raw := "token " + tok + "\nmail bob@corp.test ip 10.9.8.7 ok noreply@github.com\n"

	sec := redact.NewSecrets()
	if err := sec.Add("tok", tok); err != nil {
		t.Fatal(err)
	}
	real, err := redact.New(sec, redact.Options{PII: redact.DefaultPII()})
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name       string
		content    string
		mk         func(executor.Handle) (LogRedactor, error)
		wantRaw    bool // the log stays raw with a marker
		wantReason string
	}{
		{"clean", raw, func(executor.Handle) (LogRedactor, error) { return real, nil }, false, ""},
		{"flagged", raw + key + "\n", func(executor.Handle) (LogRedactor, error) { return real, nil }, true, "flagged"},
		{"redactor error", raw, func(executor.Handle) (LogRedactor, error) { return errRedactor{}, nil }, true, "error"},
		{"build error", raw, func(executor.Handle) (LogRedactor, error) { return nil, errors.New("bad rule") }, true, "error"},
		{"nil hook", raw, nil, true, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			h := executor.Handle{JobID: "J", LogPath: filepath.Join(dir, "job.log"), StdoutPath: filepath.Join(dir, "job.out"), Worktree: dir}
			for _, p := range []string{h.LogPath, h.StdoutPath} {
				if err := os.WriteFile(p, []byte(c.content), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			var logs strings.Builder
			log := slog.New(slog.NewTextHandler(&logs, nil))
			redactRunLogs(t.Context(), log, c.mk, h)

			for _, p := range []string{h.LogPath, h.StdoutPath} {
				b, err := os.ReadFile(p)
				if err != nil {
					t.Fatal(err)
				}
				leaked := strings.Contains(string(b), tok) || strings.Contains(string(b), "bob@corp.test") || strings.Contains(string(b), "10.9.8.7")
				if leaked != c.wantRaw {
					t.Errorf("%s: raw=%v want %v:\n%s", p, leaked, c.wantRaw, b)
				}
				if !c.wantRaw && !strings.Contains(string(b), "noreply@github.com") {
					t.Errorf("%s: lost the allow-listed address", p)
				}
				if st, _ := os.Stat(p); st.Mode().Perm() != 0o600 {
					t.Errorf("%s mode %v", p, st.Mode().Perm())
				}
				_, merr := os.Stat(p + UnredactedSuffix)
				if hasMarker := merr == nil; hasMarker != (c.wantReason != "") {
					t.Errorf("%s marker = %v, want reason %q", p, hasMarker, c.wantReason)
				}
				_, rerr := os.Stat(p + RedactedSuffix)
				if hasRed := rerr == nil; hasRed != !c.wantRaw {
					t.Errorf("%s redacted marker = %v, want %v", p, hasRed, !c.wantRaw)
				}
			}
			if left, _ := filepath.Glob(filepath.Join(dir, "*.redacting")); len(left) != 0 {
				t.Errorf("left %v", left)
			}
			if left, _ := filepath.Glob(filepath.Join(dir, ".redact-*")); len(left) != 0 {
				t.Errorf("left %v", left)
			}
			out := logs.String()
			if c.wantReason != "" && !strings.Contains(out, "scanner.log_unredacted") {
				t.Errorf("no event: %s", out)
			}
			if c.wantReason == "" && strings.Contains(out, "scanner.log_unredacted") {
				t.Errorf("unexpected event: %s", out)
			}
			for _, secret := range []string{tok, "bob@corp.test", "BEGIN"} {
				if strings.Contains(out, secret) {
					t.Errorf("log event holds finding text %q: %s", secret, out)
				}
			}
		})
	}
}

func TestRedactRunLogsMissingFiles(t *testing.T) {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	calls := 0
	mk := func(executor.Handle) (LogRedactor, error) { calls++; return errRedactor{}, nil }
	redactRunLogs(t.Context(), log, mk, executor.Handle{LogPath: filepath.Join(t.TempDir(), "none")})
	redactRunLogs(t.Context(), log, mk, executor.Handle{})
	if calls != 0 {
		t.Errorf("built a redactor for no log: %d", calls)
	}
}

func TestRedactPIIFindings(t *testing.T) {
	cases := []struct {
		name    string
		in      Finding
		want    Finding
		wantErr bool
	}{
		{"fields", Finding{Fingerprint: "fp", Title: "mail a@corp.test", Body: "host 10.1.2.3 and noreply@github.com", Group: "g +1 415 555 0100", Files: []string{"a.go"}},
			Finding{Fingerprint: "fp", Title: "mail <email>", Body: "host <ip> and noreply@github.com", Group: "g <phone>", Files: []string{"a.go"}}, false},
		{"fingerprint pii files nothing", Finding{Fingerprint: "k:a@corp.test", Title: "t"}, Finding{}, true},
		{"empty", Finding{}, Finding{}, false},
	}
	p := &Pipeline{}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fs := []Finding{c.in}
			err := p.redactPII(fs)
			if (err != nil) != c.wantErr {
				t.Fatalf("err = %v", err)
			}
			if err == nil && (fs[0].Title != c.want.Title || fs[0].Body != c.want.Body || fs[0].Group != c.want.Group || strings.Join(fs[0].Files, ",") != strings.Join(c.want.Files, ",")) {
				t.Errorf("got %+v want %+v", fs[0], c.want)
			}
		})
	}
}

func TestRedactedTail(t *testing.T) {
	long := strings.Repeat("é", 300)
	cases := []struct {
		name            string
		content         string
		redacted, unred bool
		size            int
		want            []string
		ok              bool
	}{
		{"no marker", "a\nb\n", false, false, 0, nil, false},
		{"both markers", "a\nb\n", true, true, 0, nil, false},
		{"unredacted only", "a\nb\n", false, true, 0, nil, false},
		{"last five non-empty", "1\n2\n\n3\n4\n  \n5\n6\n7\n", true, false, 0, []string{"3", "4", "5", "6", "7"}, true},
		{"fewer than five", "a\nb\n", true, false, 0, []string{"a", "b"}, true},
		{"blank only", "\n \n\n", true, false, 0, nil, true},
		{"control chars", "x\x1b[31mred\x07\n", true, false, 0, []string{"x[31mred"}, true},
		{"long line", long + "\n", true, false, 0, []string{strings.Repeat("é", 200)}, true},
		{"oversize", "", true, false, 1<<20 + 1, nil, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := filepath.Join(t.TempDir(), "job.log")
			body := []byte(c.content)
			if c.size > 0 {
				body = make([]byte, c.size)
			}
			if err := os.WriteFile(p, body, 0o600); err != nil {
				t.Fatal(err)
			}
			if c.redacted {
				_ = os.WriteFile(p+RedactedSuffix, nil, 0o600)
			}
			if c.unred {
				_ = os.WriteFile(p+UnredactedSuffix, nil, 0o600)
			}
			got, ok := RedactedTail(p, 5)
			if ok != c.ok || strings.Join(got, "|") != strings.Join(c.want, "|") {
				t.Errorf("got %q, %v; want %q, %v", got, ok, c.want, c.ok)
			}
		})
	}
	t.Run("symlink", func(t *testing.T) {
		d := t.TempDir()
		target := filepath.Join(d, "real")
		_ = os.WriteFile(target, []byte("secret\n"), 0o600)
		p := filepath.Join(d, "job.log")
		if err := os.Symlink(target, p); err != nil {
			t.Skip(err)
		}
		_ = os.WriteFile(p+RedactedSuffix, nil, 0o600)
		if got, ok := RedactedTail(p, 5); ok || got != nil {
			t.Errorf("symlink read: %q", got)
		}
	})
	if _, ok := RedactedTail("", 5); ok {
		t.Error("empty path")
	}
}

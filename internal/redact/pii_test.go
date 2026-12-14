package redact

import (
	"context"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPII(t *testing.T) {
	cases := []struct {
		name, in, want string
		counts         map[string]int
	}{
		{"plain", "mail bob@corp.test now", "mail <email> now", map[string]int{"pii:email": 1}},
		{"git log", "Author: A B <a@corp.test>", "Author: A B <<email>>", map[string]int{"pii:email": 1}},
		{"upper", "BOB@CORP.TEST", "<email>", map[string]int{"pii:email": 1}},
		{"noreply kept", "noreply@github.com NoReply@Anthropic.com", "noreply@github.com NoReply@Anthropic.com", nil},
		{"bot kept", "123+ard[bot]@users.noreply.github.com", "123+ard[bot]@users.noreply.github.com", nil},
		{"suffix trick", "x@users.noreply.github.com.evil.com", "<email>", map[string]int{"pii:email": 1}},
		{"two", "a@b.test, c@d.test", "<email>, <email>", map[string]int{"pii:email": 2}},
		{"mention and bare at", "@mention user@ foo@v1.2.3", "@mention user@ foo@v1.2.3", nil},
		{"ipv4", "from 10.1.2.3 port", "from <ip> port", map[string]int{"pii:ip": 1}},
		{"loopback kept", "127.0.0.1 0.0.0.0", "127.0.0.1 0.0.0.0", nil},
		{"not ips", "999.1.1.1 v1.2.3.4 1.2.3.4.5", "999.1.1.1 v1.2.3.4 1.2.3.4.5", nil},
		{"ipv6", "addr 2001:db8::1 end", "addr <ip> end", map[string]int{"pii:ip": 1}},
		{"ipv6 loopback kept", "::1 and ::", "::1 and ::", nil},
		{"time kept", "at 12:34:56 ok", "at 12:34:56 ok", nil},
		{"intl phone", "+1 415 555 0100", "<phone>", map[string]int{"pii:phone": 1}},
		{"paren phone", "call (415) 555-0100.", "call <phone>.", map[string]int{"pii:phone": 1}},
		{"dash phone", "415-555-0100", "<phone>", map[string]int{"pii:phone": 1}},
		{"not phones", "1700000000000 2026-11-28 1.2.3 " + strings.Repeat("ab12", 16), "1700000000000 2026-11-28 1.2.3 " + strings.Repeat("ab12", 16), nil},
		{"empty", "", "", nil},
		{"crlf no trailing nl", "a@b.test\r\nip 10.0.0.1", "<email>\r\nip <ip>", map[string]int{"pii:email": 1, "pii:ip": 1}},
		{"utf8 and invalid", "é\xff@b.test é a@b.test\xff", "é\xff@b.test é <email>\xff", map[string]int{"pii:email": 1}},
	}
	p := DefaultPII()
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, counts, err := p.Bytes([]byte(c.in))
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != c.want {
				t.Errorf("got %q want %q", got, c.want)
			}
			for k, v := range c.counts {
				if counts[k] != v {
					t.Errorf("count %s = %d want %d", k, counts[k], v)
				}
			}
			if c.counts == nil && len(counts) != 0 {
				t.Errorf("counts %v, want none", counts)
			}
			again, _, _ := p.Bytes(got)
			if string(again) != string(got) {
				t.Errorf("not idempotent: %q", again)
			}
		})
	}
}

func TestPIICustomAllow(t *testing.T) {
	p, err := NewPII(PIIOptions{AllowEmails: []string{"Ops@Corp.Test", "@pub.test"}, AllowNets: []netip.Prefix{netip.MustParsePrefix("10.0.0.0/8")}})
	if err != nil {
		t.Fatal(err)
	}
	got, _, _ := p.Bytes([]byte("ops@corp.test x@pub.test y@corp.test 10.1.1.1 11.1.1.1"))
	if want := "ops@corp.test x@pub.test <email> 10.1.1.1 <ip>"; string(got) != want {
		t.Errorf("got %q want %q", got, want)
	}
}

func TestPIIFailsClosed(t *testing.T) {
	if _, _, err := DefaultPII().Bytes([]byte(strings.Repeat("a", maxPIILine+1))); err == nil {
		t.Error("long line: want error")
	}
	for _, bad := range []string{"", "nodomain", "@", "a@", "a b@c.test", "a@b@c"} {
		if _, err := NewPII(PIIOptions{AllowEmails: []string{bad}}); err == nil {
			t.Errorf("allow %q: want error", bad)
		}
	}
	if _, err := NewPII(PIIOptions{AllowNets: []netip.Prefix{{}}}); err == nil {
		t.Error("bad net: want error")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := DefaultPII().stream(ctx, strings.NewReader("a@b.test\n"), &strings.Builder{}); err == nil {
		t.Error("cancelled ctx: want error")
	}
}

func TestRedactorPII(t *testing.T) {
	tok := "gh" + "s_" + randStr(21, 36)
	in := "token " + tok + " mail bob@corp.test ip 10.9.8.7 bot noreply@github.com\n"
	sec := NewSecrets()
	if err := sec.Add("tok", tok); err != nil {
		t.Fatal(err)
	}
	for _, withPII := range []bool{true, false} {
		r, err := New(sec, Options{PII: map[bool]*PII{true: DefaultPII()}[withPII]})
		if err != nil {
			t.Fatal(err)
		}
		dir := t.TempDir()
		src, dst := filepath.Join(dir, "src"), filepath.Join(dir, "dst")
		if err := os.WriteFile(src, []byte(in), 0o600); err != nil {
			t.Fatal(err)
		}
		res, err := r.Log(context.Background(), src, dst)
		if err != nil || res.Flagged {
			t.Fatalf("Log: %v flagged=%v", err, res.Flagged)
		}
		txt, err := r.Text(context.Background(), []byte(in))
		if err != nil || txt.Flagged {
			t.Fatalf("Text: %v", err)
		}
		disk, _ := os.ReadFile(dst)
		for name, got := range map[string]string{"clean": string(res.Clean), "disk": string(disk), "text": string(txt.Clean)} {
			if strings.Contains(got, tok) {
				t.Errorf("%s holds the token", name)
			}
			if has := strings.Contains(got, "bob@corp.test") || strings.Contains(got, "10.9.8.7"); has == withPII {
				t.Errorf("%s pii=%v: leftover mismatch: %q", name, withPII, got)
			}
			if !strings.Contains(got, "noreply@github.com") {
				t.Errorf("%s lost the allow-listed address", name)
			}
		}
		if withPII && res.Replaced["pii:email"] != 1 {
			t.Errorf("replaced %v", res.Replaced)
		}
		if left, _ := filepath.Glob(filepath.Join(dir, ".redact-*")); len(left) != 0 {
			t.Errorf("temp files left: %v", left)
		}
	}
}

func TestRedactorPIIFailsClosed(t *testing.T) {
	r, err := New(nil, Options{PII: DefaultPII()})
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	src, dst := filepath.Join(dir, "src"), filepath.Join(dir, "dst")
	if err := os.WriteFile(src, []byte(strings.Repeat("a", maxPIILine+10)+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Log(context.Background(), src, dst); err == nil {
		t.Error("Log: want error")
	}
	if _, err := os.Stat(dst); err == nil {
		t.Error("dst left behind")
	}
	if left, _ := filepath.Glob(filepath.Join(dir, ".redact-*")); len(left) != 0 {
		t.Errorf("temp files left: %v", left)
	}
	if _, err := r.Text(context.Background(), []byte(strings.Repeat("a", maxPIILine+10))); err == nil {
		t.Error("Text: want error")
	}
}

package redact

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/netip"
	"regexp"
	"strings"
)

// maxPIILine is the longest line the PII pass accepts. A longer line is an
// error, so the caller fails closed instead of committing unchecked text.
const maxPIILine = 1 << 20

// Fixed PII placeholders. None can form a scan hit or a new PII match.
const (
	PlaceholderEmail = "<email>"
	PlaceholderPhone = "<phone>"
	PlaceholderIP    = "<ip>"
)

// ErrPIILine is returned when a line exceeds the PII pass's line limit.
var ErrPIILine = errors.New("redact: pii: line too long")

// PIIOptions configure NewPII. Zero options select the default allow-list:
// noreply@github.com, noreply@anthropic.com, any @users.noreply.github.com
// address, loopback and unspecified IPs.
type PIIOptions struct {
	AllowEmails []string       // exact addresses, or "@domain" suffixes; case-insensitive
	AllowNets   []netip.Prefix // IP ranges that are kept
}

// PII replaces email addresses, phone numbers and IP addresses with fixed
// placeholders. It is immutable and safe for concurrent use.
type PII struct {
	emails   map[string]bool
	suffixes []string
	nets     []netip.Prefix
}

var defaultAllowEmails = []string{"noreply@github.com", "noreply@anthropic.com", "@users.noreply.github.com"}

var defaultAllowNets = []string{"127.0.0.0/8", "::1/128", "0.0.0.0/32", "::/128"}

// NewPII builds a PII pass. A malformed allow entry is an error. Entries in
// o are added to the defaults.
func NewPII(o PIIOptions) (*PII, error) {
	p := &PII{emails: map[string]bool{}}
	for _, e := range append(append([]string{}, defaultAllowEmails...), o.AllowEmails...) {
		e = strings.ToLower(strings.TrimSpace(e))
		switch {
		case e == "" || strings.ContainsAny(e, " \t<>,;") || strings.Count(e, "@") != 1:
			return nil, fmt.Errorf("redact: pii: bad allow-list email %q", e)
		case strings.HasPrefix(e, "@") && len(e) > 1:
			p.suffixes = append(p.suffixes, e)
		case strings.HasPrefix(e, "@") || strings.HasSuffix(e, "@"):
			return nil, fmt.Errorf("redact: pii: bad allow-list email %q", e)
		default:
			p.emails[e] = true
		}
	}
	for _, s := range defaultAllowNets {
		p.nets = append(p.nets, netip.MustParsePrefix(s))
	}
	for _, n := range o.AllowNets {
		if !n.IsValid() {
			return nil, errors.New("redact: pii: invalid allow-list network")
		}
		p.nets = append(p.nets, n)
	}
	return p, nil
}

var defaultPII = func() *PII {
	p, err := NewPII(PIIOptions{})
	if err != nil {
		panic(err)
	}
	return p
}()

// DefaultPII returns the pass with the default allow-list.
func DefaultPII() *PII { return defaultPII }

var (
	reEmail = regexp.MustCompile(`[A-Za-z0-9._%+\-]+@[A-Za-z0-9\-]+(?:\.[A-Za-z0-9\-]+)*\.[A-Za-z]{2,}`)
	reIPv4  = regexp.MustCompile(`[0-9]{1,3}(?:\.[0-9]{1,3}){3}`)
	reIPv6  = regexp.MustCompile(`[0-9A-Fa-f:.]*:[0-9A-Fa-f:.]*`)
	reIntl  = regexp.MustCompile(`\+[0-9][0-9 ().\-]{5,20}[0-9]`)
	reNANP  = regexp.MustCompile(`(?:\([0-9]{3}\) ?|[0-9]{3}[.\-])[0-9]{3}[.\-][0-9]{4}`)
)

func isAlnum(c byte) bool {
	return c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

// sub replaces each match of re in line for which repl returns a non-empty
// string. repl gets the match and the bytes before and after it (0 at an end).
func sub(line []byte, re *regexp.Regexp, kind string, counts map[string]int, repl func(m []byte, prev, next, next2 byte) string) []byte {
	locs := re.FindAllIndex(line, -1)
	if len(locs) == 0 {
		return line
	}
	var out []byte
	last := 0
	for _, l := range locs {
		var prev, next, next2 byte
		if l[0] > 0 {
			prev = line[l[0]-1]
		}
		if l[1] < len(line) {
			next = line[l[1]]
		}
		if l[1]+1 < len(line) {
			next2 = line[l[1]+1]
		}
		r := repl(line[l[0]:l[1]], prev, next, next2)
		if r == "" {
			continue
		}
		out = append(out, line[last:l[0]]...)
		out = append(out, r...)
		last = l[1]
		counts["pii:"+kind]++
	}
	if last == 0 {
		return line
	}
	return append(out, line[last:]...)
}

func (p *PII) emailAllowed(e string) bool {
	e = strings.ToLower(e)
	if p.emails[e] {
		return true
	}
	for _, s := range p.suffixes {
		if strings.HasSuffix(e, s) {
			return true
		}
	}
	return false
}

func (p *PII) ipAllowed(a netip.Addr) bool {
	a = a.Unmap()
	for _, n := range p.nets {
		if n.Contains(a) {
			return true
		}
	}
	return false
}

func (p *PII) line(l []byte, counts map[string]int) []byte {
	l = sub(l, reEmail, "email", counts, func(m []byte, prev, _, _ byte) string {
		if p.emailAllowed(string(m)) {
			return ""
		}
		return PlaceholderEmail
	})
	l = sub(l, reIPv6, "ip", counts, func(m []byte, prev, next, _ byte) string {
		if bytes.Count(m, []byte(":")) < 2 || isAlnum(prev) || isAlnum(next) {
			return ""
		}
		a, err := netip.ParseAddr(string(m))
		if err != nil || p.ipAllowed(a) {
			return ""
		}
		return PlaceholderIP
	})
	l = sub(l, reIPv4, "ip", counts, func(m []byte, prev, next, next2 byte) string {
		if isAlnum(prev) || isAlnum(next) || next == '.' && isDigit(next2) || prev == '.' {
			return ""
		}
		a, err := netip.ParseAddr(string(m))
		if err != nil || p.ipAllowed(a) {
			return ""
		}
		return PlaceholderIP
	})
	l = sub(l, reIntl, "phone", counts, func(m []byte, prev, _, _ byte) string {
		if isAlnum(prev) {
			return ""
		}
		n := 0
		for _, c := range m {
			if isDigit(c) {
				n++
			}
		}
		if n < 7 || n > 15 {
			return ""
		}
		return PlaceholderPhone
	})
	l = sub(l, reNANP, "phone", counts, func(m []byte, prev, next, _ byte) string {
		if isAlnum(prev) || isAlnum(next) || prev == '-' || next == '-' {
			return ""
		}
		return PlaceholderPhone
	})
	return l
}

// Bytes returns b with PII replaced and the counts keyed pii:email,
// pii:phone and pii:ip. A line over 1 MiB is an error.
func (p *PII) Bytes(b []byte) ([]byte, map[string]int, error) {
	var out bytes.Buffer
	counts, err := p.stream(context.Background(), bytes.NewReader(b), &out)
	if err != nil {
		return nil, nil, err
	}
	return out.Bytes(), counts, nil
}

// stream copies r to w line by line, replacing PII. A cancelled ctx or an
// over-long line is an error; w may then hold partial output.
func (p *PII) stream(ctx context.Context, r io.Reader, w io.Writer) (map[string]int, error) {
	counts := map[string]int{}
	br := bufio.NewReaderSize(r, 64<<10)
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		var line []byte
		var rerr error
		for {
			chunk, err := br.ReadSlice('\n')
			line = append(line, chunk...)
			if len(line) > maxPIILine {
				return nil, ErrPIILine
			}
			if errors.Is(err, bufio.ErrBufferFull) {
				continue
			}
			rerr = err
			break
		}
		if len(line) > 0 {
			body, nl := line, []byte(nil)
			if bytes.HasSuffix(body, []byte("\n")) {
				body, nl = body[:len(body)-1], []byte("\n")
				if bytes.HasSuffix(body, []byte("\r")) {
					body, nl = body[:len(body)-1], []byte("\r\n")
				}
			}
			if _, err := w.Write(append(append([]byte{}, p.line(body, counts)...), nl...)); err != nil {
				return nil, err
			}
		}
		if rerr != nil {
			if errors.Is(rerr, io.EOF) {
				return counts, nil
			}
			return nil, rerr
		}
	}
}

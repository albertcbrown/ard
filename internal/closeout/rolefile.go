package closeout

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/url"
	"os"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/bmatcuk/doublestar/v4"
	"gopkg.in/yaml.v3"

	"github.com/albertcbrown/ard/internal/triagelevel"
)

// Stage words of the jobs close-out handles.
const (
	StageTriage = "triage"
	StageWorker = "worker"
	StageReview = "review"
)

// Role file statuses and reviewer verdicts.
const (
	StatusDone         = "done"
	StatusBlocked      = "blocked"
	StatusNeedsHuman   = "needs-human"
	StatusNeedsNetwork = "needs-network"
	VerdictApprove     = "approve"
	VerdictChanges     = "changes"
)

// Finding severities, most serious first.
const (
	SeverityCritical = "critical"
	SeverityHigh     = "high"
	SeverityMedium   = "medium"
	SeverityLow      = "low"
	SeverityInfo     = "info"
)

// MaxFindings bounds the findings of one review; MaxFindingPath bounds a
// finding's file path in bytes.
const (
	MaxFindings    = 50
	MaxFindingPath = 300
)

// MaxFetched bounds the fetched inputs of one worker role file; MaxFetchedURL
// bounds a fetched URL in bytes.
const (
	MaxFetched    = 50
	MaxFetchedURL = 2000
)

// MaxNetwork bounds the network needs of one worker role file;
// MaxNetworkURL bounds a need's URL in bytes, MaxNetworkText its text fields
// in runes.
const (
	MaxNetwork     = 10
	MaxNetworkURL  = 300
	MaxNetworkText = 200
)

// MaxRoleFileBytes bounds a role file.
const MaxRoleFileBytes = 256 << 10

var (
	// ErrMissing means the role file does not exist.
	ErrMissing = errors.New("closeout: role file missing")
	// ErrMalformed means the role file exists but breaks the contract. It is
	// always wrapped with the reason.
	ErrMalformed = errors.New("closeout: malformed role file")
)

// RoleFile is the parsed .ard/<issue#>/<stage>-<role>.md.
type RoleFile struct {
	Role, Status, Verdict, Worker string
	// WorkerList is the lead's worker: when it was a YAML list (1 to 4
	// different names). Worker is "" then.
	WorkerList []string
	Attempt    int
	Next       []string // raw entries; see next.go
	Summary    string
	// Findings are a review's findings, in file order. Only a review may have
	// them (check).
	Findings []Finding
	// Fetched are the network inputs a worker records, in file order. Only a
	// worker may have them (check).
	Fetched []Fetched
	// Network are the inputs a needs-network worker asks for, in file order.
	// Only a needs-network worker has them (Parse, check).
	Network []NetworkNeed
	// Inputs are the inputs a triage engineer declares for the worker. Only
	// the triage engineer may have them (check).
	Inputs []Input
	// BlockedBy are the dependencies a triage engineer suggests (validated
	// by blockedOf; only the triage engineer may have them).
	BlockedBy []BlockedBy
	// Size, Risk and Areas are the triage engineer's assessment, validated
	// against the triagelevel vocabulary ("" and nil when absent). Only the
	// triage engineer may have them (check).
	Size, Risk string
	Areas      []string
	// Files are the globs the engineer expects the change to touch.
	Files []string
}

// Dependency kinds of a BlockedBy entry.
const (
	KindPrerequisite = "prerequisite"
	KindOverlap      = "overlap"
	KindNaming       = "naming"
	KindMigration    = "migration"

	// MaxBlockedBy bounds the dependencies kept per issue.
	MaxBlockedBy = 5
	// MaxBlockedWhy bounds the why text, in runes.
	MaxBlockedWhy = 200
)

// BlockedBy is one suggested "Blocked by" link: the issue that must go first.
type BlockedBy struct {
	Issue int
	Kind  string
	Why   string
}

// MaxInputs bounds the inputs of one engineer role file.
const (
	MaxInputs    = 10
	MaxInputPath = 200
)

// Input is one input the engineer declares: a repo path on main, who provides
// it ("human" or "worker") and an optional https URL it comes from.
type Input struct {
	Path, Provider, URL string
}

// NetworkNeed is one network input a worker could not fetch itself.
type NetworkNeed struct {
	What, URL, Why string
	Verify         string // optional
}

// Fetched is one input a worker fetched from the network.
type Fetched struct {
	URL        string // https only
	Date       string // YYYY-MM-DD
	Status     int    // HTTP status, 100..599
	SHA256     string // 64 lowercase hex; empty when the agent left it out, VerifyFetched computes it
	VerifiedBy string // an https URL, or "none"
	Path       string // repo-relative landing path
}

// Finding is one point a reviewer raised.
type Finding struct {
	File     string // repo-relative slash path
	Line     int    // 1-based; 0 means the whole file
	Severity string
	Blocking bool
	Message  string // untrusted agent text
}

// HasBlocking reports whether any finding blocks.
func HasBlocking(fs []Finding) bool {
	for _, f := range fs {
		if f.Blocking {
			return true
		}
	}
	return false
}

// DowngradeVerdict makes an approve that carries a blocking finding a
// changes verdict, and reports whether it did. A reviewer that blocks and
// approves in one breath is read conservatively; the job still succeeds.
func (rf *RoleFile) DowngradeVerdict() bool {
	if rf.Verdict == VerdictApprove && HasBlocking(rf.Findings) {
		rf.Verdict = VerdictChanges
		return true
	}
	return false
}

type rawFinding struct {
	File     *string `yaml:"file"`
	Line     *int    `yaml:"line"`
	Severity *string `yaml:"severity"`
	Blocking *bool   `yaml:"blocking"`
	Message  *string `yaml:"message"`
}

type rawFetched struct {
	URL        *string `yaml:"url"`
	Date       *string `yaml:"date"`
	Status     *int    `yaml:"status"`
	SHA256     *string `yaml:"sha256"`
	VerifiedBy *string `yaml:"verified_by"`
	Path       *string `yaml:"path"`
}

type rawNetwork struct {
	What   *string `yaml:"what"`
	URL    *string `yaml:"url"`
	Why    *string `yaml:"why"`
	Verify *string `yaml:"verify"`
}

type rawInput struct {
	Path     *string `yaml:"path"`
	Provider *string `yaml:"provider"`
	URL      *string `yaml:"url"`
}

type rawFront struct {
	Role    *string     `yaml:"role"`
	Status  *string     `yaml:"status"`
	Attempt *int        `yaml:"attempt"`
	Next    *[]string   `yaml:"next"`
	Verdict *string     `yaml:"verdict"`
	Worker  *workerNode `yaml:"worker"`

	Findings *[]rawFinding `yaml:"findings"`
	Fetched  *[]rawFetched `yaml:"fetched"`
	Network  *[]rawNetwork `yaml:"network"`
	Inputs   *[]rawInput   `yaml:"inputs"`

	BlockedBy *[]rawBlocked `yaml:"blocked_by"`

	Size  *string   `yaml:"size"`
	Risk  *string   `yaml:"risk"`
	Areas *[]string `yaml:"areas"`
	Files *[]string `yaml:"files"`
}

// rawBlocked is lenient on purpose: a bad entry is dropped, not fatal.
type rawBlocked struct {
	Issue any `yaml:"issue"`
	Kind  any `yaml:"kind"`
	Why   any `yaml:"why"`
}

func malformed(format string, a ...any) error {
	return fmt.Errorf("%w: %s", ErrMalformed, fmt.Sprintf(format, a...))
}

// Parse reads a role file: a first line of exactly "---", YAML, a line of
// exactly "---", then the summary. It checks the syntax and the field
// types; Check validates the fields against the job.
func Parse(b []byte) (RoleFile, error) {
	if len(b) > MaxRoleFileBytes {
		return RoleFile{}, malformed("file is %d bytes, max %d", len(b), MaxRoleFileBytes)
	}
	if !utf8.Valid(b) || bytes.IndexByte(b, 0) >= 0 {
		return RoleFile{}, malformed("not valid UTF-8 text")
	}
	b = bytes.TrimPrefix(b, []byte("\xef\xbb\xbf"))
	lines := strings.SplitAfter(string(b), "\n")
	fence := func(l string) bool { return strings.TrimSuffix(strings.TrimSuffix(l, "\n"), "\r") == "---" }
	if len(lines) == 0 || !fence(lines[0]) {
		return RoleFile{}, malformed("no opening --- line")
	}
	end := -1
	for i := 1; i < len(lines); i++ {
		if fence(lines[i]) {
			end = i
			break
		}
	}
	if end < 0 {
		return RoleFile{}, malformed("no closing --- line")
	}
	front := strings.Join(lines[1:end], "")
	summary := strings.TrimSpace(strings.Join(lines[end+1:], ""))

	var raw rawFront
	dec := yaml.NewDecoder(strings.NewReader(front))
	dec.KnownFields(true)
	if err := dec.Decode(&raw); err != nil {
		if errors.Is(err, io.EOF) {
			return RoleFile{}, malformed("empty frontmatter")
		}
		return RoleFile{}, malformed("frontmatter: %v", err)
	}
	if err := checkTypes(front); err != nil {
		return RoleFile{}, err
	}
	var extra rawFront
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		return RoleFile{}, malformed("frontmatter holds more than one document")
	}
	rf := RoleFile{Summary: summary}
	var err error
	switch {
	case raw.Role == nil:
		return RoleFile{}, malformed("missing role")
	case raw.Status == nil:
		return RoleFile{}, malformed("missing status")
	case raw.Attempt == nil:
		return RoleFile{}, malformed("missing attempt")
	}
	rf.Role, rf.Status, rf.Attempt = *raw.Role, *raw.Status, *raw.Attempt
	if raw.Verdict != nil {
		rf.Verdict = *raw.Verdict
	}
	if raw.Worker != nil {
		if raw.Worker.Kind == yaml.SequenceNode {
			for _, e := range raw.Worker.Content {
				rf.WorkerList = append(rf.WorkerList, e.Value)
			}
		} else {
			rf.Worker = raw.Worker.Value
		}
	}
	if raw.Next != nil {
		rf.Next = *raw.Next
	}
	if raw.Findings != nil {
		if rf.Findings, err = findingsOf(*raw.Findings); err != nil {
			return RoleFile{}, err
		}
	}
	if raw.Fetched != nil {
		if rf.Fetched, err = fetchedOf(*raw.Fetched); err != nil {
			return RoleFile{}, err
		}
	}
	if raw.Network != nil {
		if rf.Network, err = networkOf(*raw.Network); err != nil {
			return RoleFile{}, err
		}
	}
	if raw.Inputs != nil {
		if rf.Inputs, err = inputsOf(*raw.Inputs); err != nil {
			return RoleFile{}, err
		}
	}
	if raw.BlockedBy != nil {
		rf.BlockedBy = blockedOf(*raw.BlockedBy)
	}
	if raw.Size != nil {
		if triagelevel.SizeRank(*raw.Size) < 0 {
			return RoleFile{}, malformed("size %q is not S, M, L or XL", clip(*raw.Size, 40))
		}
		rf.Size = *raw.Size
	}
	if raw.Risk != nil {
		if triagelevel.RiskRank(*raw.Risk) < 0 {
			return RoleFile{}, malformed("risk %q is not low, medium or high", clip(*raw.Risk, 40))
		}
		rf.Risk = *raw.Risk
	}
	if raw.Areas != nil {
		if rf.Areas, err = areasOf(*raw.Areas); err != nil {
			return RoleFile{}, err
		}
	}
	if raw.Files != nil {
		if rf.Files, err = filesOf(*raw.Files); err != nil {
			return RoleFile{}, err
		}
	}
	switch rf.Status {
	case StatusDone, StatusBlocked, StatusNeedsHuman, StatusNeedsNetwork:
	default:
		return RoleFile{}, malformed("status %q is not done, blocked, needs-human or needs-network", clip(rf.Status, 40))
	}
	if rf.Status == StatusNeedsNetwork && len(rf.Network) == 0 {
		return RoleFile{}, malformed("status needs-network needs a network list")
	}
	if raw.Network != nil && rf.Status != StatusNeedsNetwork {
		return RoleFile{}, malformed("network is allowed only with status needs-network")
	}
	if rf.Attempt < 1 {
		return RoleFile{}, malformed("attempt %d is below 1", rf.Attempt)
	}
	if rf.Verdict != "" && rf.Verdict != VerdictApprove && rf.Verdict != VerdictChanges {
		return RoleFile{}, malformed("verdict %q is not approve or changes", clip(rf.Verdict, 40))
	}
	if rf.Summary == "" {
		return RoleFile{}, malformed("empty summary")
	}
	return rf, nil
}

// check applies the rules that depend on the job: the role name and where a
// verdict or worker field may appear.
func (rf RoleFile) check(j Job) error {
	if rf.Role != j.Role {
		return malformed("role %q does not match job role %q", clip(rf.Role, 40), j.Role)
	}
	if rf.Verdict != "" && j.Stage != StageReview {
		return malformed("verdict is allowed only on a review")
	}
	if j.Stage == StageReview && rf.Status == StatusDone && rf.Verdict == "" {
		return malformed("a done review needs verdict: approve or changes")
	}
	if len(rf.Findings) > 0 && j.Stage != StageReview {
		return malformed("findings are allowed only on a review")
	}
	if len(rf.Fetched) > 0 && j.Stage != StageWorker {
		return malformed("fetched is allowed only on a worker")
	}
	if len(rf.Inputs) > 0 && (j.Stage != StageTriage || j.Role != "engineer") {
		return malformed("inputs is allowed only for triage:engineer")
	}
	if len(rf.BlockedBy) > 0 && (j.Stage != StageTriage || j.Role != "engineer") {
		return malformed("blocked_by is allowed only for triage:engineer")
	}
	if (rf.Size != "" || rf.Risk != "" || len(rf.Areas) > 0 || len(rf.Files) > 0) && (j.Stage != StageTriage || j.Role != "engineer") {
		return malformed("size, risk, areas and files are allowed only for triage:engineer")
	}
	if rf.Status == StatusNeedsNetwork && j.Stage != StageWorker {
		return malformed("needs-network is allowed only on a worker")
	}
	if (rf.Worker != "" || len(rf.WorkerList) > 0) && (j.Stage != StageTriage || j.Role != "lead") {
		return malformed("worker is allowed only for triage:lead")
	}
	return nil
}

// findingsOf validates the findings of a review.
func findingsOf(raw []rawFinding) ([]Finding, error) {
	if len(raw) > MaxFindings {
		return nil, malformed("%d findings, max %d", len(raw), MaxFindings)
	}
	out := make([]Finding, 0, len(raw))
	for i, r := range raw {
		switch {
		case r.File == nil:
			return nil, malformed("finding %d: missing file", i+1)
		case r.Severity == nil:
			return nil, malformed("finding %d: missing severity", i+1)
		case r.Message == nil:
			return nil, malformed("finding %d: missing message", i+1)
		}
		f := Finding{File: *r.File, Severity: *r.Severity, Message: strings.TrimSpace(*r.Message)}
		if err := checkFindingPath(f.File); err != nil {
			return nil, malformed("finding %d: file %v", i+1, err)
		}
		switch f.Severity {
		case SeverityCritical, SeverityHigh, SeverityMedium, SeverityLow, SeverityInfo:
		default:
			return nil, malformed("finding %d: severity %q is not critical, high, medium, low or info", i+1, clip(f.Severity, 40))
		}
		if f.Message == "" {
			return nil, malformed("finding %d: empty message", i+1)
		}
		if r.Line != nil {
			if *r.Line < 1 {
				return nil, malformed("finding %d: line %d is below 1", i+1, *r.Line)
			}
			f.Line = *r.Line
		}
		f.Blocking = r.Blocking != nil && *r.Blocking
		out = append(out, f)
	}
	return out, nil
}

// fetchedOf validates the fetched inputs of a worker.
func fetchedOf(raw []rawFetched) ([]Fetched, error) {
	out, err := fetchedEntries(raw)
	if err != nil {
		return nil, &fetchedErr{err}
	}
	return out, nil
}

// fetchedErr marks a malformed-file error that comes from the fetched list.
type fetchedErr struct{ error }

func (e *fetchedErr) Unwrap() error { return e.error }

// IsFetchedError reports whether err is a parse error in the fetched list,
// the one kind of malformed role file a worker gets a retry for.
func IsFetchedError(err error) bool {
	var fe *fetchedErr
	return errors.As(err, &fe)
}

func fetchedEntries(raw []rawFetched) ([]Fetched, error) {
	if len(raw) > MaxFetched {
		return nil, malformed("%d fetched entries, max %d", len(raw), MaxFetched)
	}
	out := make([]Fetched, 0, len(raw))
	for i, r := range raw {
		n := i + 1
		switch {
		case r.URL == nil:
			return nil, malformed("fetched %d: missing url", n)
		case r.Date == nil:
			return nil, malformed("fetched %d: missing date", n)
		case r.Status == nil:
			return nil, malformed("fetched %d: missing status", n)
		case r.VerifiedBy == nil:
			return nil, malformed("fetched %d: missing verified_by", n)
		case r.Path == nil:
			return nil, malformed("fetched %d: missing path", n)
		}
		f := Fetched{URL: *r.URL, Date: *r.Date, Status: *r.Status, VerifiedBy: *r.VerifiedBy, Path: *r.Path}
		if r.SHA256 != nil {
			f.SHA256 = *r.SHA256
		}
		if err := checkHTTPS(f.URL); err != nil {
			return nil, malformed("fetched %d: url %v", n, err)
		}
		if _, err := time.Parse("2006-01-02", f.Date); err != nil {
			return nil, malformed("fetched %d: date %q is not YYYY-MM-DD", n, clip(f.Date, 40))
		}
		if f.Status < 100 || f.Status > 599 {
			return nil, malformed("fetched %d: status %d is not 100..599", n, f.Status)
		}
		if r.SHA256 != nil && !isSHA256(f.SHA256) {
			return nil, malformed("fetched %d: sha256 is not 64 lowercase hex characters", n)
		}
		if f.VerifiedBy != "none" {
			if err := checkHTTPS(f.VerifiedBy); err != nil {
				return nil, malformed("fetched %d: verified_by %v", n, err)
			}
		}
		if err := checkFindingPath(f.Path); err != nil {
			return nil, malformed("fetched %d: path %v", n, err)
		}
		for _, c := range f.Path {
			if c < ' ' || c == 0x7f || c == '`' || c == '<' || c == '>' {
				return nil, malformed("fetched %d: path has a control or forbidden character", n)
			}
		}
		out = append(out, f)
	}
	return out, nil
}

// networkOf validates the network needs of a worker.
func networkOf(raw []rawNetwork) ([]NetworkNeed, error) {
	if len(raw) < 1 || len(raw) > MaxNetwork {
		return nil, malformed("%d network entries, need 1 to %d", len(raw), MaxNetwork)
	}
	out := make([]NetworkNeed, 0, len(raw))
	for i, r := range raw {
		n := i + 1
		switch {
		case r.What == nil:
			return nil, malformed("network %d: missing what", n)
		case r.URL == nil:
			return nil, malformed("network %d: missing url", n)
		case r.Why == nil:
			return nil, malformed("network %d: missing why", n)
		}
		v := NetworkNeed{What: strings.TrimSpace(*r.What), URL: *r.URL, Why: strings.TrimSpace(*r.Why)}
		if r.Verify != nil {
			v.Verify = strings.TrimSpace(*r.Verify)
		}
		if len(v.URL) > MaxNetworkURL {
			return nil, malformed("network %d: url is %d bytes, max %d", n, len(v.URL), MaxNetworkURL)
		}
		if err := checkHTTPS(v.URL); err != nil {
			return nil, malformed("network %d: url %v", n, err)
		}
		for _, f := range []struct{ name, val string }{{"what", v.What}, {"why", v.Why}, {"verify", v.Verify}} {
			if f.val == "" && (f.name != "verify" || r.Verify != nil) {
				return nil, malformed("network %d: empty %s", n, f.name)
			}
			if utf8.RuneCountInString(f.val) > MaxNetworkText {
				return nil, malformed("network %d: %s is over %d characters", n, f.name, MaxNetworkText)
			}
			for _, c := range f.val {
				if c < ' ' || c == 0x7f || c == 0x85 || c == 0x2028 || c == 0x2029 {
					return nil, malformed("network %d: %s is not one line of text", n, f.name)
				}
			}
		}
		out = append(out, v)
	}
	return out, nil
}

// inputsOf validates the inputs of a triage engineer.
func inputsOf(raw []rawInput) ([]Input, error) {
	if len(raw) > MaxInputs {
		return nil, malformed("%d inputs, max %d", len(raw), MaxInputs)
	}
	out := make([]Input, 0, len(raw))
	for i, r := range raw {
		n := i + 1
		if r.Path == nil || strings.TrimSpace(*r.Path) == "" {
			return nil, malformed("input %d: missing path", n)
		}
		if r.Provider == nil || (*r.Provider != "human" && *r.Provider != "worker") {
			return nil, malformed("input %d: provider is not human or worker", n)
		}
		v := Input{Path: *r.Path, Provider: *r.Provider}
		if len(v.Path) > MaxInputPath {
			return nil, malformed("input %d: path is over %d bytes", n, MaxInputPath)
		}
		if r.URL != nil {
			v.URL = *r.URL
			if len(v.URL) > MaxNetworkURL {
				return nil, malformed("input %d: url is %d bytes, max %d", n, len(v.URL), MaxNetworkURL)
			}
			if err := checkHTTPS(v.URL); err != nil {
				return nil, malformed("input %d: url %v", n, err)
			}
		}
		out = append(out, v)
	}
	return out, nil
}

// areasOf validates the areas of a triage engineer: each must be in the
// vocabulary; duplicates are dropped; the list is capped at MaxAreas.
func areasOf(raw []string) ([]string, error) {
	if len(raw) > triagelevel.MaxAreas {
		return nil, malformed("%d areas, max %d", len(raw), triagelevel.MaxAreas)
	}
	var out []string
	seen := map[string]bool{}
	for i, a := range raw {
		if !triagelevel.ValidArea(a) {
			return nil, malformed("area %d: %q is not in the areas vocabulary", i+1, clip(a, 40))
		}
		if !seen[a] {
			seen[a] = true
			out = append(out, a)
		}
	}
	return out, nil
}

// Limits of the files list.
const (
	maxGlobs   = 50
	maxGlobLen = 200
)

// filesOf validates the engineer's expected-file globs: at most maxGlobs
// entries, each relative, without "..", and a valid doublestar pattern.
// Duplicates are dropped.
func filesOf(raw []string) ([]string, error) {
	if len(raw) > maxGlobs {
		return nil, malformed("%d files, max %d", len(raw), maxGlobs)
	}
	var out []string
	seen := map[string]bool{}
	for i, g := range raw {
		switch {
		case g == "" || len(g) > maxGlobLen:
			return nil, malformed("files entry %d is empty or over %d bytes", i+1, maxGlobLen)
		case strings.HasPrefix(g, "/"):
			return nil, malformed("files entry %d is absolute", i+1)
		case slices.Contains(strings.Split(g, "/"), ".."):
			return nil, malformed("files entry %d contains ..", i+1)
		case !doublestar.ValidatePattern(g):
			return nil, malformed("files entry %d is not a valid glob", i+1)
		}
		if !seen[g] {
			seen[g] = true
			out = append(out, g)
		}
	}
	return out, nil
}

// blockedOf validates the suggested dependencies. A bad entry (unknown kind,
// non-positive or non-integer issue, wrong types) is dropped with a log line;
// entries past MaxBlockedBy are cut. The caller drops self-references, closed
// and unlabelled targets, which need GitHub state.
func blockedOf(raw []rawBlocked) []BlockedBy {
	var out []BlockedBy
	for i, r := range raw {
		n, ok := r.Issue.(int)
		kind, _ := r.Kind.(string)
		why, _ := r.Why.(string)
		switch {
		case !ok || n <= 0:
			slog.Warn("closeout: blocked_by entry dropped", "entry", i+1, "reason", "issue is not a positive integer")
			continue
		case kind != KindPrerequisite && kind != KindOverlap && kind != KindNaming && kind != KindMigration:
			slog.Warn("closeout: blocked_by entry dropped", "entry", i+1, "reason", "unknown kind", "kind", clip(kind, 40))
			continue
		}
		if len(out) == MaxBlockedBy {
			slog.Warn("closeout: blocked_by truncated", "max", MaxBlockedBy)
			break
		}
		out = append(out, BlockedBy{Issue: n, Kind: kind, Why: cleanWhy(why)})
	}
	return out
}

// cleanWhy makes agent text safe for a comment: one line, no markdown or
// mentions, at most MaxBlockedWhy runes.
func cleanWhy(s string) string {
	s = strings.Map(func(r rune) rune {
		switch r {
		case '@', '`', '<', '>', '[', ']', '*', '_', '#', '|':
			return -1
		case '\n', '\r', '\t':
			return ' '
		}
		return r
	}, s)
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > MaxBlockedWhy {
		s = string(r[:MaxBlockedWhy])
	}
	return s
}

func isSHA256(s string) bool {
	if len(s) != 64 {
		return false
	}
	for _, c := range s {
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}

// checkHTTPS accepts a plain https URL with a host and no userinfo, and no
// character that could break out of a markdown code span.
func checkHTTPS(s string) error {
	if s == "" {
		return errors.New("is empty")
	}
	if len(s) > MaxFetchedURL {
		return fmt.Errorf("is %d bytes, max %d", len(s), MaxFetchedURL)
	}
	for _, c := range s {
		if c <= ' ' || c == 0x7f || c == '`' || c == '<' || c == '>' || c == '\\' {
			return errors.New("has a space, control or forbidden character")
		}
	}
	u, err := url.Parse(s)
	if err != nil || u.Scheme != "https" {
		return errors.New("is not an https URL")
	}
	if u.Host == "" || u.Hostname() == "" {
		return errors.New("has no host")
	}
	if u.User != nil {
		return errors.New("has userinfo")
	}
	return nil
}

// checkFindingPath accepts only a clean repo-relative slash path.
func checkFindingPath(p string) error {
	switch {
	case p == "":
		return errors.New("is empty")
	case len(p) > MaxFindingPath:
		return fmt.Errorf("is %d bytes, max %d", len(p), MaxFindingPath)
	case strings.ContainsAny(p, "\\\x00"):
		return errors.New("has a backslash or NUL")
	case strings.HasPrefix(p, "/"):
		return errors.New("is absolute")
	}
	for _, seg := range strings.Split(p, "/") {
		if seg == "" || seg == "." || seg == ".." {
			return errors.New("is not a clean relative path")
		}
	}
	return nil
}

// readRoleFile reads path without following a symlink.
func readRoleFile(path string) ([]byte, error) {
	fi, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, ErrMissing
	}
	if err != nil {
		return nil, fmt.Errorf("stat role file: %w", err)
	}
	if !fi.Mode().IsRegular() {
		return nil, malformed("not a regular file")
	}
	if fi.Size() > MaxRoleFileBytes {
		return nil, malformed("file is %d bytes, max %d", fi.Size(), MaxRoleFileBytes)
	}
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, ErrMissing
	}
	if err != nil {
		return nil, fmt.Errorf("read role file: %w", err)
	}
	return b, nil
}

// clip shortens untrusted text for a reason string.
func clip(s string, n int) string {
	r := []rune(s)
	if len(r) > n {
		return string(r[:n]) + "..."
	}
	return s
}

// findingsTypes checks the scalar tags of a findings sequence.
func findingsTypes(v *yaml.Node) bool {
	if v.Kind != yaml.SequenceNode {
		return false
	}
	for _, e := range v.Content {
		if e.Kind != yaml.MappingNode {
			return false
		}
		for i := 0; i+1 < len(e.Content); i += 2 {
			val := e.Content[i+1]
			if val.Kind != yaml.ScalarNode {
				return false
			}
			switch e.Content[i].Value {
			case "file", "severity", "message":
				if val.Tag != "!!str" {
					return false
				}
			case "line":
				if val.Tag != "!!int" {
					return false
				}
			case "blocking":
				if val.Tag != "!!bool" {
					return false
				}
			}
		}
	}
	return true
}

// fetchedTypes checks the scalar tags of a fetched sequence.
func fetchedTypes(v *yaml.Node) bool {
	if v.Kind != yaml.SequenceNode {
		return false
	}
	for _, e := range v.Content {
		if e.Kind != yaml.MappingNode {
			return false
		}
		for i := 0; i+1 < len(e.Content); i += 2 {
			val := e.Content[i+1]
			if val.Kind != yaml.ScalarNode {
				return false
			}
			switch e.Content[i].Value {
			case "url", "sha256", "verified_by", "path":
				if val.Tag != "!!str" {
					return false
				}
			case "date":
				if val.Tag != "!!str" && val.Tag != "!!timestamp" {
					return false
				}
			case "status":
				if val.Tag != "!!int" {
					return false
				}
			}
		}
	}
	return true
}

// networkTypes checks the scalar tags of a network sequence.
func networkTypes(v *yaml.Node) bool {
	if v.Kind != yaml.SequenceNode {
		return false
	}
	for _, e := range v.Content {
		if e.Kind != yaml.MappingNode {
			return false
		}
		for i := 0; i+1 < len(e.Content); i += 2 {
			val := e.Content[i+1]
			if val.Kind != yaml.ScalarNode || val.Tag != "!!str" {
				return false
			}
		}
	}
	return true
}

// checkTypes rejects scalars yaml.v3 would coerce: role, status, verdict and
// worker must be strings, attempt an integer, next a list of strings.
func checkTypes(front string) error {
	var doc yaml.Node
	if err := yaml.Unmarshal([]byte(front), &doc); err != nil || len(doc.Content) == 0 {
		return malformed("frontmatter: unreadable")
	}
	m := doc.Content[0]
	if m.Kind != yaml.MappingNode {
		return malformed("frontmatter is not a mapping")
	}
	for i := 0; i+1 < len(m.Content); i += 2 {
		key, v := m.Content[i].Value, m.Content[i+1]
		ok := true
		switch key {
		case "role", "status", "verdict":
			ok = v.Kind == yaml.ScalarNode && v.Tag == "!!str"
		case "worker":
			ok = v.Kind == yaml.ScalarNode && v.Tag == "!!str"
			if v.Kind == yaml.SequenceNode {
				ok = true
				for _, e := range v.Content {
					if e.Kind != yaml.ScalarNode || e.Tag != "!!str" {
						ok = false
					}
				}
				if ok && !workerListOK(len(v.Content), v.Content) {
					return malformed("field worker: a list needs 1 to 4 different names")
				}
			}
		case "attempt":
			ok = v.Kind == yaml.ScalarNode && v.Tag == "!!int"
		case "findings":
			ok = findingsTypes(v)
		case "fetched":
			ok = fetchedTypes(v)
		case "network":
			ok = networkTypes(v)
		case "size", "risk":
			ok = v.Kind == yaml.ScalarNode && v.Tag == "!!str"
		case "areas", "files":
			ok = v.Kind == yaml.SequenceNode
			for _, e := range v.Content {
				if e.Kind != yaml.ScalarNode || e.Tag != "!!str" {
					ok = false
				}
			}
		case "next":
			ok = v.Kind == yaml.SequenceNode
			for _, e := range v.Content {
				if e.Kind != yaml.ScalarNode || e.Tag != "!!str" {
					ok = false
				}
			}
		}
		if !ok {
			return malformed("field %s: wrong type", key)
		}
	}
	return nil
}

// MaxWorkerList is the longest worker list a lead may name.
const MaxWorkerList = 4

// workerListOK reports whether a worker list has 1 to MaxWorkerList different
// names.
func workerListOK(n int, nodes []*yaml.Node) bool {
	if n < 1 || n > MaxWorkerList {
		return false
	}
	seen := map[string]bool{}
	for _, e := range nodes {
		if seen[e.Value] {
			return false
		}
		seen[e.Value] = true
	}
	return true
}

// workerNode keeps the worker field as its YAML node: text or a list.
type workerNode struct{ yaml.Node }

// UnmarshalYAML keeps the node; checkTypes has already judged its type.
func (w *workerNode) UnmarshalYAML(n *yaml.Node) error {
	w.Node = *n
	return nil
}

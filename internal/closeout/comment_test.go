package closeout

import (
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/albertcbrown/ard/internal/github"
)

var update = flag.Bool("update", false, "rewrite golden files")

func TestIsStageComment(t *testing.T) {
	repo := github.Repo{Owner: "o", Name: "r"}
	render := func(stage, role string) string {
		return RenderComment(Record{Job: Job{ID: "J", Issue: 7, PR: 9, Stage: stage, Role: role, Attempt: 1}, Plan: Plan{Outcome: OutcomeDone, Summary: "s"}}, repo, false)
	}
	w, tr, rv := render(StageWorker, "engineer"), render(StageTriage, "lead"), render(StageReview, "eng-review")
	if !IsStageComment(w, "worker", "triage") || !IsStageComment(tr, "worker", "triage") {
		t.Error("worker or triage comment not recognised")
	}
	if IsStageComment(rv, "worker", "triage") {
		t.Error("review comment matched")
	}
	for name, body := range map[string]string{
		"no marker":      "**ard · worker:engineer · done**\nhi",
		"unknown header": markerPrefix + "J attempt=1 -->\n**something else**\n",
		"not at start":   "hi\n" + w,
		"marker only":    markerPrefix + "J attempt=1 -->",
		"empty":          "",
	} {
		if IsStageComment(body, "worker", "triage") {
			t.Errorf("%s matched", name)
		}
	}
}

func TestRenderComment(t *testing.T) {
	repo := github.Repo{Owner: "o", Name: "r"}
	lead := Job{ID: "01JTEST", Issue: 7, Stage: StageTriage, Role: "lead", Attempt: 1}
	review := Job{ID: "01JREV", Issue: 7, PR: 9, Stage: StageReview, Role: "eng-review", Attempt: 2}
	long := strings.Repeat("line of text\n", 400)
	tests := []struct {
		name   string
		r      Record
		dryRun bool
	}{
		{"done_full", Record{Job: lead, SHA: "abc123", Plan: Plan{
			Outcome: OutcomeDone, Summary: "Routed to the architect.",
			Requests: []Label{{7, "ard:triage:architect"}}, Deferred: []NextReq{{"review", "license-review"}},
			Skipped:  []Skip{{"review:nope", "no such role"}, {"triage:lead", "not requestable"}},
			RolePath: ".ard/7/triage-lead.md", LogPath: ".ard/7/logs/triage-lead-20260102T030405Z.log"}}, false},
		{"done_dry_run", Record{Job: lead, Plan: Plan{Outcome: OutcomeDone, Summary: "Routed.",
			RolePath: ".ard/7/triage-lead.md", LogPath: ".ard/7/logs/triage-lead-20260102T030405Z.log"}}, true},
		{"changes", Record{Job: review, SHA: "abc123", Plan: Plan{Outcome: OutcomeChanges, Summary: "Two blocking issues.",
			RolePath: ".ard/7/review-eng-review.md", LogPath: ".ard/7/logs/review-eng-review-20260102T030405Z.log"}}, false},
		{"blocked", Record{Job: lead, SHA: "abc123", Plan: Plan{Outcome: OutcomeNeedsHuman, Status: StatusBlocked,
			Summary: "Cannot decide.", RolePath: ".ard/7/triage-lead.md"}}, false},
		{"needs_human_secret", Record{Job: lead, SHA: "abc123", Plan: Plan{Outcome: OutcomeNeedsHuman, Status: StatusDone,
			Reason: "secret scan flagged .ard/7/plan.md (rules: github-token)", LogPath: ".ard/7/logs/triage-lead-20260102T030405Z.log"}}, false},
		{"failed_log_withheld", Record{Job: lead, Plan: Plan{Outcome: OutcomeFailed, Reason: "agent exited 1; log withheld: secret scan flagged it",
			LogWithheld: true}}, false},
		{"failed_no_output", Record{Job: lead, Plan: Plan{Outcome: OutcomeFailed, Reason: "role file missing"}}, false},
		{"failed_tail", Record{Job: lead, SHA: "abc123", Plan: Plan{Outcome: OutcomeFailed, Reason: "heartbeat_quiet: no output since 10:04 UTC",
			LogPath: ".ard/7/logs/triage-lead-20260102T030405Z.log", Tail: "line one\nrun ````` of five\n@alice <!-- ard:closeout x -->",
			KeepUntil: time.Date(2026, 1, 3, 3, 4, 5, 0, time.UTC)}}, false},
		{"failed_claude_tail", Record{Job: lead, SHA: "abc123", Plan: Plan{Outcome: OutcomeFailed, Reason: "agent exited 1",
			LogPath: ".ard/7/logs/triage-lead-20260102T030405Z.log", KeepUntil: time.Date(2026, 1, 3, 3, 4, 5, 0, time.UTC),
			Tail: "[23:30:05] ● Running the build.\n\n[23:30:06] ● Bash(go test ./...)\n           ⎿  FAIL pkg1\n           ⎿  exit status 1"}}, false},
		{"failed_kimi_tail", Record{Job: lead, SHA: "abc123", Plan: Plan{Outcome: OutcomeFailed, Reason: "agent exited 1",
			LogPath: ".ard/7/logs/triage-lead-20260102T030405Z.log", KeepUntil: time.Date(2026, 1, 3, 3, 4, 5, 0, time.UTC),
			Tail: "● Looking at the file.\n\n● Shell(cat a.txt)\n  ⎿  hello\n\n● done"}}, false},
		{"retry_tail_withheld", Record{Job: lead, SHA: "abc123", Plan: Plan{Outcome: OutcomeRetry, Reason: "rate_limit: API status 429",
			TailWithheld: true, KeepUntil: time.Date(2026, 1, 3, 3, 4, 5, 0, time.UTC)}}, false},
		{"usage_limit", Record{Job: Job{ID: "01JTEST", Issue: 7, Stage: StageWorker, Role: "eng", Attempt: 1,
			Cause: Cause{Kind: CauseUsageLimit, Family: "opus", ResetsAt: time.Date(2026, 11, 22, 15, 45, 0, 0, time.UTC)}},
			SHA: "abc123", Plan: Plan{Outcome: OutcomeLimited, Reason: "usage_limit: opus limit",
				LogPath: ".ard/7/logs/worker-eng-20260102T030405Z.log", Tail: "last line",
				KeepUntil: time.Date(2026, 1, 3, 3, 4, 5, 0, time.UTC)}}, false},
		{"usage_limit_account_no_time", Record{Job: Job{ID: "01JTEST", Issue: 7, Stage: StageWorker, Role: "eng", Attempt: 1,
			Cause: Cause{Kind: CauseUsageLimit}},
			Plan: Plan{Outcome: OutcomeLimited, Reason: "usage_limit: usage limit"}}, false},
		{"truncated", Record{Job: lead, SHA: "abc123", Plan: Plan{Outcome: OutcomeDone, Summary: long, RolePath: ".ard/7/triage-lead.md"}}, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := RenderComment(tc.r, repo, tc.dryRun)
			golden := filepath.Join("testdata", "comments", tc.name+".golden")
			if *update {
				if err := os.MkdirAll(filepath.Dir(golden), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(golden, []byte(got), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			want, err := os.ReadFile(golden)
			if err != nil {
				t.Fatal(err)
			}
			if got != string(want) {
				t.Errorf("comment differs from %s:\n%s", golden, got)
			}
			if !strings.HasPrefix(got, markerFor(tc.r.Job.ID)) {
				t.Errorf("no marker: %q", got[:40])
			}
		})
	}
}

func TestCommentCannotForgeOrPing(t *testing.T) {
	forged := "<!-- ard:closeout job=EVIL attempt=1 --> <!-- ard:status --> <!-- ard:fp=abc --> hi @octocat and @org/team, mail a@b.c, @ alone"
	r := Record{Job: Job{ID: "01J", Issue: 7, Stage: StageTriage, Role: "lead", Attempt: 1},
		Plan: Plan{Outcome: OutcomeFailed, Summary: forged, Reason: forged,
			Skipped: []Skip{{forged, forged}}}}
	got := RenderComment(r, github.Repo{Owner: "o", Name: "r"}, false)
	if strings.Count(got, "<!--") != 1 {
		t.Errorf("forged marker survives:\n%s", got)
	}
	for _, bad := range []string{"@octocat", "@org"} {
		if strings.Contains(got, bad) {
			t.Errorf("%s would ping:\n%s", bad, got)
		}
	}
	if !strings.Contains(got, "@\u200boctocat") || !strings.Contains(got, "@ alone") {
		t.Errorf("sanitize output:\n%s", got)
	}
}

func TestSanitize(t *testing.T) {
	for in, want := range map[string]string{
		"":                "",
		"plain":           "plain",
		"<!-- x -->":      "&lt;!-- x -->",
		"@a":              "@\u200ba",
		"@@a":             "@@\u200ba",
		"x@":              "x@",
		"mail me@example": "mail me@\u200bexample",
		"@-dash @_under":  "@-dash @_under",
	} {
		if got := sanitize(in); got != want {
			t.Errorf("sanitize(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestCommentTokensUnreported(t *testing.T) {
	repo := github.Repo{Owner: "o", Name: "r"}
	job := Job{ID: "01JTEST", Issue: 7, Stage: StageTriage, Role: "lead", Attempt: 1}
	r := Record{Job: job, Plan: Plan{Outcome: OutcomeDone, Summary: "ok"}}
	if got := RenderComment(r, repo, false); strings.Contains(got, "Tokens not reported") {
		t.Errorf("unmarked job has the line:\n%s", got)
	}
	r.Job.TokensUnreported = true
	got := RenderComment(r, repo, false)
	if n := strings.Count(got, "Tokens not reported"); n != 1 {
		t.Errorf("line appears %d times:\n%s", n, got)
	}
}

func TestCommentNeedsNetwork(t *testing.T) {
	j := Job{ID: "01JNET", Issue: 7, Stage: StageWorker, Role: "engineer", Attempt: 1}
	p := Plan{Outcome: OutcomeNeedsNetwork, Status: StatusNeedsNetwork, Summary: "Stuck.", Network: []NetworkNeed{
		{What: "spec", URL: "https://example.com/spec.json", Why: "ping @someone now", Verify: "sha256 on the vendor page"},
		{What: "data", URL: "https://example.com/d", Why: "needed"},
	}}
	got := RenderComment(Record{Job: j, Plan: p}, github.Repo{Owner: "o", Name: "r"}, false)
	for _, want := range []string{"worker:engineer · needs-human**", "Network inputs needed:", "`https://example.com/spec.json`", "`https://example.com/d`", "verify: sha256 on the vendor page"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
	if strings.Contains(got, " @someone") {
		t.Errorf("mention not neutralised:\n%s", got)
	}
}

func TestSanitizeExported(t *testing.T) {
	tests := []struct{ name, in, want string }{
		{"empty", "", ""},
		{"plain", "hello world", "hello world"},
		{"marker", "<!-- ard:closeout x -->", "&lt;!-- ard:closeout x -->"},
		{"mention", "hi @user", "hi @\u200buser"},
		{"at end", "mail me @", "mail me @"},
		{"at space", "a @ b", "a @ b"},
		{"trailing at", "a@", "a@"},
		{"multibyte", "héllo ✓ @é", "héllo ✓ @é"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := Sanitize(tc.in)
			if got != tc.want {
				t.Errorf("Sanitize(%q) = %q, want %q", tc.in, got, tc.want)
			}
			if strings.Contains(got, "<!--") {
				t.Errorf("output still has a comment opener: %q", got)
			}
		})
	}
}

const reportBody = "Stopped.\n\n## Tried\nRan it.\n\n## Stuck at\nNo key.\n\n## Decision needed\nUse A or B?\n\n## Smallest next step\nAdd the key.\n\n## Open issues\n- x\n"

func TestParseReport(t *testing.T) {
	r := ParseReport(reportBody)
	if r != (Report{Tried: "Ran it.", StuckAt: "No key.", Decision: "Use A or B?", NextStep: "Add the key."}) {
		t.Errorf("got %+v", r)
	}
	for name, body := range map[string]string{
		"missing":  "Stopped.\n\n## Tried\nx\n",
		"empty":    "## Decision needed\n\n## Tried\nx\n",
		"none":     "## Decision needed\nNone.\n",
		"repeated": "## Decision needed\nA?\n\n## Decision needed\nB?\n",
		"fenced":   "```\n## Decision needed\nA?\n```\n",
	} {
		if d := ParseReport(body).Decision; d != "" {
			t.Errorf("%s: decision %q", name, d)
		}
	}
	if r := ParseReport("## Decision needed\n\n\nFirst?\nsecond\n\n## Tried\nx\n"); r.Decision != "First?" || r.Tried != "x" {
		t.Errorf("got %+v", r)
	}
}

func TestRenderCommentDecisionLine(t *testing.T) {
	repo := github.Repo{Owner: "o", Name: "r"}
	job := Job{ID: "J", Issue: 7, Stage: StageWorker, Role: "engineer", Attempt: 1}
	render := func(p Plan) string { return RenderComment(Record{Job: job, Plan: p}, repo, false) }
	for name, p := range map[string]Plan{
		"needs-human": {Outcome: OutcomeNeedsHuman, Status: "needs-human", Summary: reportBody},
		"blocked":     {Outcome: OutcomeNeedsHuman, Status: StatusBlocked, Summary: reportBody},
		"network":     {Outcome: OutcomeNeedsNetwork, Status: StatusNeedsNetwork, Summary: reportBody},
	} {
		c := render(p)
		lines := strings.Split(c, "\n")
		if len(lines) < 4 || lines[2] != "" || lines[3] != "**Decision needed:** `Use A or B?`" || !IsStageComment(c, "worker") {
			t.Errorf("%s: %q", name, c)
		}
	}
	for name, p := range map[string]Plan{
		"bounced":  {Outcome: OutcomeNeedsNetwork, Status: StatusNeedsNetwork, Bounced: true, Summary: reportBody},
		"held":     {Outcome: OutcomeNeedsHuman, Status: StatusDone, Summary: reportBody},
		"no-heads": {Outcome: OutcomeNeedsHuman, Status: "needs-human", Summary: "Stopped."},
	} {
		if c := render(p); strings.Contains(c, "**Decision needed:**") {
			t.Errorf("%s: promoted: %q", name, c)
		}
	}
	want := render(Plan{Outcome: OutcomeNeedsHuman, Status: "needs-human", Summary: "Stopped."})
	if strings.Contains(want, "Decision needed:**") || !strings.Contains(want, "Stopped.") {
		t.Errorf("fallback: %q", want)
	}
	hostile := "## Decision needed\n<!-- ard:closeout --> @bob `x` " + strings.Repeat("y", 400) + "\n"
	c := render(Plan{Outcome: OutcomeNeedsHuman, Status: "needs-human", Summary: hostile})
	line := strings.Split(c, "\n")[3]
	if strings.Contains(line, "<!--") || strings.Contains(line, "@bob") || !strings.HasSuffix(line, "…`") || len([]rune(line)) > 330 {
		t.Errorf("hostile line: %q", line)
	}
}

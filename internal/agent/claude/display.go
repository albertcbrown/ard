package claude

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/albertcbrown/ard/internal/agent"
)

var _ agent.Displayer = (*Adapter)(nil)

type displayContent struct {
	Type     string          `json:"type"`
	Text     string          `json:"text"`
	Thinking string          `json:"thinking"`
	Name     string          `json:"name"`
	Input    json.RawMessage `json:"input"`
	Content  json.RawMessage `json:"content"`
	IsError  bool            `json:"is_error"`
}

type displayEvent struct {
	Type    string `json:"type"`
	Subtype string `json:"subtype"`
	Result  string `json:"result"`
	IsError bool   `json:"is_error"`
	Error   string `json:"error"`

	Timestamp string `json:"timestamp"`
	WrittenAt string `json:"written_at"`
	Usage     struct {
		InputTokens   int `json:"input_tokens"`
		OutputTokens  int `json:"output_tokens"`
		CacheRead     int `json:"cache_read_input_tokens"`
		CacheCreation int `json:"cache_creation_input_tokens"`
	} `json:"usage"`

	DurationMS int64   `json:"duration_ms"`
	NumTurns   int     `json:"num_turns"`
	CostUSD    float64 `json:"total_cost_usd"`
	Message    struct {
		Content json.RawMessage `json:"content"`
		Usage   struct {
			OutputTokens int `json:"output_tokens"`
		} `json:"usage"`
	} `json:"message"`
}

// Display implements agent.Displayer for Claude Code stream-json.
func (*Adapter) Display(line []byte) []agent.DisplayLine {
	if len(strings.TrimSpace(string(line))) == 0 {
		return nil
	}
	var ev displayEvent
	if err := json.Unmarshal(line, &ev); err != nil || ev.Type == "" {
		return agent.PlainOrMalformed(line)
	}
	out := display(ev)
	if t := eventTime(ev); !t.IsZero() {
		for i := range out {
			out[i].Time = t
		}
	}
	return out
}

// eventTime is the event's timestamp, else written_at; zero when absent or
// malformed.
func eventTime(ev displayEvent) time.Time {
	for _, s := range []string{ev.Timestamp, ev.WrittenAt} {
		if s == "" {
			continue
		}
		if t, err := time.Parse(time.RFC3339Nano, s); err == nil {
			return t
		}
	}
	return time.Time{}
}

func display(ev displayEvent) []agent.DisplayLine {
	switch ev.Type {
	case "system":
		if ev.Subtype == "api_retry" {
			msg := "api retry"
			if ev.Error != "" {
				msg += ": " + ev.Error
			}
			return []agent.DisplayLine{{Kind: agent.KindError, Text: msg}}
		}
		return nil
	case "result":
		if ev.IsError {
			t := ev.Result
			if t == "" {
				t = ev.Subtype
			}
			return []agent.DisplayLine{{Kind: agent.KindError, Text: t, Body: t}}
		}
		return []agent.DisplayLine{{Kind: agent.KindDone, Text: doneText(ev.DurationMS, ev.NumTurns, ev.CostUSD),
			Status: ev.Subtype, Turns: ev.NumTurns, DurationMS: ev.DurationMS, CostUSD: ev.CostUSD, Result: ev.Result,
			InputTokens: ev.Usage.InputTokens, OutputTokens: ev.Usage.OutputTokens,
			CacheTokens: ev.Usage.CacheRead + ev.Usage.CacheCreation}}
	case "assistant", "user":
	default:
		return nil
	}
	var blocks []displayContent
	if json.Unmarshal(ev.Message.Content, &blocks) != nil {
		var s string
		if json.Unmarshal(ev.Message.Content, &s) == nil && ev.Type == "assistant" && s != "" {
			return []agent.DisplayLine{{Kind: agent.KindText, Text: s}}
		}
		return nil
	}
	var out []agent.DisplayLine
	for _, b := range blocks {
		switch b.Type {
		case "thinking":
			if strings.TrimSpace(b.Thinking) != "" {
				out = append(out, agent.DisplayLine{Kind: agent.KindThinking, Text: b.Thinking, Tokens: ev.Message.Usage.OutputTokens})
			}
		case "text":
			if strings.TrimSpace(b.Text) != "" {
				out = append(out, agent.DisplayLine{Kind: agent.KindText, Text: b.Text})
			}
		case "tool_use":
			out = append(out, agent.DisplayLine{Kind: agent.KindTool, Tool: b.Name, Arg: toolArg(b.Input), Input: toolInput(b.Input), Detail: toolDetail(b.Name, b.Input)})
		case "tool_result":
			kind := agent.KindResult
			if b.IsError {
				kind = agent.KindError
			}
			body := resultText(b.Content)
			out = append(out, agent.DisplayLine{Kind: kind, Text: agent.ResultSummary(body), Body: body})
		}
	}
	return out
}

// toolArg summarizes a tool's input: the first of the usual argument keys.
func toolArg(raw json.RawMessage) string {
	var in map[string]any
	if json.Unmarshal(raw, &in) != nil {
		return ""
	}
	for _, k := range []string{"file_path", "path", "command", "pattern", "url", "description"} {
		if s, ok := in[k].(string); ok && s != "" {
			return agent.Summary(s, agent.MaxArg)
		}
	}
	return ""
}

// resultText flattens a tool result's content: a string or a list of text blocks.
func resultText(raw json.RawMessage) string {
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s
	}
	var parts []struct {
		Text string `json:"text"`
	}
	if json.Unmarshal(raw, &parts) != nil {
		return ""
	}
	var b strings.Builder
	for _, p := range parts {
		b.WriteString(p.Text)
	}
	return b.String()
}

// toolInput is the full value of the first usual argument key.
func toolInput(raw json.RawMessage) string {
	var in map[string]any
	if json.Unmarshal(raw, &in) != nil {
		return ""
	}
	for _, k := range []string{"file_path", "path", "command", "pattern", "url", "description"} {
		if s, ok := in[k].(string); ok && s != "" {
			return s
		}
	}
	return ""
}

// toolDetail describes what an Edit or Write changed.
func toolDetail(name string, raw json.RawMessage) string {
	var in map[string]any
	if json.Unmarshal(raw, &in) != nil {
		return ""
	}
	str := func(k string) (string, bool) { s, ok := in[k].(string); return s, ok }
	count := func(s string) int {
		if s == "" {
			return 0
		}
		return strings.Count(strings.TrimRight(s, "\n"), "\n") + 1
	}
	switch name {
	case "Write":
		if c, ok := str("content"); ok {
			return fmt.Sprintf("Wrote %d lines", count(c))
		}
	case "Edit", "MultiEdit":
		o, ok1 := str("old_string")
		n, ok2 := str("new_string")
		if ok1 || ok2 {
			return fmt.Sprintf("+%d −%d", count(n), count(o))
		}
	}
	return ""
}

// doneText is the footer for a finished run.
func doneText(ms int64, turns int, cost float64) string {
	parts := []string{"Done"}
	if ms > 0 {
		parts[0] = "Done in " + (time.Duration(ms/1000) * time.Second).String()
		d := time.Duration(ms/1000) * time.Second
		if d >= time.Minute {
			parts[0] = fmt.Sprintf("Done in %dm %ds", int(d.Minutes()), int(d.Seconds())%60)
		}
	}
	if turns > 0 {
		parts = append(parts, fmt.Sprintf("%d turns", turns))
	}
	if cost > 0 {
		parts = append(parts, fmt.Sprintf("$%.2f", cost))
	}
	return strings.Join(parts, " · ")
}

package claude

import (
	"encoding/json"
	"strings"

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
	Message struct {
		Content json.RawMessage `json:"content"`
	} `json:"message"`
}

// Display implements agent.Displayer for Claude Code stream-json.
func (*Adapter) Display(line []byte) []agent.DisplayLine {
	if len(strings.TrimSpace(string(line))) == 0 {
		return nil
	}
	var ev displayEvent
	if err := json.Unmarshal(line, &ev); err != nil || ev.Type == "" {
		return []agent.DisplayLine{{Kind: agent.KindMeta, Text: "unparsed line"}}
	}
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
			return []agent.DisplayLine{{Kind: agent.KindError, Text: t}}
		}
		return nil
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
				out = append(out, agent.DisplayLine{Kind: agent.KindThinking, Text: b.Thinking})
			}
		case "text":
			if strings.TrimSpace(b.Text) != "" {
				out = append(out, agent.DisplayLine{Kind: agent.KindText, Text: b.Text})
			}
		case "tool_use":
			out = append(out, agent.DisplayLine{Kind: agent.KindTool, Tool: b.Name, Arg: toolArg(b.Input)})
		case "tool_result":
			kind := agent.KindResult
			if b.IsError {
				kind = agent.KindError
			}
			out = append(out, agent.DisplayLine{Kind: kind, Text: agent.ResultSummary(resultText(b.Content))})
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

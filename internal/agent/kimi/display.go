package kimi

import (
	"encoding/json"
	"strings"

	"github.com/albertcbrown/ard/internal/agent"
)

var _ agent.Displayer = (*Adapter)(nil)

// Display implements agent.Displayer for Kimi stream-json. Kimi events carry no
// time and Display is pure, so every line has a zero Time; the transcript
// renderer gives such a line the last known time.
func (*Adapter) Display(line []byte) []agent.DisplayLine {
	if len(strings.TrimSpace(string(line))) == 0 {
		return nil
	}
	var ev struct {
		Role      string          `json:"role"`
		Type      string          `json:"type"`
		Content   json.RawMessage `json:"content"`
		ErrorName string          `json:"error_name"`
		ErrorMsg  string          `json:"error_message"`
		ToolCalls []struct {
			Function struct {
				Name      string `json:"name"`
				Arguments string `json:"arguments"`
			} `json:"function"`
		} `json:"tool_calls"`
	}
	if err := json.Unmarshal(line, &ev); err != nil || ev.Role == "" {
		return agent.PlainOrMalformed(line)
	}
	switch ev.Role {
	case "assistant":
		var out []agent.DisplayLine
		if t := contentText(ev.Content); strings.TrimSpace(t) != "" {
			out = append(out, agent.DisplayLine{Kind: agent.KindText, Text: t})
		}
		for _, c := range ev.ToolCalls {
			out = append(out, agent.DisplayLine{Kind: agent.KindTool, Tool: c.Function.Name, Arg: toolArg(c.Function.Arguments), Input: toolInput(c.Function.Arguments)})
		}
		return out
	case "tool":
		return []agent.DisplayLine{{Kind: agent.KindResult, Text: agent.ResultSummary(contentText(ev.Content)), Body: contentText(ev.Content)}}
	case "meta":
		if strings.Contains(ev.Type, "retry") || strings.Contains(ev.Type, "error") {
			return []agent.DisplayLine{{Kind: agent.KindError, Text: strings.TrimSpace(ev.ErrorName + ": " + ev.ErrorMsg + " (" + ev.Type + ")")}}
		}
	}
	return nil
}

func contentText(raw json.RawMessage) string {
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

func toolArg(args string) string {
	var in map[string]any
	if json.Unmarshal([]byte(args), &in) != nil {
		return agent.Summary(args, agent.MaxArg)
	}
	for _, k := range []string{"path", "file_path", "command", "pattern", "url"} {
		if s, ok := in[k].(string); ok && s != "" {
			return agent.Summary(s, agent.MaxArg)
		}
	}
	return ""
}

func toolInput(args string) string {
	var in map[string]any
	if json.Unmarshal([]byte(args), &in) != nil {
		return strings.TrimSpace(args)
	}
	for _, k := range []string{"path", "file_path", "command", "pattern", "url"} {
		if s, ok := in[k].(string); ok && s != "" {
			return s
		}
	}
	return ""
}

package kimi

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"io"

	"github.com/albertcbrown/ard/internal/agent"
)

const (
	maxLine    = 4 << 20
	maxSummary = 2000
)

// line is one stream-json message: {"role":"assistant","content":...},
// {"role":"tool",...} or {"role":"meta","type":...}.
type line struct {
	Role    string          `json:"role"`
	Type    string          `json:"type"`
	Version string          `json:"version"`
	Session string          `json:"session_id"`
	Content json.RawMessage `json:"content"`
}

// Parse reads the stream-json output. The final result is the last assistant
// message that carries text. kimi reports no turns, cost or token usage, so
// those stay nil. LimitHit is never set: the stream has no CLI-synthesised
// limit signal, and agent text must not set one.
func (*Adapter) Parse(stdout io.Reader, exitCode int) (agent.Result, error) {
	res := agent.Result{ExitCode: exitCode}
	var final string
	var have bool
	br := bufio.NewReaderSize(stdout, 64<<10)
	for {
		raw, tooLong, err := readLine(br)
		if len(raw) > 0 || tooLong {
			var l line
			if raw = bytes.TrimSpace(raw); tooLong || len(raw) == 0 || json.Unmarshal(raw, &l) != nil {
				res.SkippedLines++
			} else {
				switch {
				case l.Role == "meta" && l.Type == "system.version" && l.Version != "":
					res.CLIVersion = l.Version
				case l.Role == "meta" && l.Type == "session.resume_hint" && l.Session != "":
					res.SessionID = l.Session
				case l.Role == "assistant":
					var text string
					if json.Unmarshal(l.Content, &text) == nil && text != "" {
						final, have = text, true
					}
				}
			}
		}
		if err != nil {
			break
		}
	}
	if !have {
		return res, agent.ErrNoResult
	}
	res.Summary = truncate(final, maxSummary)
	res.OK = exitCode == 0
	return res, nil
}

func truncate(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n])
	}
	return s
}

// readLine returns one line without its newline. A line over maxLine is
// discarded to its end and reported as tooLong.
func readLine(br *bufio.Reader) (b []byte, tooLong bool, err error) {
	for {
		chunk, e := br.ReadSlice('\n')
		if !tooLong {
			if len(b)+len(chunk) > maxLine {
				tooLong, b = true, nil
			} else {
				b = append(b, chunk...)
			}
		}
		if errors.Is(e, bufio.ErrBufferFull) {
			continue
		}
		return b, tooLong, e
	}
}

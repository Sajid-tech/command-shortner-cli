package shell

import "strings"

type chainOp string

const (
	opFirst chainOp = ""
	opAnd   chainOp = "&&"
	opOr    chainOp = "||"
	opThen  chainOp = ";"
)

type chainPart struct {
	Op   chainOp
	Text string
}

const exitWithStatus = "if (-not $?) { if ($LASTEXITCODE) { exit $LASTEXITCODE }; exit 1 }"

func PowerShellScript(command string, legacy bool) string {
	if legacy {
		if parts, chained := splitPowerShellChain(command); chained {
			return translateChain(parts)
		}
	}
	return command + "\n" + exitWithStatus
}

func translateChain(parts []chainPart) string {
	var b strings.Builder
	b.WriteString("$__boostOk = $true\n")
	for _, p := range parts {
		body := p.Text + "\n$__boostOk = $?\n"
		switch p.Op {
		case opAnd:
			b.WriteString("if ($__boostOk) {\n" + body + "}\n")
		case opOr:
			b.WriteString("if (-not $__boostOk) {\n" + body + "}\n")
		default:
			b.WriteString(body)
		}
	}
	b.WriteString("if (-not $__boostOk) { if ($LASTEXITCODE) { exit $LASTEXITCODE }; exit 1 }")
	return b.String()
}

func hasHereString(command string) bool {
	for _, open := range []string{"@\"\n", "@'\n", "@\"\r\n", "@'\r\n"} {
		if strings.Contains(command, open) {
			return true
		}
	}
	return false
}

type chainSplitter struct {
	parts   []chainPart
	cur     strings.Builder
	op      chainOp
	chained bool
	invalid bool
}

func (s *chainSplitter) flush(next chainOp, newline bool) {
	text := strings.TrimSpace(s.cur.String())
	conditional := s.op == opAnd || s.op == opOr
	if text == "" {
		switch {
		case conditional && newline:
			return
		case conditional, next == opAnd || next == opOr:
			s.invalid = true
		}
		return
	}
	if newline && strings.HasSuffix(text, "|") {
		s.cur.WriteByte('\n')
		return
	}
	s.parts = append(s.parts, chainPart{Op: s.op, Text: text})
	s.cur.Reset()
	s.op = next
}

func splitPowerShellChain(command string) ([]chainPart, bool) {
	if hasHereString(command) {
		return nil, false
	}
	s := &chainSplitter{}
	rs := []rune(command)
	depth := 0
	inSingle, inDouble := false, false
	atTokenStart := true
	for i := 0; i < len(rs) && !s.invalid; i++ {
		c := rs[i]
		next := rune(0)
		if i+1 < len(rs) {
			next = rs[i+1]
		}
		switch {
		case inSingle:
			s.cur.WriteRune(c)
			if c == '\'' {
				if next == '\'' {
					s.cur.WriteRune(next)
					i++
				} else {
					inSingle = false
				}
			}
		case inDouble:
			s.cur.WriteRune(c)
			if c == '`' && next != 0 {
				s.cur.WriteRune(next)
				i++
			} else if c == '"' {
				inDouble = false
			}
		case c == '`':
			s.cur.WriteRune(c)
			if next != 0 {
				s.cur.WriteRune(next)
				i++
			}
		case c == '\'':
			inSingle = true
			s.cur.WriteRune(c)
		case c == '"':
			inDouble = true
			s.cur.WriteRune(c)
		case c == '#' && atTokenStart:
			for i < len(rs) && rs[i] != '\n' && rs[i] != '\r' {
				s.cur.WriteRune(rs[i])
				i++
			}
			i--
		case c == '(' || c == '{' || c == '[':
			depth++
			s.cur.WriteRune(c)
		case c == ')' || c == '}' || c == ']':
			depth--
			if depth < 0 {
				return nil, false
			}
			s.cur.WriteRune(c)
		case depth > 0:
			s.cur.WriteRune(c)
		case c == '&' && next == '&':
			s.chained = true
			s.flush(opAnd, false)
			i++
		case c == '|' && next == '|':
			s.chained = true
			s.flush(opOr, false)
			i++
		case c == ';':
			s.flush(opThen, false)
		case c == '\n' || c == '\r':
			s.flush(opThen, true)
		default:
			s.cur.WriteRune(c)
		}
		atTokenStart = c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == ';' || c == '{' || c == '(' || (c == '&' && next != '&') || c == '|'
	}
	if s.invalid || inSingle || inDouble || depth != 0 {
		return nil, false
	}
	s.flush(opThen, false)
	if s.invalid || !s.chained {
		return nil, false
	}
	return s.parts, true
}

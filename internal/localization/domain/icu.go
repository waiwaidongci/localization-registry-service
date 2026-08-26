package domain

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

type Segment struct {
	Literal string
	Name    string
	Kind    string
	Options map[string]string
}
type Message struct{ Segments []Segment }

func ParseMessage(input string) (Message, error) {
	var msg Message
	for i := 0; i < len(input); {
		open := strings.IndexByte(input[i:], '{')
		if open < 0 {
			msg.Segments = append(msg.Segments, Segment{Literal: input[i:]})
			break
		}
		open += i
		if open > i {
			msg.Segments = append(msg.Segments, Segment{Literal: input[i:open]})
		}
		close := findClose(input, open)
		if close < 0 {
			return Message{}, fmt.Errorf("unclosed placeholder at %d", open)
		}
		body := strings.TrimSpace(input[open+1 : close])
		seg, err := parseSegment(body)
		if err != nil {
			return Message{}, err
		}
		msg.Segments = append(msg.Segments, seg)
		i = close + 1
	}
	return msg, nil
}

func findClose(s string, start int) int {
	depth := 0
	for i := start; i < len(s); i++ {
		if s[i] == '{' {
			depth++
		}
		if s[i] == '}' {
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}
func parseSegment(body string) (Segment, error) {
	parts := strings.SplitN(body, ",", 3)
	name := strings.TrimSpace(parts[0])
	if name == "" {
		return Segment{}, fmt.Errorf("empty placeholder")
	}
	seg := Segment{Name: name, Kind: "argument", Options: map[string]string{}}
	if len(parts) == 1 {
		return seg, nil
	}
	seg.Kind = strings.TrimSpace(parts[1])
	if seg.Kind != "plural" && seg.Kind != "select" && seg.Kind != "selectordinal" {
		return Segment{}, fmt.Errorf("unsupported ICU kind %q", seg.Kind)
	}
	if len(parts) == 3 {
		seg.Options = parseOptions(parts[2])
	}
	if len(seg.Options) == 0 {
		return Segment{}, fmt.Errorf("%s has no options", seg.Kind)
	}
	return seg, nil
}
func parseOptions(s string) map[string]string {
	out := make(map[string]string)
	re := regexp.MustCompile(`([=A-Za-z0-9_-]+)\s*\{([^{}]*)\}`)
	for _, m := range re.FindAllStringSubmatch(s, -1) {
		out[m[1]] = m[2]
	}
	return out
}
func (m Message) Names() []string {
	set := map[string]bool{}
	for _, s := range m.Segments {
		if s.Name != "" {
			set[s.Name] = true
		}
	}
	out := make([]string, 0, len(set))
	for n := range set {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}
func (m Message) Render(vars map[string]any) string {
	var b strings.Builder
	for _, s := range m.Segments {
		if s.Literal != "" {
			b.WriteString(s.Literal)
			continue
		}
		v, ok := vars[s.Name]
		if !ok {
			b.WriteString("{")
			b.WriteString(s.Name)
			b.WriteString("}")
			continue
		}
		if s.Kind == "argument" {
			b.WriteString(fmt.Sprint(v))
			continue
		}
		b.WriteString(renderChoice(s, v))
	}
	return b.String()
}
func renderChoice(s Segment, v any) string {
	if s.Kind == "select" {
		if x, ok := s.Options[fmt.Sprint(v)]; ok {
			return x
		}
		return s.Options["other"]
	}
	n := toNumber(v)
	key := "other"
	if exact, ok := s.Options["="+strconv.Itoa(int(n))]; ok {
		return exact
	}
	if n == 1 {
		key = "one"
	}
	if n == 0 {
		if _, ok := s.Options["zero"]; ok {
			key = "zero"
		}
	}
	if x, ok := s.Options[key]; ok {
		return strings.ReplaceAll(x, "#", strconv.FormatFloat(n, 'f', -1, 64))
	}
	return s.Options["other"]
}
func toNumber(v any) float64 {
	switch n := v.(type) {
	case int:
		return float64(n)
	case int64:
		return float64(n)
	case float64:
		return n
	case string:
		f, _ := strconv.ParseFloat(n, 64)
		return f
	}
	return 0
}
func ValidateTranslation(source, target string) []Issue {
	a, e1 := ParseMessage(source)
	b, e2 := ParseMessage(target)
	var issues []Issue
	if e1 != nil {
		issues = append(issues, Issue{Code: "source_parse", Detail: e1.Error(), Severity: "error"})
	}
	if e2 != nil {
		issues = append(issues, Issue{Code: "target_parse", Detail: e2.Error(), Severity: "error"})
	}
	if e1 == nil && e2 == nil && !SameSet(a.Names(), b.Names()) {
		issues = append(issues, Issue{Code: "placeholder_mismatch", Detail: "source and target placeholders differ", Severity: "error"})
	}
	return issues
}

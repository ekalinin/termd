package diagram

import (
	"fmt"
	"regexp"
	"strings"
)

// Only handle standalone node declarations and single links. A quoted
// caption ends at its own closing quote, even in a chain of boxed nodes.
const (
	flowNode    = `[\p{L}\p{N}_.-]+(?:\[(?:"(?:[^"\\]|\\.)*"|[^\]"]*)\]|\([^)]*\)|\{[^}]*\})?(?::::[\w-]+)?`
	flowTargets = flowNode + `(?:\s+&\s+` + flowNode + `)*`
	flowArrow   = `(?:-->|-\.->|==>)`
)

var (
	flowNodeRE  = regexp.MustCompile(flowNode)
	flowArrowRE = regexp.MustCompile(flowArrow)
	flowLineRE  = regexp.MustCompile(`^(` + flowNode +
		`)(?:\s*(` + flowArrow + `)\s*(?:\|(.+?)\|)?\s*(` + flowTargets + `))?\s*;?\s*(?:%%.*)?$`)
)

type flowEdge struct{ from, to string }

func (e flowEdge) reverse() flowEdge { return flowEdge{e.to, e.from} }

type flowLabel struct {
	edge        flowEdge
	line        int
	text, blank string
}

// Keep a separate source line for each labelled edge, including each
// target of a group. This lets us hide one label without affecting its
// siblings. The first drawing still uses the original source.
type flowchart struct {
	lines    []string
	names    map[string]string
	labels   []flowLabel
	incoming map[string]map[string]bool
}

func newFlowchart() *flowchart {
	return &flowchart{names: map[string]string{}, incoming: map[string]map[string]bool{}}
}

func (c *flowchart) link(from, to, left, arrow, label, right string) {
	if from != to {
		if c.incoming[to] == nil {
			c.incoming[to] = map[string]bool{}
		}
		c.incoming[to][from] = true
	}
	if label == "" {
		return
	}
	// mermaid-ascii reserves space using the byte length of the label.
	prefix, suffix := left+" "+arrow+"|", "| "+right
	c.labels = append(c.labels, flowLabel{
		edge: flowEdge{from, to}, line: len(c.lines), text: label,
		blank: prefix + strings.Repeat(" ", len(label)) + suffix,
	})
	c.lines = append(c.lines, prefix+label+suffix)
}

func renderFlowchart(src string, width int, g *glyphs) (string, error) {
	out, err := fitFlowchart(src, width, g)
	if err != nil || !strings.Contains(src, "|") {
		return out, err
	}
	c := newFlowchart()
	nodeID := func(node string) string {
		id, _, _ := strings.Cut(node, ":::")
		if i := strings.IndexAny(node, "[({"); i >= 0 {
			id = node[:i]
			name := strings.TrimSpace(node[i+1 : strings.LastIndexAny(node, "])}")])
			c.names[id] = strings.Trim(name, `"`)
		} else if _, ok := c.names[id]; !ok {
			c.names[id] = id
		}
		return id
	}
	lines := strings.Split(src, "\n")
	header := headerLine(lines)
	c.lines = lines[: header+1 : header+1]
	for _, line := range lines[header+1:] {
		s := strings.TrimSpace(line)
		m := flowLineRE.FindStringSubmatch(s)
		// Leave subgraph boundaries and chains such as
		// A -->|x| B -->|y| C entirely to the renderer.
		if m == nil || m[1] == "end" && m[2] == "" || flowArrowRE.MatchString(m[3]) {
			c.lines = append(c.lines, line)
			continue
		}
		from := nodeID(m[1])
		for _, target := range flowNodeRE.FindAllString(m[4], -1) {
			c.link(from, nodeID(target), m[1], m[2], m[3], target)
		}
		if m[3] == "" {
			c.lines = append(c.lines, line)
		}
	}
	return c.restoreLabels(out, width, g), nil
}

// visible checks a specific edge. When the same text occurs elsewhere
// (including a node or a subgraph title), hide just this copy and see
// whether that removes an occurrence from the drawing.
func (c *flowchart) visible(l flowLabel, src, out string, width int, g *glyphs) bool {
	count := func(drawing string) int {
		n := strings.Count(drawing, l.text)
		if inline := strings.ReplaceAll(l.text, " ", g.horizontal); inline != l.text {
			n += strings.Count(drawing, inline)
		}
		return n
	}
	n := count(out)
	if n == 0 {
		return false
	}
	if strings.Count(src, l.text) == 1 {
		return true
	}
	line := c.lines[l.line]
	c.lines[l.line] = l.blank
	without, err := fitFlowchart(strings.Join(c.lines, "\n"), width, g)
	c.lines[l.line] = line
	return err != nil || count(without) < n
}

func (c *flowchart) restoreLabels(out string, width int, g *glyphs) string {
	move := map[flowEdge]bool{}
	src := strings.Join(c.lines, "\n")
	for _, l := range c.labels {
		e := l.edge
		if move[e] || !c.incoming[e.from][e.to] || len(c.incoming[e.from]) < 2 || len(c.incoming[e.to]) < 2 {
			continue
		}
		if !c.visible(l, src, out, width, g) {
			move[e], move[e.reverse()] = true, true
		}
	}
	if len(move) == 0 {
		return out
	}

	// A longer box can force other labels onto the same cells. Retry
	// with natural spacing and the ID on its own line before moving any
	// more labels. Each subsequent pass removes at least one more label.
	lineCount := len(c.lines)
	layoutWidth := width
	for {
		c.lines = c.lines[:lineCount]
		notes := c.moveLabels(move, width, layoutWidth == 0)
		src = strings.Join(c.lines, "\n")
		next, err := fitFlowchart(src, layoutWidth, g)
		if err != nil {
			// Keep the last working drawing if the library cannot reflow it.
			return out + "\n\n" + strings.Join(notes, "\n")
		}
		out = next
		retry := false
		for _, l := range c.labels {
			if move[l.edge] || c.visible(l, src, out, layoutWidth, g) {
				continue
			}
			retry = true
			if layoutWidth > 0 {
				layoutWidth = 0
				break
			}
			move[l.edge], move[l.edge.reverse()] = true, true
		}
		if !retry {
			return out + "\n\n" + strings.Join(notes, "\n")
		}
	}
}

func (c *flowchart) moveLabels(move map[flowEdge]bool, width int, splitID bool) []string {
	uses := map[string]int{}
	for _, name := range c.names {
		uses[name]++
	}
	sep := " "
	if splitID {
		sep = "<br>"
	}
	names := map[string]string{}
	name := func(id string) string {
		if n, ok := names[id]; ok {
			return n
		}
		n := c.names[id]
		if uses[n] > 1 {
			n += sep + "(" + id + ")"
			c.lines = append(c.lines, fmt.Sprintf(`%s["%s"]`, id, n))
		}
		names[id] = brRE.ReplaceAllString(n, " ")
		return names[id]
	}
	var notes []string
	for _, l := range c.labels {
		if move[l.edge] {
			c.lines[l.line] = l.blank
			note := name(l.edge.from) + " --> " + name(l.edge.to) + ": " + l.text
			notes = append(notes, wrapHanging(note, width)...)
		}
	}
	return notes
}

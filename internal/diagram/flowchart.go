package diagram

import (
	"fmt"
	"regexp"
	"strings"
)

// Limit each declaration to a single node. In particular a quoted
// caption must not consume the arrow and the next node in a chain.
const (
	flowID    = `[\p{L}\p{N}_.-]+`
	flowShape = `(?:\[(?:"(?:[^"\\]|\\.)*"|[^\]]*)\]|\([^)]*\)|\{\{[^}]*\}\}|\{[^}]*\})`
	// The > of an asymmetric box cannot be the tip of an arrow in A-->B[Text].
	flowAsym        = `[\p{L}\p{N}_.-]*[\p{L}\p{N}_.]>[^\]]*\]`
	flowNodePattern = `(?:` + flowAsym + `|` + flowID + flowShape + `?)(?::::[\w-]+)?`
	flowTargets     = flowNodePattern + `(?:\s+&\s+` + flowNodePattern + `)*`
	flowArrow       = `(?:-->|-\.->|==>)`
)

var (
	flowNodeRE  = regexp.MustCompile(flowNodePattern)
	flowArrowRE = regexp.MustCompile(flowArrow)
	flowLineRE  = regexp.MustCompile(`^(` + flowNodePattern +
		`)(?:\s*(` + flowArrow + `)\s*(?:\|(.+?)\|)?\s*(` + flowTargets + `))?\s*;?\s*(?:%%.*)?$`)
)

// id is the user's identifier, even when a state uses a generated
// flowchart key. Keep line breaks in the caption until writing a note.
type flowNode struct{ id, caption string }

func (n flowNode) text() string {
	return strings.Join(strings.Fields(brRE.ReplaceAllString(strings.ReplaceAll(n.caption, `\n`, " "), " ")), " ")
}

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
	nodes    map[string]flowNode
	aliases  map[string]string
	labels   []flowLabel
	incoming map[string]map[string]bool
}

func newFlowchart() *flowchart {
	return &flowchart{
		nodes:    map[string]flowNode{},
		aliases:  map[string]string{},
		incoming: map[string]map[string]bool{},
	}
}

func (c *flowchart) link(edge flowEdge, left, arrow, label, right string) {
	from, to := edge.from, edge.to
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
		edge: edge, line: len(c.lines), text: label,
		blank: prefix + strings.Repeat(" ", len(label)) + suffix,
	})
	c.lines = append(c.lines, prefix+label+suffix)
}

// nodeID records explicit captions as the renderer does. The two
// double delimiters it recognises are [(...)] and {{...}}.
func (c *flowchart) nodeID(token string) string {
	i := strings.IndexAny(token, "[({>")
	if i < 0 {
		id, _, _ := strings.Cut(token, ":::")
		if _, ok := c.nodes[id]; !ok {
			c.nodes[id] = flowNode{id, id}
		}
		return id
	}
	id := token[:i]
	shape := token[i : strings.LastIndexAny(token, "])}")+1]
	n := 1
	if strings.HasPrefix(shape, "{{") && strings.HasSuffix(shape, "}}") || strings.HasPrefix(shape, "[(") && strings.HasSuffix(shape, ")]") {
		n = 2
	}
	caption := strings.TrimSpace(shape[n : len(shape)-n])
	if len(caption) >= 2 && caption[0] == '"' && caption[len(caption)-1] == '"' {
		caption = caption[1 : len(caption)-1]
	}
	c.nodes[id] = flowNode{id, caption}
	return id
}

func renderFlowchart(src string, width int, g *glyphs) (string, error) {
	out, err := fitFlowchart(src, width, g)
	if err != nil || !strings.Contains(src, "|") {
		return out, err
	}
	c := newFlowchart()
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
		from := c.nodeID(m[1])
		for _, target := range flowNodeRE.FindAllString(m[4], -1) {
			c.link(flowEdge{from, c.nodeID(target)}, m[1], m[2], m[3], target)
		}
		if m[3] == "" {
			c.lines = append(c.lines, line)
		}
	}
	return c.restoreLabels(out, width, g), nil
}

// A space in a label leaves the stroke underneath visible. Each space
// can fall on a different cell, including vertical and styled strokes.
func countLabel(drawing, label string, ascii bool) int {
	if strings.Contains(label, " ") {
		cell := "[ │─┆┄┃━]"
		if ascii {
			cell = "[ |:I=-]"
		}
		pattern := strings.ReplaceAll(regexp.QuoteMeta(label), " ", cell)
		if re, err := regexp.Compile(pattern); err == nil {
			return len(re.FindAllStringIndex(drawing, -1))
		}
	}
	return strings.Count(drawing, label)
}

// Check repeated labels as a group. Only when some copies are missing
// do we need to hide a specific edge to tell which copy survived. The
// source count includes possible matches in captions and subgraph titles.
func (c *flowchart) visibility(src, out string, width int, g *glyphs) func(flowLabel) bool {
	group := map[string]bool{}
	return func(l flowLabel) bool {
		if visible, ok := group[l.text]; ok {
			return visible
		}
		n := countLabel(out, l.text, g.ascii)
		if n == 0 || n >= strings.Count(src, l.text) {
			group[l.text] = n > 0
			return n > 0
		}
		line := c.lines[l.line]
		c.lines[l.line] = l.blank
		without, err := fitFlowchart(strings.Join(c.lines, "\n"), width, g)
		c.lines[l.line] = line
		return err != nil || countLabel(without, l.text, g.ascii) < n
	}
}

// restoreLabels only considers opposite transitions between branches
// on the first drawing. A redraw must keep all other edges readable.
func (c *flowchart) restoreLabels(out string, width int, g *glyphs) string {
	if len(c.labels) == 0 {
		return out
	}
	move := map[flowEdge]bool{}
	src := strings.Join(c.lines, "\n")
	visible := c.visibility(src, out, width, g)
	for _, l := range c.labels {
		e := l.edge
		if move[e] || !c.incoming[e.from][e.to] || len(c.incoming[e.from]) < 2 || len(c.incoming[e.to]) < 2 {
			continue
		}
		if !visible(l) {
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
			if layoutWidth > 0 {
				layoutWidth = 0
				continue
			}
			// A failed redraw must not replace the original with source
			// or attach notes that refer to IDs absent from the boxes.
			clear(c.aliases)
			return out
		}
		visible = c.visibility(src, next, layoutWidth, g)
		retry := false
		for _, l := range c.labels {
			if move[l.edge] || visible(l) {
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
			return next + "\n\n" + strings.Join(notes, "\n")
		}
	}
}

func (c *flowchart) moveLabels(move map[flowEdge]bool, width int, splitID bool) []string {
	uses := map[string]int{}
	for _, node := range c.nodes {
		uses[node.text()]++
	}
	sep := " "
	if splitID {
		sep = "<br>"
	}
	clear(c.aliases)
	name := func(key string) string {
		node := c.nodes[key]
		if name, ok := c.aliases[node.id]; ok {
			return name
		}
		if uses[node.text()] > 1 && node.id != "" {
			node.caption += sep + "(" + node.id + ")"
			c.lines = append(c.lines, fmt.Sprintf(`%s["%s"]`, key, node.caption))
			c.aliases[node.id] = node.text()
		}
		return node.text()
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

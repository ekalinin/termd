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
	flowNodePattern = `(?:` + flowAsym + `|` + flowID + flowShape + `?)(?::::[\w-]+)?;?`
	flowTargets     = flowNodePattern + `(?:\s+&\s+` + flowNodePattern + `)*`
	flowArrow       = `(?:-->|-\.->|==>)`
)

var (
	flowNodeRE  = regexp.MustCompile(flowNodePattern)
	flowArrowRE = regexp.MustCompile(flowArrow)
	flowPartRE  = regexp.MustCompile(`^\s*(?:\|(.+?)\|\s*)?(` + flowTargets + `)\s*(?:%%.*)?$`)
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
	line, start int
	text        string
}

// Replace only the bytes inside the pipes. mermaid-ascii reserves
// space by byte length, so offsets of other labels in a chain stay valid.
func (l flowLabel) hide(line string) string {
	return line[:l.start] + strings.Repeat(" ", len(l.text)) + line[l.start+len(l.text):]
}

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

func (c *flowchart) link(edge flowEdge, label string, start int) {
	if edge.from != edge.to {
		if c.incoming[edge.to] == nil {
			c.incoming[edge.to] = map[string]bool{}
		}
		c.incoming[edge.to][edge.from] = true
	}
	if label != "" {
		c.labels = append(c.labels, flowLabel{edge, len(c.lines) - 1, start, label})
	}
}

// nodeID records explicit captions as the renderer does. The two
// double delimiters it recognises are [(...)] and {{...}}.
func (c *flowchart) nodeID(token string) string {
	i := strings.IndexAny(token, "[({>")
	if i < 0 || strings.HasSuffix(token, ";") {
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
		c.addLine(line)
	}
	return c.restoreLabels(out, width, g), nil
}

// A chain consists of node groups separated by arrows. Each group can
// have a label on its incoming arrow, including a guard containing ||.
type flowPart struct {
	nodes []string
	label string
	start int
}

func flowParts(line string) []flowPart {
	arrows := flowArrowRE.FindAllStringIndex(line, -1)
	var parts []flowPart
	start := 0
	for i := 0; i <= len(arrows); i++ {
		end := len(line)
		if i < len(arrows) {
			end = arrows[i][0]
		}
		m := flowPartRE.FindStringSubmatchIndex(line[start:end])
		if m == nil || i == 0 && m[2] >= 0 {
			return nil
		}
		part := flowPart{nodes: flowNodeRE.FindAllString(line[start+m[4]:start+m[5]], -1)}
		if m[2] >= 0 {
			part.start = start + m[2]
			part.label = line[part.start : start+m[3]]
		}
		parts = append(parts, part)
		if strings.Contains(line[start+m[5]:end], "%%") {
			break
		}
		if i < len(arrows) {
			start = arrows[i][1]
		}
	}
	return parts
}

func (c *flowchart) addLine(line string) {
	parts := flowParts(line)
	// Split a labelled fan-out so that moving one label keeps the other
	// targets labelled. Preserve the original spelling of every node,
	// including a trailing semicolon, which is part of the renderer's ID.
	if len(parts) == 2 && len(parts[0].nodes) == 1 && len(parts[1].nodes) > 1 && parts[1].label != "" {
		p := parts[1]
		prefix := line[:p.start+len(p.label)+1] + " "
		from := c.nodeID(parts[0].nodes[0])
		for _, target := range p.nodes {
			c.lines = append(c.lines, prefix+target)
			c.link(flowEdge{from, c.nodeID(target)}, p.label, p.start)
		}
		return
	}
	c.lines = append(c.lines, line)
	if len(parts) == 1 && parts[0].nodes[0] == "end" {
		return
	}
	var from string
	for _, p := range parts {
		var to string
		for _, token := range p.nodes {
			to = c.nodeID(token)
			if from != "" && (len(p.nodes) == 1 || p.label == "") {
				c.link(flowEdge{from, to}, p.label, p.start)
			}
		}
		from = ""
		if len(p.nodes) == 1 {
			from = to
		}
	}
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
		c.lines[l.line] = l.hide(c.lines[l.line])
		without, err := fitFlowchart(strings.Join(c.lines, "\n"), width, g)
		c.lines[l.line] = line
		return err != nil || countLabel(without, l.text, g.ascii) < n
	}
}

// In ASCII the same characters also appear in ordinary words or
// labels. Count heads pointing at the adjacent box border.
func asciiVerticalHeads(out string) (up, down int) {
	lines := strings.Split(out, "\n")
	border := func(y, x int) bool {
		return y >= 0 && y < len(lines) && x < len(lines[y]) && (lines[y][x] == '-' || lines[y][x] == '+')
	}
	for y, line := range lines {
		for x, r := range line {
			if r == '^' && border(y-1, x) {
				up++
			}
			if r == 'v' && border(y+1, x) {
				down++
			}
		}
	}
	return up, down
}

// Compare the visible heads in each direction, including unlabelled edges.
func (c *flowchart) keepsArrowheads(before, after string, width int, g *glyphs) bool {
	total := 0
	heads := []string{"◄", "►", "▲", "▼", "◤", "◥", "◢", "◣"}
	if g.ascii {
		heads = []string{"|<", ">|"}
		up, down := asciiVerticalHeads(before)
		newUp, newDown := asciiVerticalHeads(after)
		if newUp < up || newDown < down {
			return false
		}
		total = newUp + newDown
	}
	for _, head := range heads {
		n := strings.Count(after, head)
		if n < strings.Count(before, head) {
			return false
		}
		total += n
	}
	// Both drawings may already be compact. If a head is missing
	// even in the original, try normal spacing once before accepting it.
	expected := 0
	if width > 0 {
		for _, sources := range c.incoming {
			expected += len(sources)
		}
	}
	return total >= expected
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
		notes := c.moveLabels(move, width, layoutWidth == 0, g)
		src = strings.Join(c.lines, "\n")
		next, err := fitFlowchart(src, layoutWidth, g)
		if err != nil || !c.keepsArrowheads(out, next, layoutWidth, g) {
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

func (c *flowchart) moveLabels(move map[flowEdge]bool, width int, splitID bool, g *glyphs) []string {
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
			// The ID is caption text too. It may contain arrow syntax,
			// or the new name may already belong to another node.
			base := node.caption + sep + "(" + breakLinks(node.id, g.ascii) + ")"
			node.caption = base
			for i := 2; uses[node.text()] > 0; i++ {
				node.caption = fmt.Sprintf("%s #%d", base, i)
			}
			uses[node.text()]++
			c.lines = append(c.lines, fmt.Sprintf(`%s["%s"]`, key, node.caption))
			c.aliases[node.id] = node.text()
		}
		return node.text()
	}
	var notes []string
	for _, l := range c.labels {
		if move[l.edge] {
			c.lines[l.line] = l.hide(c.lines[l.line])
			note := name(l.edge.from) + " --> " + name(l.edge.to) + ": " + l.text
			notes = append(notes, wrapHanging(note, width)...)
		}
	}
	return notes
}

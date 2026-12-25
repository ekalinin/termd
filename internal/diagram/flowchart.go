package diagram

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	mdiagram "github.com/AlexanderGrooff/mermaid-ascii/pkg/diagram"
)

// Stop at the first complete link operator, even without surrounding
// spaces (A--xB). Only unquoted delimiters can close a shape.
const (
	flowID     = `[\p{L}\p{N}_.-]+?`
	flowQuoted = `"(?:[^"\\]|\\.)*"`
	flowShape  = `(?:(?:\[|>)(?:` + flowQuoted + `|[^\]])*\]` +
		`|\((?:` + flowQuoted + `|[^)])*\)` +
		`|\{\{(?:` + flowQuoted + `|[^}])*\}\}` +
		`|\{(?:` + flowQuoted + `|[^}])*\})`
	flowClass       = `\s*:::\s*[\w.-]+?`
	flowNodePattern = flowID + `(?:\s*` + flowShape + `)?(?:` + flowClass + `)?;?`
	flowArrow       = `<-->|-->|-\.->|==>|---|--o|--x`
)

var (
	flowClassRE = regexp.MustCompile(flowClass + `;?$`)
	// Match a label and one node, then either extend the group or begin
	// the next link. Arrow text in a pipe-delimited label stays intact.
	flowPartRE = regexp.MustCompile(`(?s)^\s*(?:\|(.+?)\|\s*)?(` + flowNodePattern +
		`)(?:\s+(&)\s+|\s*(?:(` + flowArrow + `)|%%.*$|$))`)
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
func (l flowLabel) replace(line, replacement string) string {
	return line[:l.start] + replacement + line[l.start+len(l.text):]
}

type flowchart struct {
	lines     []string
	titles    []string
	nodes     map[string]flowNode
	suffixes  map[string]string
	noteNodes []string
	aliases   map[string]string
	labels    []flowLabel
	arrows    map[flowEdge]bool
}

func newFlowchart() *flowchart {
	return &flowchart{
		nodes:   map[string]flowNode{},
		aliases: map[string]string{},
		arrows:  map[flowEdge]bool{},
	}
}

func (c *flowchart) link(edge flowEdge, label string, start int) {
	if edge.from != edge.to {
		c.arrows[edge] = true
	}
	// Keep the padding in the source for layout. Only the text inside
	// it must survive trimming at the right margin of the drawing.
	if text := strings.TrimSpace(label); text != "" {
		start += strings.Index(label, text)
		c.labels = append(c.labels, flowLabel{edge, len(c.lines) - 1, start, text})
	}
}

// nodeID records explicit captions as the renderer does. The two
// double delimiters it recognises are [(...)] and {{...}}.
func (c *flowchart) nodeID(token string) string {
	token = flowClassRE.ReplaceAllString(token, "")
	i := strings.IndexAny(token, "[({>")
	if i < 0 || strings.HasSuffix(token, ";") {
		if _, ok := c.nodes[token]; !ok {
			c.nodes[token] = flowNode{token, token}
		}
		return token
	}
	id := strings.TrimSpace(token[:i])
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
	out, src, err := fitFlowchart(src, width, g)
	if err != nil || !strings.Contains(src, "|") {
		return out, err
	}
	c := newFlowchart()
	lines := strings.Split(src, "\n")
	header := headerLine(lines)
	_, title := mdiagram.StripFrontmatter(src)
	c.titles = append(c.titles, title)
	c.lines = lines[: header+1 : header+1]
	for _, line := range flowLines(strings.Join(lines[header+1:], "\n")) {
		if !c.addLine(line) {
			// An unrecognised declaration can override an earlier
			// caption. Never redeclare nodes from an incomplete model.
			return out, nil
		}
	}
	return c.restoreLabels(out, width, g), nil
}

// Like mermaid-ascii, keep physical newlines inside square brackets.
// Brackets inside a quoted caption do not close the declaration.
func flowLines(src string) []string {
	var lines []string
	start, depth := 0, 0
	quoted := false
	for i := 0; i < len(src); i++ {
		switch src[i] {
		case '\\':
			if i+1 < len(src) {
				i++
				if src[i] == 'n' && depth == 0 {
					lines = append(lines, src[start:i-1])
					start = i + 1
				}
			}
		case '"':
			quoted = !quoted
		case '[':
			if !quoted {
				depth++
			}
		case ']':
			if !quoted && depth > 0 {
				depth--
			}
		case '\n':
			if depth == 0 {
				lines = append(lines, src[start:i])
				start = i + 1
			}
		}
	}
	return append(lines, src[start:])
}

// Each part carries its incoming label and outgoing arrow.
type flowPart struct {
	nodes        []string
	label, arrow string
	start        int
}

func flowParts(line string) []flowPart {
	var parts []flowPart
	var part flowPart
	for start := 0; ; {
		m := flowPartRE.FindStringSubmatchIndex(line[start:])
		if m == nil {
			return nil
		}
		if m[2] >= 0 {
			if start == 0 || len(part.nodes) != 0 {
				return nil
			}
			part.start = start + m[2]
			part.label = line[part.start : start+m[3]]
		}
		part.nodes = append(part.nodes, line[start+m[4]:start+m[5]])
		if m[6] < 0 {
			if m[8] < 0 {
				return append(parts, part)
			}
			part.arrow = line[start+m[8] : start+m[9]]
			parts = append(parts, part)
			part = flowPart{}
		}
		start += m[1]
	}
}

func (c *flowchart) addLine(line string) bool {
	trimmed := strings.TrimSpace(line)
	if title, ok := strings.CutPrefix(trimmed, "subgraph "); ok {
		title, _, _ = strings.Cut(title, "%%")
		title = strings.TrimSpace(title)
		if _, caption, ok := strings.Cut(title, "["); ok && strings.HasSuffix(caption, "]") {
			title = strings.Trim(strings.TrimSpace(strings.TrimSuffix(caption, "]")), "\"")
		}
		c.titles = append(c.titles, title)
		c.lines = append(c.lines, line)
		return true
	}
	parts := flowParts(line)
	if len(parts) < 2 {
		c.lines = append(c.lines, line)
		if len(parts) == 0 {
			return strings.HasPrefix(trimmed, "%%") || hasKeyword(trimmed, "classDef") || !strings.ContainsAny(line, "[]({")
		}
		if parts[0].nodes[0] != "end" {
			for _, node := range parts[0].nodes {
				c.nodeID(node)
			}
		}
		return true
	}
	// A shared label may need to move on just one branch. Give each
	// such edge its own slot in the redraw, retaining the spelling of
	// the nodes (including a terminal semicolon) and the arrow style.
	split := false
	for i := 1; i < len(parts); i++ {
		if parts[i].label != "" && (len(parts[i-1].nodes) > 1 || len(parts[i].nodes) > 1) {
			split = true
		}
	}
	if !split {
		c.lines = append(c.lines, line)
	}
	for i := 1; i < len(parts); i++ {
		left, right := parts[i-1], parts[i]
		for _, a := range left.nodes {
			from := c.nodeID(a)
			for _, b := range right.nodes {
				start := right.start
				if split {
					prefix := a + " " + left.arrow
					if right.label != "" {
						start = len(prefix) + 1
						prefix += "|" + right.label + "|"
					}
					c.lines = append(c.lines, prefix+" "+b)
				}
				edge := flowEdge{from, c.nodeID(b)}
				// Open links, circles and crosses declare nodes but have
				// no directional arrowhead. A bidirectional link has two.
				switch left.arrow {
				case "-->", "-.->", "==>":
					c.link(edge, right.label, start)
				case "<-->":
					c.link(edge, "", 0)
					c.link(edge.reverse(), "", 0)
				}
			}
		}
	}
	return true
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

// Count only text that can appear in the drawing. Comments, internal
// IDs and class names must never trigger another layout. For the first
// drawing we only need to inspect edges with a reverse arrow.
func (c *flowchart) missingLabels(out string, width int, g *glyphs, moved map[flowEdge]bool) map[flowEdge]bool {
	captions := slices.Clone(c.titles)
	for _, node := range c.nodes {
		name := node.text()
		if alias, ok := c.aliases[node.id]; ok {
			name = alias
		}
		captions = append(captions, name)
	}
	groups := map[string][]flowLabel{}
	for _, l := range c.labels {
		e := l.edge
		if moved[e] {
			continue
		}
		captions = append(captions, l.text)
		if moved == nil && !c.arrows[e.reverse()] {
			continue
		}
		groups[l.text] = append(groups[l.text], l)
	}
	expected := strings.Join(captions, "\n")
	missing := map[flowEdge]bool{}
	// A label made entirely of drawing characters can match a box
	// or line even when the renderer overwrote the whole label.
	glyphs := " ┌┐└┘│─┤├┬┴┼┆┄┃━◄►▲▼✕●"
	if g.ascii {
		glyphs = " +-=:I|<>^vxo"
	}
	probe := map[flowEdge]bool{}
	for label, group := range groups {
		got := countLabel(out, label, g.ascii)
		switch {
		case got == 0:
			for _, l := range group {
				missing[l.edge] = true
			}
		case strings.Trim(label, glyphs) == "" || got < countLabel(expected, label, g.ascii):
			// A short label can overwrite the exact same letters of
			// its reverse (lock inside unlocked). Probe both together.
			for _, l := range group {
				probe[l.edge], probe[l.edge.reverse()] = true, true
			}
		}
	}
	var ambiguous []flowLabel
	for _, l := range c.labels {
		if probe[l.edge] && !missing[l.edge] && !missing[l.edge.reverse()] {
			ambiguous = append(ambiguous, l)
		}
	}
	c.checkAmbiguous(ambiguous, out, width, g, missing)
	return missing
}

// The library exposes no edge coordinates. Give ambiguous edges
// distinct, same-length labels in a temporary drawing so an entire
// batch can be checked together. Never emit the temporary drawing.
func (c *flowchart) checkAmbiguous(labels []flowLabel, out string, width int, g *glyphs, missing map[flowEdge]bool) {
	const marks = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789!@#$~"
	for len(labels) > 0 {
		lines := slices.Clone(c.lines)
		batch := map[string]flowEdge{}
		for _, mark := range marks {
			l := labels[0]
			tag := strings.Repeat(string(mark), len(l.text))
			if strings.Contains(out, tag) {
				continue
			}
			lines[l.line] = l.replace(lines[l.line], tag)
			batch[tag] = l.edge
			labels = labels[1:]
			if len(labels) == 0 {
				break
			}
		}
		if len(batch) == 0 {
			return
		}
		probe, err := drawFlowchart(strings.Join(lines, "\n"), width, g)
		if err != nil {
			return
		}
		for tag, edge := range batch {
			if !strings.Contains(probe, tag) {
				missing[edge] = true
			}
		}
	}
}

// A head points at a box. Match the adjacent border so that a symbol
// in the middle of a label is not counted as another arrow.
func arrowheads(out string, ascii bool) [4]int {
	left, right, up, down := '◄', '►', '▲', '▼'
	horizontal, vertical := "─┬┴", "│├┤"
	if ascii {
		left, right, up, down = '<', '>', '^', 'v'
		horizontal, vertical = "-+", "|"
	}
	var rows [][]rune
	for line := range strings.SplitSeq(out, "\n") {
		rows = append(rows, []rune(line))
	}
	border := func(x, y int, chars string) bool {
		return y >= 0 && y < len(rows) && x >= 0 && x < len(rows[y]) && strings.ContainsRune(chars, rows[y][x])
	}
	var heads [4]int
	for y, row := range rows {
		for x, r := range row {
			switch {
			case r == left && border(x-1, y, vertical):
				heads[0]++
			case r == right && border(x+1, y, vertical):
				heads[1]++
			case r == up && border(x, y-1, horizontal):
				heads[2]++
			case r == down && border(x, y+1, horizontal):
				heads[3]++
			}
		}
	}
	return heads
}

// Compare visible arrowheads in each direction, including unlabelled edges.
func (c *flowchart) keepsArrowheads(before, after string, width int, g *glyphs) bool {
	prev, next := arrowheads(before, g.ascii), arrowheads(after, g.ascii)
	total := 0
	for i, n := range next {
		if n < prev[i] {
			return false
		}
		total += n
	}
	// Both drawings may already be compact. Try normal spacing once
	// if even the original was missing a head.
	return width <= 0 || total >= len(c.arrows)
}

// Only opposite transitions can trigger a redraw. The redraw must
// keep all other edges readable.
func (c *flowchart) restoreLabels(out string, width int, g *glyphs) string {
	if len(c.labels) == 0 && len(c.noteNodes) == 0 {
		return out
	}
	move := map[flowEdge]bool{}
	for e := range c.missingLabels(out, width, g, nil) {
		move[e], move[e.reverse()] = true, true
	}
	if len(move) == 0 && len(c.noteNodes) == 0 {
		return out
	}
	if c.suffixes == nil {
		c.suffixes = distinctSuffixes(slices.Collect(maps.Values(c.nodes)), g)
	}

	// A longer box can force other labels onto the same cells. Retry
	// with natural spacing and the ID on its own line before moving any
	// more labels. Each subsequent pass removes at least one more label.
	lineCount := len(c.lines)
	layoutWidth := width
	for {
		c.lines = c.lines[:lineCount]
		notes := c.moveLabels(move, width, layoutWidth == 0)
		src := strings.Join(c.lines, "\n")
		next, err := drawFlowchart(src, layoutWidth, g)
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
		lost := c.missingLabels(next, layoutWidth, g, move)
		if len(lost) == 0 {
			if len(notes) == 0 {
				return next
			}
			return next + "\n\n" + strings.Join(notes, "\n")
		}
		if layoutWidth > 0 {
			layoutWidth = 0
			continue
		}
		for e := range lost {
			move[e], move[e.reverse()] = true, true
		}
	}
}

// Reserve all original captions before assigning suffixes. State
// diagrams share one namespace across regions because a note in one
// region can name a state in another.
func distinctSuffixes(nodes []flowNode, g *glyphs) map[string]string {
	uses := map[string]int{}
	for _, n := range nodes {
		uses[n.text()]++
	}
	suffixes := map[string]string{}
	slices.SortFunc(nodes, func(a, b flowNode) int { return strings.Compare(a.id, b.id) })
	for _, node := range nodes {
		name := node.text()
		if uses[name] < 2 || node.id == "" {
			continue
		}
		base := "(" + breakLinks(node.id, g.ascii) + ")"
		suffix := base
		for i := 2; uses[name+" "+suffix] > 0; i++ {
			suffix = fmt.Sprintf("%s #%d", base, i)
		}
		uses[name+" "+suffix]++
		suffixes[node.id] = suffix
	}
	return suffixes
}

func (c *flowchart) moveLabels(move map[flowEdge]bool, width int, splitID bool) []string {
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
		if suffix := c.suffixes[node.id]; suffix != "" {
			node.caption += sep + suffix
			c.lines = append(c.lines, fmt.Sprintf(`%s["%s"]`, key, node.caption))
			c.aliases[node.id] = node.text()
		}
		return node.text()
	}
	for _, key := range c.noteNodes {
		name(key)
	}
	var notes []string
	for _, l := range c.labels {
		if move[l.edge] {
			c.lines[l.line] = l.replace(c.lines[l.line], strings.Repeat(" ", len(l.text)))
			note := name(l.edge.from) + " --> " + name(l.edge.to) + ": " + l.text
			notes = append(notes, wrapHanging(note, width)...)
		}
	}
	return notes
}

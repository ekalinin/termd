package diagram

import (
	"fmt"
	"regexp"
	"strings"

	mdiagram "github.com/AlexanderGrooff/mermaid-ascii/pkg/diagram"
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
	edge                     flowEdge
	line                     int
	left, arrow, text, right string
}

// flowchartLabels checks the actual drawing before changing any links.
// Two nodes with other incoming edges can have separate return paths or
// share a single label position, depending on the order of declarations.
func flowchartLabels(src, out string, width int, g *glyphs) (string, []string) {
	if !strings.Contains(src, "|") {
		return src, nil
	}
	lines := strings.Split(src, "\n")
	names := map[string]string{}
	nodeID := func(node string) string {
		id, _, _ := strings.Cut(node, ":::")
		if i := strings.IndexAny(node, "[({"); i >= 0 {
			id = node[:i]
			name := strings.TrimSpace(node[i+1 : strings.LastIndexAny(node, "])}")])
			names[id] = brRE.ReplaceAllString(strings.Trim(name, `"`), " ")
		} else if _, ok := names[id]; !ok {
			names[id] = id
		}
		return id
	}

	var labels []flowLabel
	incoming := map[string]map[string]bool{}
	header := headerLine(lines)
	if header > 0 {
		_, title := mdiagram.StripFrontmatter(src)
		out = strings.TrimPrefix(out, strings.TrimSpace(title)+"\n\n")
	}
	for i := header + 1; i < len(lines); i++ {
		m := flowLineRE.FindStringSubmatch(strings.TrimSpace(lines[i]))
		// The outer pipes delimit the label, which may itself contain
		// pipes. Leave chains such as A -->|x| B -->|y| C untouched.
		if m == nil || flowArrowRE.MatchString(m[3]) {
			continue
		}
		from := nodeID(m[1])
		for _, target := range flowNodeRE.FindAllString(m[4], -1) {
			to := nodeID(target)
			if m[3] != "" {
				labels = append(labels, flowLabel{flowEdge{from, to}, i, m[1], m[2], m[3], target})
			}
			// Keep self-links in the group, but they cannot form an
			// opposite pair or put two nodes on the same level.
			if from == to {
				continue
			}
			if incoming[to] == nil {
				incoming[to] = map[string]bool{}
			}
			incoming[to][from] = true
		}
	}

	move := map[flowEdge]bool{}
	for _, l := range labels {
		e := l.edge
		if move[e] || !incoming[e.from][e.to] || len(incoming[e.from]) < 2 || len(incoming[e.to]) < 2 {
			continue
		}
		if !labelVisible(l.text, out, names, labels, g) {
			move[e], move[e.reverse()] = true, true
		}
	}
	if len(move) == 0 {
		return src, nil
	}
	return moveFlowLabels(lines, labels, names, move, width)
}

// Count all expected uses, including a copy on another branch of a
// grouped link. A caption or longer label containing the same word must
// not stand in for a missing transition.
func labelVisible(label, out string, names map[string]string, labels []flowLabel, g *glyphs) bool {
	want := 0
	for _, name := range names {
		want += strings.Count(name, label)
	}
	for _, l := range labels {
		want += strings.Count(l.text, label)
	}
	got := strings.Count(out, label)
	// Spaces in a label on a horizontal line can show the stroke underneath.
	if inline := strings.ReplaceAll(label, " ", g.horizontal); inline != label {
		got += strings.Count(out, inline)
	}
	return got >= want
}

// moveFlowLabels keeps unrelated targets of a grouped link labelled.
// mermaid-ascii reserves space by byte length, so blank the label without
// shrinking the space used for arrowheads and neighbouring links.
func moveFlowLabels(lines []string, labels []flowLabel, names map[string]string, move map[flowEdge]bool, width int) (string, []string) {
	uses := map[string]int{}
	for _, name := range names {
		uses[name]++
	}
	// A later declaration changes the caption of an existing node. Use
	// the same identifier in the box and note when captions coincide.
	name := func(id string) string {
		if uses[names[id]] > 1 {
			names[id] += " (" + id + ")"
			lines = append(lines, fmt.Sprintf(`%s["%s"]`, id, names[id]))
		}
		return names[id]
	}

	// Expand a group only if at least one target needs a note.
	changed := map[int][]string{}
	for _, l := range labels {
		if move[l.edge] {
			changed[l.line] = nil
		}
	}
	var notes []string
	for _, l := range labels {
		if _, ok := changed[l.line]; !ok {
			continue
		}
		text := l.text
		if move[l.edge] {
			note := name(l.edge.from) + " --> " + name(l.edge.to) + ": " + text
			notes = append(notes, wrapHanging(note, width)...)
			text = strings.Repeat(" ", len(text))
		}
		changed[l.line] = append(changed[l.line], l.left+" "+l.arrow+"|"+text+"| "+l.right)
	}
	for i, links := range changed {
		lines[i] = strings.Join(links, "\n")
	}
	return strings.Join(lines, "\n"), notes
}

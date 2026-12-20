package diagram

import (
	"cmp"
	"regexp"
	"strings"
)

// Match node declarations and directed links, including A --> B & C.
// State diagrams use generated ids and quoted box labels. Leave other
// Mermaid constructs to the library.
const flowNode = `[\p{L}\p{N}_.-]+(?:\[".*?"\]|\[[^\]]*\]|\([^)]*\)|\{[^}]*\})?`
const flowTargets = flowNode + `(?:\s+&\s+` + flowNode + `)*`

var flowNodeRE = regexp.MustCompile(flowNode)
var flowLineRE = regexp.MustCompile(`^(` + flowNode +
	`)(?:(\s*(?:-->|-\.->|==>)\s*)(?:\|([^|]+)\|)?\s*(` + flowTargets + `))?\s*;?\s*(?:%%.*)?$`)

// flowchartLabels moves labels to transition notes when both ends of a
// two-way link have other incoming edges. The library can place those nodes
// on the same level, where its two arrows share one label position. Keep
// both edges in the graph and identify each direction by its visible names.
func flowchartLabels(src string, width int) (string, []string) {
	if !strings.Contains(src, "|") {
		return src, nil
	}
	type label struct {
		from, to  string
		line, pos int
		text      string
	}
	var labels []label
	names := map[string]string{}
	nodeID := func(node string) string {
		if i := strings.IndexAny(node, "[({"); i >= 0 {
			name := strings.Trim(node[i+1:len(node)-1], `"`)
			names[node[:i]] = brRE.ReplaceAllString(name, " ")
			return node[:i]
		}
		return node
	}
	incoming := map[string]map[string]bool{}
	lines := strings.Split(src, "\n")
	for i := headerLine(lines) + 1; i < len(lines); i++ {
		m := flowLineRE.FindStringSubmatch(strings.TrimSpace(lines[i]))
		if m == nil {
			continue
		}
		from := nodeID(m[1])
		targets := flowNodeRE.FindAllString(m[4], -1)
		for _, target := range targets {
			to := nodeID(target)
			if from == to {
				continue
			}
			if incoming[to] == nil {
				incoming[to] = map[string]bool{}
			}
			incoming[to][from] = true
			if m[3] != "" && len(targets) == 1 {
				labels = append(labels, label{from, to, i, len(m[1]) + len(m[2]) + 1, m[3]})
			}
		}
	}

	var notes []string
	for _, l := range labels {
		if !incoming[l.from][l.to] || len(incoming[l.from]) < 2 || len(incoming[l.to]) < 2 {
			continue
		}
		// A one-space label reserves room for both arrowheads. Without it
		// compact layout can squeeze the entire link into one column.
		line := strings.TrimSpace(lines[l.line])
		lines[l.line] = line[:l.pos] + " " + line[l.pos+len(l.text):]
		from, to := cmp.Or(names[l.from], l.from), cmp.Or(names[l.to], l.to)
		notes = append(notes, wrapHanging(from+" --> "+to+": "+l.text, width)...)
	}
	if len(notes) == 0 {
		return src, nil
	}
	return strings.Join(lines, "\n"), notes
}

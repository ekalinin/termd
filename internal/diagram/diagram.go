package diagram

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	mdiagram "github.com/AlexanderGrooff/mermaid-ascii/pkg/diagram"
	mrender "github.com/AlexanderGrooff/mermaid-ascii/pkg/render"

	"github.com/ekalinin/termd/internal/text"
)

// Language returns the diagram language named by a code block info string
// and whether the block is a diagram at all.
func Language(info string) (string, bool) {
	fields := strings.Fields(info)
	if len(fields) == 0 {
		return "", false
	}
	switch lang := strings.ToLower(fields[0]); lang {
	case "mermaid", "plantuml", "puml":
		return lang, true
	}
	return "", false
}

// headerLine returns the index of the line that declares the mermaid diagram
// type: the first line that is not blank, not a %% comment and not part of a
// leading --- frontmatter block. It returns -1 when there is none.
func headerLine(lines []string) int {
	i := 0
	for i < len(lines) && strings.TrimSpace(lines[i]) == "" {
		i++
	}
	if i < len(lines) && strings.TrimSpace(lines[i]) == "---" {
		for i++; i < len(lines) && strings.TrimSpace(lines[i]) != "---"; i++ {
		}
		i++
	}
	for ; i < len(lines); i++ {
		s := strings.TrimSpace(lines[i])
		if s == "" || strings.HasPrefix(s, "%%") {
			continue
		}
		return i
	}
	return -1
}

// MermaidType returns the diagram type keyword of a mermaid source, for
// example "sequenceDiagram" or "flowchart", or "" when there is none.
func MermaidType(src string) string {
	lines := strings.Split(src, "\n")
	i := headerLine(lines)
	if i < 0 {
		return ""
	}
	return strings.Fields(lines[i])[0]
}

// Result is a rendered diagram block.
type Result struct {
	Lines []text.Line
	// Wide is true when the block is wider than the output width.
	Wide bool
	// Fallback is true when the source is shown in a frame.
	Fallback bool
}

// renderDiagram is the library entry point; tests replace it to inject
// failures.
var renderDiagram = mrender.RenderDiagramWithStatus

var errRendererPanic = errors.New("renderer failed")

// safeRender calls the library and turns a panic into an error, so one
// broken diagram never aborts the document.
func safeRender(src string, cfg *mdiagram.Config) (out string, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("%w: %v", errRendererPanic, r)
		}
	}()
	out, _, err = renderDiagram(src, cfg)
	return clean(out), err
}

var ansiRE = regexp.MustCompile(`\x1b\[[0-9;?]*[a-zA-Z]`)

// clean strips escape sequences, trailing spaces and trailing empty lines
// from library output.
func clean(out string) string {
	lines := strings.Split(ansiRE.ReplaceAllString(out, ""), "\n")
	for i, l := range lines {
		lines[i] = strings.TrimRight(l, " ")
	}
	for len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return strings.Join(lines, "\n")
}

// blockWidth returns the width of the widest line of s.
func blockWidth(s string) int {
	w := 0
	for l := range strings.SplitSeq(s, "\n") {
		w = max(w, text.Width(l))
	}
	return w
}

// glyphs are the characters that termd draws in diagrams itself, around
// the output of mermaid-ascii.
type glyphs struct {
	// ascii selects the ASCII mode of mermaid-ascii and of breakLinks.
	ascii bool
	// The corners and the lines of a frame.
	topLeft, topRight, bottomLeft, bottomRight, horizontal, vertical string
	// branch and last start a node of a mindmap, guide continues the line
	// of an ancestor with a later sibling.
	branch, last, guide string
	// The cells of the bar of a task, an active task and a done task, and
	// of a milestone.
	bar, active, done, milestone string
	// symbols are the texts of the states drawn as a symbol, and region is
	// the character of the line between concurrent regions.
	symbols map[stateKind]string
	region  string
}

var unicodeGlyphs = glyphs{
	topLeft: "┌", topRight: "┐", bottomLeft: "└", bottomRight: "┘", horizontal: "─", vertical: "│",
	branch: "├── ", last: "└── ", guide: "│   ",
	bar: "█", active: "▓", done: "░", milestone: "◆",
	symbols: symbols, region: "┈",
}

var asciiGlyphs = glyphs{
	ascii:   true,
	topLeft: "+", topRight: "+", bottomLeft: "+", bottomRight: "+", horizontal: "-", vertical: "|",
	branch: "|-- ", last: "`-- ", guide: "|   ",
	bar: "#", active: "=", done: "-", milestone: "*",
	symbols: map[stateKind]string{stateStart: "*", stateEnd: "(*)", stateChoice: "<>", stateBar: "==="}, region: ".",
}

// config returns the mermaid-ascii configuration for g.
func (g *glyphs) config() *mdiagram.Config {
	cfg := mdiagram.DefaultConfig()
	cfg.UseAscii = g.ascii
	return cfg
}

// Render draws a diagram block for an output width. Supported mermaid
// diagrams are drawn as text; everything else is shown as framed source.
func Render(lang, src string, width int) Result {
	return render(lang, src, width, &unicodeGlyphs)
}

// RenderASCII is Render with ASCII characters only, apart from the text of
// the source.
func RenderASCII(lang, src string, width int) Result {
	return render(lang, src, width, &asciiGlyphs)
}

func render(lang, src string, width int, g *glyphs) Result {
	src = strings.TrimRight(src, "\n")
	if lang != "mermaid" {
		typ := plantumlType(src)
		out, err := renderPlantUML(typ, src, width, g)
		switch {
		case typ == "":
			return fallback(src, width, g, lang, "not supported")
		case err != nil:
			return fallback(src, width, g, lang, typ, reason(err))
		}
		return result(out, width)
	}
	typ := MermaidType(src)
	var out string
	var err error
	switch typ {
	case "sequenceDiagram", "erDiagram":
		out, err = safeRender(src, g.config())
	case "flowchart", "graph":
		out, err = renderFlowchart(src, width, g)
	case "stateDiagram", "stateDiagram-v2":
		out, err = renderState(src, width, g)
	case "mindmap":
		out, err = renderMindmap(src, width, g)
	case "gantt":
		out, err = renderGantt(src, width, g)
	case "":
		return fallback(src, width, g, lang, "no diagram type")
	default:
		return fallback(src, width, g, lang, typ, "not supported")
	}
	if err != nil {
		return fallback(src, width, g, lang, typ, reason(err))
	}
	return result(out, width)
}

// result turns drawn diagram text into a block, wide when it is wider than
// width.
func result(out string, width int) Result {
	lines := strings.Split(out, "\n")
	res := Result{Lines: make([]text.Line, len(lines))}
	for i, l := range lines {
		res.Lines[i] = text.Plain(l)
	}
	res.Wide = blockWidth(out) > width
	return res
}

// renderFlowchart keeps the labels of opposite arrows readable even when
// the library routes both arrows through the same cells.
func renderFlowchart(src string, width int, g *glyphs) (string, error) {
	out, err := fitFlowchart(src, width, g)
	if err != nil {
		return out, err
	}
	updated, notes := flowchartLabels(src, out, width, g)
	if len(notes) == 0 {
		return out, nil
	}
	out, err = fitFlowchart(updated, width, g)
	if err != nil {
		return "", err
	}
	return out + "\n\n" + strings.Join(notes, "\n"), nil
}

// fitFlowchart fits a flowchart into width: first with compacted spacing,
// then, for a horizontal flowchart, laid out top-to-bottom. The narrower
// result wins when neither fits.
func fitFlowchart(src string, width int, g *glyphs) (string, error) {
	cfg := g.config()
	cfg.MaxWidth = width
	out, err := safeRender(src, cfg)
	if err != nil && !errors.Is(err, errRendererPanic) {
		return out, err
	}
	if err == nil && blockWidth(out) <= width {
		return out, nil
	}
	vertical, ok := toTopDown(src)
	if !ok {
		return out, err
	}
	if err != nil {
		// A compact layout can panic on a cycle. Only reflow if the
		// original graph renders successfully at its natural width.
		full, fullErr := safeRender(src, g.config())
		if fullErr != nil {
			return out, err
		}
		if blockWidth(full) <= width {
			return full, nil
		}
		out = full
	}
	if out2, err2 := safeRender(vertical, cfg); err2 == nil && blockWidth(out2) < blockWidth(out) {
		return out2, nil
	}
	return out, nil
}

// toTopDown rewrites an LR or RL flowchart header to TD.
func toTopDown(src string) (string, bool) {
	lines := strings.Split(src, "\n")
	i := headerLine(lines)
	if i < 0 {
		return src, false
	}
	fields := strings.Fields(lines[i])
	if len(fields) < 2 {
		return src, false
	}
	switch strings.TrimSuffix(fields[1], ";") {
	case "LR", "RL":
	default:
		return src, false
	}
	indent := lines[i][:len(lines[i])-len(strings.TrimLeft(lines[i], " \t"))]
	fields[1] = "TD"
	lines[i] = indent + strings.Join(fields, " ")
	return strings.Join(lines, "\n"), true
}

// libraryPrefixRE matches the "failed to parse sequence diagram: " style
// prefix of library errors; the label already names the diagram type.
var libraryPrefixRE = regexp.MustCompile(`^failed to (parse|render|detect) [^:]*: `)

// reason returns the first line of err for a frame label.
func reason(err error) string {
	line, _, _ := strings.Cut(err.Error(), "\n")
	return libraryPrefixRE.ReplaceAllString(line, "$1 error: ")
}

// fallback shows src in a frame labelled with the language, the detected
// type and the reason.
func fallback(src string, width int, g *glyphs, labelParts ...string) Result {
	lines := frame(strings.Join(labelParts, " - "), src, g)
	res := Result{Fallback: true, Lines: make([]text.Line, len(lines))}
	for i, l := range lines {
		res.Lines[i] = text.Plain(l)
		res.Wide = res.Wide || text.Width(l) > width
	}
	return res
}

// Frame draws src inside a box whose top border carries label.
func Frame(label, src string) []string {
	return frame(label, src, &unicodeGlyphs)
}

// FrameASCII is Frame with ASCII characters.
func FrameASCII(label, src string) []string {
	return frame(label, src, &asciiGlyphs)
}

func frame(label, src string, g *glyphs) []string {
	body := strings.Split(strings.ReplaceAll(src, "\t", "    "), "\n")
	inner := text.Width(label) + 1
	for _, l := range body {
		inner = max(inner, text.Width(l))
	}
	out := make([]string, 0, len(body)+2)
	out = append(out, g.topLeft+g.horizontal+" "+label+" "+strings.Repeat(g.horizontal, inner-text.Width(label)-1)+g.topRight)
	for _, l := range body {
		out = append(out, g.vertical+" "+l+strings.Repeat(" ", inner-text.Width(l))+" "+g.vertical)
	}
	out = append(out, g.bottomLeft+strings.Repeat(g.horizontal, inner+2)+g.bottomRight)
	return out
}

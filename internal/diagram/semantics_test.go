package diagram

import (
	"strings"
	"testing"
)

// Keep these expectations independent of the renderer. A translation and
// its reference flowchart can both lose the same label or arrow.
func TestTransitionDirection(t *testing.T) {
	const horizontal = `┌──────┐       ┌─────────┐
│      │       │         │
│ Idle ├─open─►│ Loading │
│      │       │         │
└──────┘       └─────────┘`
	const vertical = `┌─────────┐
│         │
│   Idle  │
│         │
└────┬────┘
     │
     │
   open
     │
     ▼
┌─────────┐
│         │
│ Loading │
│         │
└─────────┘`

	const flow = "flowchart LR\nIdle -->|open| Loading"
	const state = "stateDiagram-v2\ndirection LR\nIdle --> Loading : open"
	tests := []struct {
		name, src string
		width     int
		want      string
	}{
		{"flowchart LR", flow, 80, horizontal},
		{"state LR", state, 80, horizontal},
		{"flowchart TB", "flowchart TB\nIdle -->|open| Loading", 80, vertical},
		{"state TB", "stateDiagram-v2\ndirection TB\nIdle --> Loading : open", 80, vertical},
		{"flowchart LR reflow", flow, 16, vertical},
		{"state LR reflow", state, 16, vertical},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := drawn(t, "mermaid", tt.src, tt.width); got != tt.want {
				t.Errorf("got\n%s\nwant\n%s", got, tt.want)
			}
		})
	}
}

func TestOppositeTransitions(t *testing.T) {
	t.Run("separate paths", func(t *testing.T) {
		const src = "stateDiagram-v2\ndirection LR\nRunning --> Paused : pause\nPaused --> Running : resume"
		const want = `┌─────────┐         ┌────────┐
│         │         │        │
│ Running ├──pause─►│ Paused │
│         │         │        │
└─────────┘         └────┬───┘
     ▲                   │
     └──────resume───────┘`
		if got := drawn(t, "mermaid", src, 80); got != want {
			t.Errorf("got\n%s\nwant\n%s", got, want)
		}
		// Compact horizontal layout can fail inside the library. The same
		// cycle fits vertically and must still show both transitions.
		got := drawn(t, "mermaid", src, 20)
		for _, part := range []string{"Running │◄", "pause    resume", "▼", "Paused ├"} {
			if !strings.Contains(got, part) {
				t.Errorf("missing %q in narrow diagram\n%s", part, got)
			}
		}
	})

	t.Run("single incoming path after compact layout failure", func(t *testing.T) {
		const src = "stateDiagram-v2\ndirection LR\nRunning --> Done\nPaused --> Paused\nPaused --> Running : resume\nRunning --> Paused : pause"
		for _, render := range []func(*testing.T, string, string, int) string{drawn, drawnASCII} {
			got := render(t, "mermaid", src, 20)
			chart, notes, _ := strings.Cut(got, "\n\n")
			if !strings.Contains(chart, "Done") || strings.Join(strings.Fields(notes), " ") != "Paused --> Running: resume Running --> Paused: pause" {
				t.Errorf("missing opposite transitions in narrow diagram:\n%s", got)
			}
		}
	})

	t.Run("compact spacing", func(t *testing.T) {
		const src = "graph TD\nX --> D[\"All done\"]\nX --> E{Error}\nD-->|keep|E\nE-->|drop|D"
		got := drawn(t, "mermaid", src, 22)
		for _, want := range []string{"All done ├◄─────►┤ Error", "All done --> Error:\n  keep", "Error --> All done:\n  drop"} {
			if !strings.Contains(got, want) {
				t.Errorf("missing %q in\n%s", want, got)
			}
		}
	})

	// The branches from Loading put Done and Error on the same row. When
	// both labels would occupy the same cells, each still needs a direction.
	const transitions = `Loading --> Done : ok
Loading --> Error : failed
Done --> Error : fallback
Error --> Done : ignore`
	const flow = `flowchart TB
Loading -->|ok| Done
Loading -->|failed| Error
Done -->|fallback| Error
Error -->|ignore| Done`
	const labels = "\n\nDone --> Error: fallback\nError --> Done: ignore"
	t.Run("grouped targets", func(t *testing.T) {
		const src = "flowchart LR\nLoading --> Done & Error\nDone -->|fallback| Error\nError -->|ignore| Done"
		got := drawn(t, "mermaid", src, 80)
		if !strings.HasSuffix(got, labels) || !strings.Contains(got, "▲") || !strings.Contains(got, "▼") {
			t.Errorf("missing opposite arrows or labels in\n%s", got)
		}
	})

	tests := []struct{ name, lang, src string }{
		{"flowchart", "mermaid", flow},
		{"mermaid state", "mermaid", "stateDiagram-v2\n" + transitions},
		{"plantuml state", "plantuml", "@startuml\nstate Loading\n" + transitions + "\n@enduml"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, w := range []int{40, 60, 80, 100} {
				check := func(got, edge string) {
					t.Helper()
					for _, want := range []string{"ok", "failed", edge} {
						if !strings.Contains(got, want) {
							t.Errorf("width %d: missing %q in\n%s", w, want, got)
							return
						}
					}
					if !strings.HasSuffix(got, labels) {
						t.Errorf("width %d: want labels%s\ngot\n%s", w, labels, got)
					}
				}
				check(drawn(t, tt.lang, tt.src, w), "│   Done  ├◄─────────►┤ Error │")
				check(drawnASCII(t, tt.lang, tt.src, w), "|   Done  |<--------->| Error |")
			}
		})
	}
}

// These examples check the final drawing, including labels on edges that
// share a node with a return path.
func TestFlowchartLabelPlacement(t *testing.T) {
	tests := []struct {
		name, src string
		inline    []string
		notes     string
	}{
		{
			"chain with quoted nodes",
			`flowchart TD
X --> A & B
A["Alpha"] --> C["Gamma"] -->|one| B
B -->|two| A`,
			[]string{"Alpha", "Gamma", "one", "two"}, "",
		},
		{
			"separate paths with incoming edges",
			`stateDiagram-v2
A --> B : fallback
B --> A : recover
X --> A : ok
X --> B : no
X --> C`,
			[]string{"fallback", "recover", "ok", "no"}, "",
		},
		{
			"guard containing pipes",
			`stateDiagram-v2
Loading --> Done : ok
Loading --> Error : failed
Done --> Error : timeout || rejected
Error --> Done : ignore`,
			[]string{"ok", "failed"}, "Done --> Error: timeout || rejected\nError --> Done: ignore",
		},
		{
			"node classes",
			`flowchart TD
X --> A & B
A[Done]:::success
B[Error]:::failure
A -->|fallback| B
B -->|ignore| A`,
			[]string{"Done", "Error"}, "Done --> Error: fallback\nError --> Done: ignore",
		},
		{
			"separate paths with identical names",
			`flowchart TD
A[Task] -->|fallback| B[Task]
B -->|recover| A
X --> A
X --> B`,
			[]string{"fallback", "recover"}, "",
		},
		{
			"grouped targets with one return path",
			`flowchart TD
X --> A & B
A -->|retry| B & C
B -->|cancel| A`,
			[]string{"\n   retry\n", "C"}, "A --> B: retry\nB --> A: cancel",
		},
		{
			"grouped targets with a self loop",
			`flowchart TD
X --> A & B
A -->|retry| B & A
B -->|cancel| A`,
			[]string{"retry"}, "A --> B: retry\nB --> A: cancel",
		},
		{
			"grouped targets with a separate return path",
			`flowchart TD
X --> A & B
A -->|retry| B & C
B -->|cancel| A
C -->|back| A`,
			[]string{"retry", "back"}, "A --> B: retry\nB --> A: cancel",
		},
		{
			"label also used as a node caption",
			`flowchart TD
X --> A & B
A[Done]
B[Error]
A -->|Done| B
B -->|ignore| A`,
			[]string{"Done", "Error"}, "Done --> Error: Done\nError --> Done: ignore",
		},
		{
			"label contained in its reverse",
			`flowchart TD
X --> A & B
A -->|ok| B
B -->|okgo| A`,
			[]string{"A", "B"}, "A --> B: ok\nB --> A: okgo",
		},
		{
			"short label overwrites identical part of long label",
			"flowchart TD\nX --> A & B\nA -->|unlocked| B\nB -->|lock| A",
			[]string{"A", "B"}, "A --> B: unlocked\nB --> A: lock",
		},
		{
			"same substring on separate paths",
			"flowchart TD\nA -->|unlocked| B\nB -->|lock| A\nX --> A & B",
			[]string{"unlocked    lock"}, "",
		},
		{
			"padded label on a neighbouring path",
			"flowchart TD\nX --> A & B\nA -->|retry| B\nB -->|abort| A\nA -->| save | C",
			[]string{"save", "C"}, "A --> B: retry\nB --> A: abort",
		},
		{
			"overlap with identical names",
			`flowchart TD
X --> A & B
A[Task] -->|fallback| B[Task]
B -->|recover| A`,
			[]string{"Task (A)", "Task (B)"}, "Task (A) --> Task (B): fallback\nTask (B) --> Task (A): recover",
		},
		{
			"grouped label on two opposite pairs",
			`flowchart TD
X --> A & B
A -->|retry| B & C
B -->|cancel| A
C -->|back| A
B --> C`,
			[]string{"retry    back"}, "A --> B: retry\nB --> A: cancel",
		},
		{
			"subgraph title matches missing label",
			`flowchart TD
subgraph pass
X --> A & B
A -->|pass| B
B -->|fail| A
end`,
			[]string{"pass"}, "A --> B: pass\nB --> A: fail",
		},
		{
			"subgraph end matches visible label",
			`flowchart TD
subgraph Job
A -->|end| B
B -->|retry| A
X --> A
X --> B
end`,
			[]string{"end", "retry"}, "",
		},
		{
			"hexagon captions",
			`flowchart TD
X --> A & B
A -->|ok| B
B -->|error| A
A{{Task}}
B{{Task}}`,
			[]string{"Task (A)", "Task (B)"}, "Task (A) --> Task (B): ok\nTask (B) --> Task (A): error",
		},
		{
			"cylinder and asymmetric captions",
			`flowchart TD
X --> A & B
A[(Data)] -->|ok| B>Task]
B -->|error| A`,
			[]string{"Data", "Task"}, "Data --> Task: ok\nTask --> Data: error",
		},
		{
			"quoted state descriptions",
			`stateDiagram-v2
X --> A
X --> B
A --> B : ok
B --> A : error
A : show "OK"
B : show "OK"`,
			[]string{`show "OK" (A)`, `show "OK" (B)`}, `show "OK" (A) --> show "OK" (B): ok
show "OK" (B) --> show "OK" (A): error`,
		},
		{
			"state notes use the original IDs",
			`stateDiagram-v2
Loading --> Ready
Loading --> Failed
Ready --> Failed : retry
Failed --> Ready : abort
Ready : Task
Failed : Task
note right of Ready: first`,
			[]string{"Task (Ready)", "Task (Failed)"}, `Task (Ready) --> Task (Failed): retry
Task (Failed) --> Task (Ready): abort

Task (Ready): first`,
		},
		{
			"arrow next to a boxed target",
			`flowchart TD
X-->A[Done]
X-->B[Error]
A-->|ok|B
B-->|error|A`,
			[]string{"Done", "Error"}, "Done --> Error: ok\nError --> Done: error",
		},
		{
			"grouped sources and targets",
			`flowchart TD
X & Y --> A & B
A -->|retry| B
B -->|abort| A`,
			[]string{"X", "Y"}, "A --> B: retry\nB --> A: abort",
		},
		{
			"classes with semicolons",
			`flowchart TD
X --> A & B
A -->|retry| B
B -->|abort| A
A[Done]:::ok;
B[Failed]:::bad;`,
			[]string{"Done", "Failed"}, "Done --> Failed: retry\nFailed --> Done: abort",
		},
		{
			"arrow inside label",
			`flowchart TD
X --> A & B
A -->|x --> y| B
B -->|abort| A`,
			[]string{"A", "B"}, "A --> B: x --> y\nB --> A: abort",
		},
		{
			"arrowhead in label",
			`flowchart TD
X --> A & B
A -->|retry| B
B -->|▼| A`,
			[]string{"A", "B"}, "A --> B: retry\nB --> A: ▼",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, render := range []func(*testing.T, string, string, int) string{drawn, drawnASCII} {
				got := render(t, "mermaid", tt.src, 80)
				chart, notes, _ := strings.Cut(got, "\n\n")
				if notes != tt.notes {
					t.Errorf("want notes %q, got\n%s", tt.notes, got)
				}
				for _, label := range tt.inline {
					if strings.Count(chart, label) != 1 {
						t.Errorf("want %q once on the diagram, got\n%s", label, got)
					}
				}
			}
		})
	}
}

func TestFlowchartTitleDoesNotCountAsLabel(t *testing.T) {
	const src = `---
title: Done
---
flowchart TD
X --> A & B
A -->|Done| B
B -->|ignore| A`
	got := drawn(t, "mermaid", src, 80)
	if !strings.HasPrefix(got, "Done\n\n") || !strings.HasSuffix(got, "\n\nA --> B: Done\nB --> A: ignore") {
		t.Errorf("expected both the title and the directed labels, got\n%s", got)
	}
}

func TestInvalidFlowchartDirection(t *testing.T) {
	for _, dir := range []string{"lr", "rl"} {
		src := "flowchart " + dir + "\nStart --> Finish"
		got := Render("mermaid", src, 80)
		if !got.Fallback || !strings.Contains(lines(got), "unsupported graph direction '"+dir+"'") || !strings.Contains(lines(got), "flowchart "+dir) {
			t.Errorf("expected original direction and parse error for %q, got\n%s", dir, lines(got))
		}
	}
}

func TestVerticalFlowchartCompactPanic(t *testing.T) {
	const src = `flowchart TD
X --> A[Task] & B[Task]
A -->|retry| B
B -->|abort| A
A -->|after| A`
	for _, render := range []func(*testing.T, string, string, int) string{drawn, drawnASCII} {
		got := render(t, "mermaid", src, 30)
		if !strings.Contains(got, "after") || !strings.HasSuffix(got, "Task (A) --> Task (B): retry\nTask (B) --> Task (A): abort") {
			t.Errorf("want the self loop and both directed notes, got\n%s", got)
		}
	}
}

func TestFlowchartKeepsNeighbouringLabels(t *testing.T) {
	const src = `flowchart TD
X --> A[Task] & B[Task]
A -->|retry| B
B -->|abort| A
C -->|quit| B
B -->|save| C`
	for _, render := range []func(*testing.T, string, string, int) string{drawn, drawnASCII} {
		got := render(t, "mermaid", src, 30)
		chart, notes, _ := strings.Cut(got, "\n\n")
		if !strings.Contains(chart, "quit") || !strings.Contains(chart, "save") ||
			notes != "Task (A) --> Task (B): retry\nTask (B) --> Task (A): abort" {
			t.Errorf("expected separate quit and save labels and only A/B notes, got\n%s", got)
		}
	}
}

func TestFlowchartKeepsCaptionBreaks(t *testing.T) {
	const src = `flowchart TD
X --> A & B
A -->|ok| B
B -->|error| A
A["Try<br/>again"]
B["Try<br/>again"]`
	for _, render := range []func(*testing.T, string, string, int) string{drawn, drawnASCII} {
		got := render(t, "mermaid", src, 80)
		chart, notes, _ := strings.Cut(got, "\n\n")
		if strings.Count(chart, "Try") != 2 || strings.Contains(chart, "Try again") ||
			!strings.Contains(chart, "again (A)") || !strings.Contains(chart, "again (B)") ||
			notes != "Try again (A) --> Try again (B): ok\nTry again (B) --> Try again (A): error" {
			t.Errorf("want two-line boxes and single-line names in notes, got\n%s", got)
		}
	}
}

func TestPlantUMLStateNoteNames(t *testing.T) {
	const src = `@startuml
state Loading
Loading --> Ready
Loading --> Failed
Ready --> Failed : retry
note on link: fallback
Failed --> Ready : abort
Ready : Task
Failed : Task
note right of Ready: first
@enduml`
	const notes = `Task (Ready) --> Task (Failed): retry
Task (Failed) --> Task (Ready): abort

Task (Ready) --> Task (Failed): fallback
Task (Ready): first`
	for _, render := range []func(*testing.T, string, string, int) string{drawn, drawnASCII} {
		got := render(t, "plantuml", src, 80)
		chart, labels, _ := strings.Cut(got, "\n\n")
		if !strings.Contains(chart, "Task (Ready)") || !strings.Contains(chart, "Task (Failed)") || labels != notes {
			t.Errorf("inconsistent state names in boxes, transitions and notes:\n%s", got)
		}
	}
}

func TestSpacesOverFlowchartStrokes(t *testing.T) {
	for _, tt := range []struct{ direction, arrow, label, unicode, ascii string }{
		{"TD", "-->", "can run", "can│run", "can|run"},
		{"LR", "-.->", "on error", "on┄error", "on error"},
		{"LR", "==>", "on error", "on━error", "on=error"},
	} {
		src := "flowchart " + tt.direction + "\nA " + tt.arrow + "|" + tt.label + "| B\nB -->|recover| A\nX --> A & B"
		for _, tc := range []struct{ got, want string }{
			{drawn(t, "mermaid", src, 80), tt.unicode},
			{drawnASCII(t, "mermaid", src, 80), tt.ascii},
		} {
			if strings.Contains(tc.got, "\n\n") || !strings.Contains(tc.got, tc.want) || !strings.Contains(tc.got, "recover") {
				t.Errorf("want %q and recover on their paths, got\n%s", tc.want, tc.got)
			}
		}
	}
}

func TestRedrawKeepsArrowheads(t *testing.T) {
	const src = `flowchart TD
X --> A[Task] & B[Task] & C
A -->|retry| B
B -->|abort| A
B --> C
C --> B`
	// At 40 columns only the redraw is compact. At 25 both drawings
	// are compact, so the reference alone cannot reveal the missing head.
	for _, width := range []int{40, 25} {
		for _, tt := range []struct{ got, want string }{
			{drawn(t, "mermaid", src, width), "├◄───►┤ C"},
			{drawnASCII(t, "mermaid", src, width), "|<--->| C"},
		} {
			chart, notes, _ := strings.Cut(tt.got, "\n\n")
			if !strings.Contains(chart, tt.want) || strings.Join(strings.Fields(notes), " ") != "Task (A) --> Task (B): retry Task (B) --> Task (A): abort" {
				t.Errorf("width %d: want both directions to and from C and notes for A/B, got\n%s", width, tt.got)
			}
		}
	}
}

func TestRedrawPreservesFlowchartLines(t *testing.T) {
	const branch = `flowchart TD
X --> A[Task] & B[Task]
A -->|retry| B
B -->|abort| A
`
	for _, render := range []func(*testing.T, string, string, int) string{drawn, drawnASCII} {
		got := render(t, "mermaid", branch+"C -->|quit| B -->|save| C", 30)
		chart, notes, _ := strings.Cut(got, "\n\n")
		if !strings.Contains(chart, "quit") || !strings.Contains(chart, "save") ||
			notes != "Task (A) --> Task (B): retry\nTask (B) --> Task (A): abort" {
			t.Errorf("lost a chain label during redraw:\n%s", got)
		}

		for _, tt := range []struct{ line, caption string }{
			{"A[First] --> C --> D", "First"},
			{"A[Success] --- C", "Success"},
			{"A [Success] ::: final", "Success"},
			{"A[Success]:::final---C", "Success"},
			{`A[Size 12"]`, `Size 12"`},
			{"C--xA[Success]", "Success"},
			{"C--oA[Success]", "Success"},
			{"A[Success] <--> C", "Success"},
			{`A("Success (fast)")`, "Success (fast)"},
			{`A{{"Success } now"}}`, "Success } now"},
			{`A[("Success ] now")]`, "Success ] now"},
			{`A>"Success ] now"]`, "Success ] now"},
		} {
			got = render(t, "mermaid", branch+tt.line, 80)
			chart, notes, _ = strings.Cut(got, "\n\n")
			want := tt.caption + " --> Task: retry\nTask --> " + tt.caption + ": abort"
			if strings.Count(chart, tt.caption) != 1 || strings.Count(chart, "Task") != 1 || notes != want {
				t.Errorf("lost the last caption from %q:\n%s", tt.line, got)
			}
		}

		// If the line is outside our supported syntax the original
		// drawing is still authoritative about the final caption.
		got = render(t, "mermaid", branch+"A[Success] --- C with spaces", 80)
		if !strings.Contains(got, "Success") || !strings.Contains(got, "C with spaces") || strings.Contains(got, "Task (A)") {
			t.Errorf("overwrote a caption on a partially parsed line:\n%s", got)
		}

		src := strings.ReplaceAll(branch, "[Task]", "") + "C -->|save| D;\nE --> D;"
		got = render(t, "mermaid", src, 80)
		chart, notes, _ = strings.Cut(got, "\n\n")
		if strings.Count(chart, "D") != 1 || !strings.Contains(chart, "D;") || !strings.Contains(chart, "save") || notes != "A --> B: retry\nB --> A: abort" {
			t.Errorf("expected a single shared D; node:\n%s", got)
		}
	}
}

func TestStateIDCannotIntroduceLinks(t *testing.T) {
	const src = `stateDiagram-v2
X --> A--ok
X --> B
A--ok : Task
B : Task
A--ok --> B : retry
B --> A--ok : abort
note right of A--ok: first`
	for _, tt := range []struct{ got, id string }{
		{drawn(t, "mermaid", src, 80), "A-‑ok"},
		{drawnASCII(t, "mermaid", src, 80), "A- -ok"},
	} {
		chart, notes, _ := strings.Cut(tt.got, "\n\n")
		name := "Task (" + tt.id + ")"
		want := name + " --> Task (B): retry\nTask (B) --> " + name + ": abort\n\n" + name + ": first"
		if !strings.Contains(chart, name) || !strings.Contains(chart, "Task (B)") || strings.Contains(chart, "n2[") || notes != want {
			t.Errorf("the ID must appear as text in the box and notes, got\n%s", tt.got)
		}
	}
}

func TestStateAliasAvoidsExistingCaption(t *testing.T) {
	const src = `stateDiagram-v2
X --> A
X --> B
A : Task
B : Task (A)
C : Task
A --> B : retry
B --> A : abort`
	for _, render := range []func(*testing.T, string, string, int) string{drawn, drawnASCII} {
		got := render(t, "mermaid", src, 80)
		chart, notes, _ := strings.Cut(got, "\n\n")
		if !strings.Contains(chart, "Task (A) #2") || strings.Count(chart, "Task (A)") != 2 ||
			notes != "Task (A) #2 --> Task (A): retry\nTask (A) --> Task (A) #2: abort" {
			t.Errorf("expected distinct names for all three states, got\n%s", got)
		}
	}
}

func TestPlantUMLLinkNotesToNestedStates(t *testing.T) {
	const src = `@startuml
state Active {
X --> A
X --> B
A : Task
B : Task
A --> B : retry
B --> A : abort
}
Idle --> A
note on link: first
Idle --> B
note on link: second
@enduml`
	for _, render := range []func(*testing.T, string, string, int) string{drawn, drawnASCII} {
		got := render(t, "plantuml", src, 80)
		if !strings.Contains(got, "Idle --> Task (A): first\nIdle --> Task (B): second\n\nActive\n") ||
			!strings.HasSuffix(got, "Task (A) --> Task (B): retry\nTask (B) --> Task (A): abort") {
			t.Errorf("outer notes must use the same names as the nested diagram, got\n%s", got)
		}
	}
}

func TestASCIIArrowGlyphInLabel(t *testing.T) {
	const src = "flowchart TD\nX --> A & B\nA -->|abort| B\nB -->|^| A"
	got := drawnASCII(t, "mermaid", src, 80)
	if !strings.HasSuffix(got, "A --> B: abort\nB --> A: ^") || strings.Contains(got, "ab^rt") {
		t.Errorf("label mistaken for an arrowhead in\n%s", got)
	}
}

func TestRedrawKeepsChosenDirection(t *testing.T) {
	const src = `flowchart LR
X --> A[Task] & B[Task]
A -->|retry| B
B -->|abort| A
A -->|quit| C`
	for _, render := range []func(*testing.T, string, string, int) string{drawn, drawnASCII} {
		got := render(t, "mermaid", src, 26)
		chart, notes, _ := strings.Cut(got, "\n\n")
		if !strings.Contains(chart, "(A)") || !strings.Contains(chart, "(B)") || !strings.Contains(chart, "quit") ||
			strings.Join(strings.Fields(notes), " ") != "Task (A) --> Task (B): retry Task (B) --> Task (A): abort" {
			t.Errorf("lost labels after reflow to TD:\n%s", got)
		}
	}
}

func TestGroupedLinkInChain(t *testing.T) {
	const src = `flowchart TD
X --> A & B
A -->|retry| B & C -->|done| D
B -->|abort| A`
	for _, render := range []func(*testing.T, string, string, int) string{drawn, drawnASCII} {
		got := render(t, "mermaid", src, 80)
		chart, notes, _ := strings.Cut(got, "\n\n")
		if strings.Count(chart, "retry") != 1 || strings.Count(chart, "done") != 2 || notes != "A --> B: retry\nB --> A: abort" {
			t.Errorf("want retry on A/C and done on B/D and C/D:\n%s", got)
		}
	}
}

func TestMultilineFlowchartCaptions(t *testing.T) {
	const pair = "A -->|retry| B\nB -->|abort| A"
	const a, b = "A[\"First\nTask\"]", "B[\"First\nTask\"]"
	for _, body := range []string{
		"X --> A & B\n" + pair + "\n" + a + "\n" + b,
		"X --> " + a + " & " + b + "\n" + pair,
	} {
		for _, render := range []func(*testing.T, string, string, int) string{drawn, drawnASCII} {
			got := render(t, "mermaid", "flowchart TD\n"+body, 80)
			chart, notes, _ := strings.Cut(got, "\n\n")
			if strings.Count(chart, "First") != 2 || strings.Contains(chart, "First Task") ||
				!strings.Contains(chart, "Task (A)") || !strings.Contains(chart, "Task (B)") ||
				notes != "First Task (A) --> First Task (B): retry\nFirst Task (B) --> First Task (A): abort" {
				t.Errorf("ambiguous multiline captions:\n%s", got)
			}
		}
	}
}

func TestASCIIFlowchartLabelCollisions(t *testing.T) {
	const branch = "flowchart TD\nX --> A & B\n"
	for _, tt := range []struct{ edges, notes string }{
		{"A -->|+| B\nB -->|-| A", "A --> B: +\nB --> A: -"},
		{"A[on-error]\nA -->|on error| B\nB -->|abort| A", "on-error --> B: on error\nB --> on-error: abort"},
	} {
		got := drawnASCII(t, "mermaid", branch+tt.edges, 80)
		if !strings.HasSuffix(got, "\n\n"+tt.notes) {
			t.Errorf("expected both notes despite matching strokes or captions:\n%s", got)
		}
	}
}

func TestPlantUMLNamesAcrossRegions(t *testing.T) {
	const inner = "@startuml\nstate Active {\nX --> A\nX --> B\nA : Task\nB : Task\n"
	const first = "Idle --> A\nnote on link: first\n"
	const last = "\nnote on link: second\n@enduml"
	for _, tt := range []struct{ src, first, second string }{
		{inner + "A --> B : retry\nB --> A : abort\n}\nOther : Task (A)\n" + first + "Idle --> Other" + last, "Task (A) #2", "Task (A)"},
		{inner + "}\n" + first + "Idle --> B" + last, "Task (A)", "Task (B)"},
	} {
		for _, render := range []func(*testing.T, string, string, int) string{drawn, drawnASCII} {
			got := render(t, "plantuml", tt.src, 80)
			notes := "Idle --> " + tt.first + ": first\nIdle --> " + tt.second + ": second"
			if !strings.Contains(got, notes) || !strings.Contains(got, tt.first+" ") || !strings.Contains(got, tt.second+" ") {
				t.Errorf("expected distinct names in both boxes and notes:\n%s", got)
			}
		}
	}
}

func TestFlowchartLabelsMatchingLinkEnds(t *testing.T) {
	for _, tt := range []struct{ op, unicode, ascii string }{
		{"--x", "✕", "x"},
		{"--o", "●", "o"},
	} {
		for _, ascii := range []bool{false, true} {
			render, label := drawn, tt.unicode
			if ascii {
				render, label = drawnASCII, tt.ascii
			}
			src := "flowchart TD\nX --> A & B\nA -->|" + label + "| B\nB -->|abort| A\nA " + tt.op + " C"
			got := render(t, "mermaid", src, 80)
			chart, notes, _ := strings.Cut(got, "\n\n")
			if strings.Count(chart, label) != 1 || notes != "A --> B: "+label+"\nB --> A: abort" {
				t.Errorf("link end %s mistaken for label:\n%s", tt.op, got)
			}
		}
	}
}

func TestPlantUMLNotesDistinguishAnonymousStates(t *testing.T) {
	for _, tt := range []struct{ body, unicode, ascii string }{
		{"state Failed <<end>>\nRunning --> [*]\nRunning --> Failed", "◉", "(*)"},
		{"state Failed <<start>>\nstate Active {\n[*] --> Running\n}", "●", "*"},
	} {
		src := "@startuml\n" + tt.body + "\nnote right of Failed: timeout\n@enduml"
		for _, tc := range []struct{ got, symbol string }{
			{drawn(t, "plantuml", src, 80), tt.unicode},
			{drawnASCII(t, "plantuml", src, 80), tt.ascii},
		} {
			name := tc.symbol + " (Failed)"
			if strings.Count(tc.got, tc.symbol) != 3 || strings.Count(tc.got, name) != 2 || !strings.Contains(tc.got, "\n\n"+name+": timeout") {
				t.Errorf("expected a distinct name in the box and note:\n%s", tc.got)
			}
		}
	}

	// A description after the stereotype already distinguishes this box.
	const desc = "@startuml\nstate Failed <<end>>\nFailed : details\nRunning --> [*]\nRunning --> Failed\nnote right of Failed: timeout\n@enduml"
	for _, tc := range []struct{ got, symbol string }{
		{drawn(t, "plantuml", desc, 80), "◉"},
		{drawnASCII(t, "plantuml", desc, 80), "(*)"},
	} {
		if strings.Count(tc.got, "details") != 2 || !strings.HasSuffix(tc.got, "\n\n"+tc.symbol+" details: timeout") {
			t.Errorf("lost a distinct description:\n%s", tc.got)
		}
	}
}

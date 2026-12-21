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

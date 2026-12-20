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
		for _, want := range []string{"All done ├◄──►┤ Error", "All done --> Error:\n  keep", "Error --> All done:\n  drop"} {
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
				check(drawn(t, tt.lang, tt.src, w), "│   Done  ├◄───────►┤ Error │")
				check(drawnASCII(t, tt.lang, tt.src, w), "|   Done  |<------->| Error |")
			}
		})
	}
}

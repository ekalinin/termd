package diagram

import (
	"strings"
	"testing"
)

func TestPlantumlSequenceStatements(t *testing.T) {
	const prefix = "actor \"Alice Smith\" as Alice\nAlice -> Bob: hi\n"
	const want = "sequenceDiagram\nactor Alice as Alice Smith\nparticipant Bob\nAlice->>Bob: hi\n"
	tests := []struct{ name, block, note string }{
		{"class in note", "note right of Bob\n  class User\nend note", "note right of Bob: class User\n"},
		{"state in note", "note left\nstate changed\nend note", "note left of Alice: state changed\n"},
		{"message in note", "note over Bob\nA -> B\nend note", "note over Bob: A -> B\n"},
		{"inline note", "note right of Bob: A -> B", "note right of Bob: A -> B\n"},
		{"declaration in note", "hnote right\nparticipant Carol\nend hnote", "note right of Bob: participant Carol\n"},
		{"directive in note", "rnote across\ntitle Draft\nend rnote", "note over Alice,Bob: title Draft\n"},
		{"comment", "/'\nclass User\nA -> B\n'/", ""},
		{"header", "header\nstate changed\nendheader", ""},
		{"footer", "footer\nclass User\nend footer", ""},
		{"legend", "legend left\n[*] --> A\nend legend", ""},
		{"skinparam", "skinparam participant {\nclass User\n}", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := prefix + tt.block + "\nBob -> Alice: ok"
			typ, statements := readPlantUML(src)
			if typ != "sequence" {
				t.Errorf("type = %q, want sequence", typ)
			}
			got, err := translateSequence(statements)
			if err != nil {
				t.Fatal(err)
			}
			if expected := want + tt.note + "Bob->>Alice: ok\n"; got != expected {
				t.Errorf("got\n%swant\n%s", got, expected)
			}
		})
	}
}

func TestPlantumlStateStatements(t *testing.T) {
	const src = `/'
@startmindmap
'/
@startuml
note top of A
  class User
end note
[*] --> A
note on link
  A -> B
end note
@enduml`
	typ, statements := readPlantUML(src)
	if typ != "state" {
		t.Fatalf("type = %q, want state", typ)
	}
	d, err := parsePlantState(statements)
	if err != nil {
		t.Fatal(err)
	}
	if len(d.transitions) != 1 || len(d.notes) != 2 || d.notes[0].text != "class User" || d.notes[1].text != "A -> B" {
		t.Errorf("transitions %d, notes %+v", len(d.transitions), d.notes)
	}
}

func TestPlantumlNoteParticipants(t *testing.T) {
	const src = `@startuml
Alice -> Bob: hello
note right of Bob
  A -> B
end note
@enduml`
	const want = `┌───────┐     ┌─────┐
│ Alice │     │ Bob │
└───┬───┘     └──┬──┘
    │            │
    │ hello      │
    ├───────────►│
    │            │
    │            │ ┌────────┐
    │            │ │ A -> B │
    │            │ └────────┘
    │            │`
	if got := drawn(t, "plantuml", src, 80); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

func TestPlantumlStatementLineNumbers(t *testing.T) {
	tests := []struct{ body, reason string }{
		{"A -> B\nnote right of B\n  class User\nend note\n\n[-> A", "sequence - unsupported line 7"},
		{"[*] --> A\nlegend\n  class User\nendlegend\n\n}", "state - unsupported line 7"},
		{"A -> B\n\nnote over A\n  state X", "sequence - unsupported line 4"},
		{"[*] --> A\n\nnote bottom of A\n  class User", "state - unclosed block on line 4"},
	}
	for _, tt := range tests {
		src := "@startuml\n" + tt.body + "\n@enduml"
		res := Render("plantuml", src, 80)
		if !res.Fallback || !strings.Contains(res.Lines[0].String(), "plantuml - "+tt.reason) {
			t.Errorf("want %q, got\n%s", tt.reason, lines(res))
			continue
		}
		original := strings.Split(src, "\n")
		if len(res.Lines) != len(original)+2 {
			t.Errorf("wrong number of lines in frame:\n%s", lines(res))
			continue
		}
		for i, line := range original {
			if got := res.Lines[i+1].String(); !strings.HasPrefix(got, "│ "+line+" ") {
				t.Errorf("line %d in frame = %q, want %q", i+1, got, line)
			}
		}
	}
}

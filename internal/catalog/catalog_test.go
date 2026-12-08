package catalog

import (
	"strings"
	"testing"
)

// Every practice language must be complete: nine voices with the default
// first, a language pack, topics, role-plays and two working exams.
func TestEveryLanguageIsComplete(t *testing.T) {
	if len(Languages) != 5 {
		t.Fatalf("want 5 practice languages, got %d", len(Languages))
	}
	for _, l := range Languages {
		vs := Voices[l]
		if len(vs) != 9 || !vs[0].Recommended {
			t.Errorf("%s: want 9 voices with the recommended one first", l)
		}
		ids := map[string]bool{}
		for i, v := range vs {
			if ids[v.ID] || v.Name == "" || (v.Gender != "f" && v.Gender != "m") || v.Desc.EN == "" || v.Desc.DE == "" {
				t.Errorf("%s voice %d (%s) incomplete or duplicated", l, i, v.ID)
			}
			if i > 0 && v.Recommended {
				t.Errorf("%s: only the first voice may be recommended", l)
			}
			ids[v.ID] = true
		}
		p, ok := Packs[l]
		if !ok || p.Preview == nil || p.Greeting == nil || p.Address == nil || len(p.Registers) == 0 {
			t.Fatalf("%s: incomplete language pack", l)
		}
		if PreviewText(l, vs[0]) == "" {
			t.Errorf("%s: empty preview", l)
		}
		for _, r := range p.Registers {
			if GreetingText(GreetingKey{l, r}, vs[0]) == "" {
				t.Errorf("%s: empty greeting for register %q", l, r)
			}
		}
		if len(Topics[l]) < 6 || len(Scenarios[l]) < 5 {
			t.Errorf("%s: want at least 6 topics and 5 role-plays", l)
		}
		for _, sc := range Scenarios[l] {
			if sc.Title.EN == "" || sc.Title.DE == "" || sc.Task.EN == "" || sc.Task.DE == "" || sc.Role == "" || sc.Setting == "" || sc.Goal == "" {
				t.Errorf("%s scenario %s incomplete", l, sc.ID)
			}
		}
		if len(ExamIDs[l]) != 2 {
			t.Errorf("%s: want two exams", l)
		}
		for _, id := range ExamIDs[l] {
			for seed := -2; seed < 8; seed++ {
				e, ok := BuildExam(id, seed)
				if !ok || len(e.Phases) < 3 || e.Title.EN == "" {
					t.Fatalf("%s: exam %s does not build", l, id)
				}
				for i, ph := range e.Phases {
					if ph.Seconds <= 0 || ph.Card == "" || ph.Title.EN == "" || ph.Title.DE == "" {
						t.Errorf("%s %s phase %d incomplete", l, id, i)
					}
					if ph.Kind == PhasePrep && (i+1 >= len(e.Phases) || e.Phases[i+1].Kind != PhaseMonologue) {
						t.Errorf("%s %s: prep must be followed by a monologue", l, id)
					}
				}
			}
		}
	}
}

// The discussion parts of every exam use the conversation model; the other
// parts use the cheaper exam model. A new exam must be added here, so that
// someone decides which of its parts are discussions.
func TestDiscussionParts(t *testing.T) {
	want := map[string][]string{
		"goethe-b1":         {"teil3"},
		"goethe-b2":         {"teil1-fragen", "teil2"},
		"ielts-academic":    {"part3"},
		"ielts-general":     {"part3"},
		"dele-b1":           {"tarea2"},
		"dele-b2":           {"tarea1-conv"},
		"torfl-1":           nil,
		"torfl-2":           {"task5"},
		"hskk-intermediate": nil,
		"hskk-advanced":     nil,
	}
	seen := 0
	for _, l := range Languages {
		for _, id := range ExamIDs[l] {
			e, ok := BuildExam(id, 3)
			if !ok {
				t.Fatalf("%s: not built", id)
			}
			exp, listed := want[id]
			if !listed {
				t.Errorf("%s: decide which parts are discussions and list them in this test", id)
				continue
			}
			seen++
			var got []string
			for _, ph := range e.Phases {
				if ph.Discussion {
					if ph.Kind != PhaseDialog {
						t.Errorf("%s/%s: only dialogue parts can be discussions", id, ph.ID)
					}
					got = append(got, ph.ID)
				}
			}
			if strings.Join(got, ",") != strings.Join(exp, ",") {
				t.Errorf("%s: discussion parts %v, want %v", id, got, exp)
			}
		}
	}
	if seen != len(want) {
		t.Errorf("checked %d exams, the list has %d", seen, len(want))
	}
}

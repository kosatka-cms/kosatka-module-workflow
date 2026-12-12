package schema

import (
	"strings"
	"testing"

	"entgo.io/ent"
)

// TestStringLengthsInCharacters - a string as long as its column takes is
// valid in any alphabet: the limit is in characters (MaxRuneLen), not in
// bytes (MaxLen), of which a Cyrillic or a Greek letter takes two.
func TestStringLengthsInCharacters(t *testing.T) {
	for _, s := range []ent.Interface{History{}, Lock{}, Node{}, NodeState{}, User{}, UserSettings{}, WorkflowSettings{}, WorkflowState{}, WorkflowTransition{}} {
		for _, f := range s.Fields() {
			d := f.Descriptor()
			if d.Info.Type.String() != "string" || d.Size == 0 {
				continue
			}
			for _, v := range d.Validators {
				if valid, ok := v.(func(string) error); ok {
					if err := valid(strings.Repeat("я", d.Size)); err != nil {
						t.Errorf("%T.%s: %d characters: %v", s, d.Name, d.Size, err)
					}
				}
			}
		}
	}
}

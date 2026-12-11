package store

import (
	"encoding/json"
	"strings"
	"testing"
)

// A new game has no moves yet. Its JSON must say "moves":[] (the frontend calls
// .length/.at on it), never "moves":null.
func TestCloneKeepsEmptyMovesAsEmptyArray(t *testing.T) {
	g := &Game{Players: []Player{}, Moves: []MoveRecord{}}
	b, err := json.Marshal(g.Clone())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), `"moves":[]`) {
		t.Fatalf("empty moves not preserved: %s", b)
	}
}

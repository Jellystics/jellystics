package handler

import (
	"fmt"
	"math/rand"
	"testing"
)

func labelsOf(entries []labelEntry) map[string]string {
	l := newLabeler(entries)
	out := map[string]string{}
	for _, e := range entries {
		out[e.id] = l.label(e.id, e.name)
	}
	return out
}

func requireUnique(t *testing.T, m map[string]string) {
	t.Helper()
	seen := map[string]string{}
	for id, label := range m {
		if other, dup := seen[label]; dup {
			t.Fatalf("ids %q and %q share the label %q", id, other, label)
		}
		seen[label] = id
	}
}

func TestLabeler_UniqueNamesKeepTheirName(t *testing.T) {
	m := labelsOf([]labelEntry{{"a", "Alice"}, {"b", "Bob"}, {"c", ""}})
	if m["a"] != "Alice" || m["b"] != "Bob" || m["c"] != "" {
		t.Errorf("%v", m)
	}
}

func TestLabeler_HomonymsAreSuffixedByIDAndUnique(t *testing.T) {
	m := labelsOf([]labelEntry{{"a1", "Twin"}, {"a2", "Twin"}, {"a3", "Twin"}})
	requireUnique(t, m)
	if m["a1"] != "Twin (a1)" || m["a2"] != "Twin (a2)" {
		t.Errorf("suffix must derive from the id: %v", m)
	}
}

func TestLabeler_RealNamesWinOverGeneratedOnes(t *testing.T) {
	m := labelsOf([]labelEntry{
		{"a1", "Twin"}, {"a2", "Twin"},
		{"r1", "Twin (a1)"}, {"r2", "Twin (a2)"}, {"r3", "Twin (2)"},
		{"x1", "T"}, {"x2", "T"}, {"r4", "T (x1)"}, {"r5", "T (x1) "},
	})
	requireUnique(t, m)
	for id, want := range map[string]string{"r1": "Twin (a1)", "r2": "Twin (a2)", "r3": "Twin (2)", "r4": "T (x1)", "r5": "T (x1) "} {
		if m[id] != want {
			t.Errorf("real entity %s: label %q, want %q", id, m[id], want)
		}
	}
}

func TestLabeler_LongSharedPrefixAndEmptyID(t *testing.T) {
	m := labelsOf([]labelEntry{{"abcdefgh1", "N"}, {"abcdefgh2", "N"}, {"", "N"}, {"r", "N (abcdefgh)"}})
	requireUnique(t, m)
	if m["r"] != "N (abcdefgh)" {
		t.Errorf("real name lost: %v", m)
	}
}

// Whatever the order of the entries, the labels are the same.
func TestLabeler_OrderIndependent(t *testing.T) {
	var base []labelEntry
	for i := 0; i < 30; i++ {
		base = append(base, labelEntry{fmt.Sprintf("id%02d", i), []string{"A", "B", "A (id03)", "C"}[i%4]})
	}
	ref := labelsOf(base)
	requireUnique(t, ref)
	rng := rand.New(rand.NewSource(1))
	for n := 0; n < 50; n++ {
		sh := append([]labelEntry(nil), base...)
		rng.Shuffle(len(sh), func(i, j int) { sh[i], sh[j] = sh[j], sh[i] })
		got := labelsOf(sh)
		for id, v := range ref {
			if got[id] != v {
				t.Fatalf("shuffle %d: %s got %q want %q", n, id, got[id], v)
			}
		}
	}
}

// An id that appears after the roster was built still gets a unique label.
func TestLabeler_UnknownIDGetsUniqueLabel(t *testing.T) {
	l := newLabeler([]labelEntry{{"a", "Alice"}})
	x, y := l.label("late1", "Alice"), l.label("late2", "Alice")
	if x == "Alice" || y == "Alice" || x == y {
		t.Errorf("late labels %q %q must be unique and distinct from Alice", x, y)
	}
	if l.label("late1", "Alice") != x {
		t.Errorf("label of an id must be memoized")
	}
}

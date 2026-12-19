package textutil

import (
	"encoding/json"
	"strings"
	"testing"
	"unicode/utf8"

	"gorm.io/datatypes"
)

func TestClean(t *testing.T) {
	cases := []struct{ name, in, want string }{
		{"clean ascii", "Movie", "Movie"},
		{"clean unicode", "Amélie 日本語 🎬", "Amélie 日本語 🎬"},
		{"empty", "", ""},
		{"nul middle", "Bad\x00Name", "BadName"},
		{"nul edges", "\x00a\x00", "a"},
		{"only nuls", "\x00\x00\x00", ""},
		{"truncated utf8", "caf\xc3", "caf\uFFFD"},
		{"lone continuation", "a\x80b", "a\uFFFDb"},
		{"overlong nul c0 80", "a\xc0\x80b", "a\uFFFDb"},
		{"utf16 surrogate in utf8", "a\xed\xa0\x80b", "a\uFFFDb"},
		{"nul and bad utf8", "x\x00\xffy", "x\uFFFDy"},
	}
	for _, c := range cases {
		got := Clean(c.in)
		if got != c.want {
			t.Errorf("%s: Clean(%q) = %q, want %q", c.name, c.in, got, c.want)
		}
		if !utf8.ValidString(got) || strings.ContainsRune(got, 0) {
			t.Errorf("%s: result still unsafe: %q", c.name, got)
		}
	}
}

func TestCleanJSON(t *testing.T) {
	cases := []struct{ name, in, want string }{
		{"clean", `[{"a":"b"}]`, `[{"a":"b"}]`},
		{"escaped nul", `{"Language":"fr\u0000a"}`, `{"Language":"fra"}`},
		{"escaped nul in key", `{"k\u0000":1}`, `{"k":1}`},
		{"several", `["\u0000","x\u0000y","\u0000\u0000"]`, `["","xy",""]`},
		{"escaped backslash then u0000 is literal text", `{"p":"C:\\u0000"}`, `{"p":"C:\\u0000"}`},
		{"escaped backslash, then real nul escape", `{"p":"\\\u0000"}`, `{"p":"\\"}`},
		{"other unicode escapes untouched", `{"p":"\u00e9\u0001"}`, `{"p":"\u00e9\u0001"}`},
		{"raw nul byte", "{\"p\":\"a\x00b\"}", `{"p":"ab"}`},
		{"broken utf8", "{\"p\":\"a\xffb\"}", "{\"p\":\"a\uFFFDb\"}"},
	}
	for _, c := range cases {
		got := string(CleanJSON([]byte(c.in)))
		if got != c.want {
			t.Errorf("%s: CleanJSON(%q) = %q, want %q", c.name, c.in, got, c.want)
		}
		if !json.Valid([]byte(got)) {
			t.Errorf("%s: result is not valid JSON: %q", c.name, got)
		}
	}
	if CleanJSON(nil) != nil || len(CleanJSON([]byte{})) != 0 {
		t.Error("empty input must stay empty")
	}
}

type inner struct {
	Label string
	Tags  []string
}

type sample struct {
	Name     string
	Ptr      *string
	NilPtr   *string
	Num      int
	Raw      datatypes.JSON
	Nested   inner
	NestedP  *inner
	Many     []inner
	NilSlice []string
	private  string //nolint:unused
}

func TestSanitizeStruct(t *testing.T) {
	p := "ptr\x00val"
	s := sample{
		Name:    "a\x00b",
		Ptr:     &p,
		Num:     7,
		Raw:     datatypes.JSON(`[{"Language":"en\u0000g"}]`),
		Nested:  inner{Label: "l\xffx", Tags: []string{"t\x00", "ok"}},
		NestedP: &inner{Label: "\x00z"},
		Many:    []inner{{Label: "m\x00"}, {Label: "n"}},
	}
	Sanitize(&s)
	if s.Name != "ab" || *s.Ptr != "ptrval" || s.NilPtr != nil || s.Num != 7 {
		t.Errorf("scalars: %+v", s)
	}
	if string(s.Raw) != `[{"Language":"eng"}]` {
		t.Errorf("json: %s", s.Raw)
	}
	if s.Nested.Label != "l\uFFFDx" || s.Nested.Tags[0] != "t" || s.Nested.Tags[1] != "ok" {
		t.Errorf("nested: %+v", s.Nested)
	}
	if s.NestedP.Label != "z" || s.Many[0].Label != "m" || s.Many[1].Label != "n" {
		t.Errorf("nested ptr / slice: %+v %+v", s.NestedP, s.Many)
	}
	Sanitize(nil)
	Sanitize((*sample)(nil))
	Sanitize(sample{}) // not a pointer: ignored, must not panic
}

// Cleaning is idempotent and never allocates a new string for clean input.
func TestSanitizeIdempotent(t *testing.T) {
	s := sample{Name: "x\x00y", Raw: datatypes.JSON(`{"a":"\u0000"}`)}
	Sanitize(&s)
	first := s
	Sanitize(&s)
	if s.Name != first.Name || string(s.Raw) != string(first.Raw) {
		t.Fatal("second pass changed the result")
	}
}

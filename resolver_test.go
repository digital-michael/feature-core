package featurecore

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

type expectState struct {
	On     bool   `json:"on"`
	Rule   string `json:"rule"`
	Source string `json:"source"`
	Name   string `json:"name"`
	Tie    bool   `json:"tie"`
}

type resolveCase struct {
	Name      string                 `json:"name"`
	Namespace string                 `json:"namespace"`
	Declare   []Feature              `json:"declare"`
	Inputs    Inputs                 `json:"inputs"`
	Expect    map[string]expectState `json:"expect"`
	Problems  []Problem              `json:"problems"`
}

func loadJSON(t *testing.T, name string, into any) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, into); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
}

// The shared table: the same file is the specification for a port in another language.
func TestResolveFixture(t *testing.T) {
	var fx struct {
		Cases []resolveCase `json:"cases"`
	}
	loadJSON(t, "resolve.json", &fx)
	if len(fx.Cases) < 20 {
		t.Fatalf("fixture has %d cases; it should hold every rule and failure", len(fx.Cases))
	}
	for _, c := range fx.Cases {
		t.Run(c.Name, func(t *testing.T) {
			r, err := New(c.Namespace, c.Declare)
			if err != nil {
				t.Fatal(err)
			}
			got := r.Resolve(c.Inputs)
			if len(got.States) != len(c.Expect) {
				t.Fatalf("%d states, fixture expects %d", len(got.States), len(c.Expect))
			}
			for _, s := range got.States {
				want, ok := c.Expect[s.ID]
				if !ok {
					t.Errorf("%s: not in the fixture", s.ID)
					continue
				}
				have := expectState{s.On, s.Decision.Rule, s.Decision.Source, s.Decision.Name, s.Decision.Tie}
				if have != want {
					t.Errorf("%s: got %+v, want %+v", s.ID, have, want)
				}
				if s.On != got.On(s.ID) {
					t.Errorf("%s: On disagrees with the state", s.ID)
				}
			}
			var gp []Problem
			for _, p := range got.Problems {
				gp = append(gp, Problem{Kind: p.Kind, Source: p.Source, Name: p.Name, Code: p.Code, Arg: p.Arg})
			}
			var wp []Problem
			for _, p := range c.Problems {
				wp = append(wp, Problem{Kind: p.Kind, Source: p.Source, Name: p.Name, Code: p.Code, Arg: p.Arg})
			}
			if !reflect.DeepEqual(gp, wp) {
				t.Errorf("problems %+v, want %+v", gp, wp)
			}
		})
	}
}

func TestResolveIsDeterministicAndInputIsUntouched(t *testing.T) {
	r, _ := New("", []Feature{{ID: "b.x", Maturity: Stable}, {ID: "a.x", Maturity: Stable}, {ID: "a.y", Maturity: OptIn}})
	in := Inputs{Choices: []Choice{{Source: "p", Entries: map[string]bool{"a.*": true, "b.x": false, "zz": true, "yy": true}}}}
	first := r.Resolve(in)
	for i := 0; i < 20; i++ {
		if got := r.Resolve(in); !reflect.DeepEqual(got, first) {
			t.Fatalf("run %d differs: %+v vs %+v", i, got, first)
		}
	}
	if first.States[0].ID != "a.x" || first.States[2].ID != "b.x" {
		t.Errorf("states are not in id order: %+v", first.States)
	}
	if len(in.Choices[0].Entries) != 4 {
		t.Error("the inputs were changed")
	}
}

func TestStateLookup(t *testing.T) {
	r, _ := New("", []Feature{{ID: "a", Maturity: Stable, Since: "1.2"}, {ID: "c", Maturity: Stable}})
	res := r.Resolve(Inputs{Choices: []Choice{{Source: "p", Entries: map[string]bool{"a": true}}}})
	if s, ok := res.State("a"); !ok || !s.On || s.Since != "1.2" || s.Maturity != Stable {
		t.Errorf("State(a) = %+v, %v", s, ok)
	}
	for _, id := range []string{"b", "", "d"} {
		if _, ok := res.State(id); ok {
			t.Errorf("State(%q) found a feature that is not declared", id)
		}
		if res.On(id) {
			t.Errorf("On(%q) = true for an undeclared id", id)
		}
	}
}

func TestNewRefusesBadDeclarations(t *testing.T) {
	cases := []struct {
		name string
		ns   string
		fs   []Feature
	}{
		{"upper case id", "", []Feature{{ID: "Mcp.ledger", Maturity: Stable}}},
		{"empty id", "", []Feature{{ID: "", Maturity: Stable}}},
		{"empty part", "", []Feature{{ID: "a..b", Maturity: Stable}}},
		{"star in an id", "", []Feature{{ID: "a.*", Maturity: Stable}}},
		{"part starting with a dash", "", []Feature{{ID: "a.-b", Maturity: Stable}}},
		{"unknown maturity", "", []Feature{{ID: "a", Maturity: "beta"}}},
		{"no maturity", "", []Feature{{ID: "a"}}},
		{"repeated id", "", []Feature{{ID: "a", Maturity: Stable}, {ID: "a", Maturity: Preview}}},
		{"bad namespace", "Acme Co", []Feature{{ID: "a", Maturity: Stable}}},
	}
	for _, c := range cases {
		if _, err := New(c.ns, c.fs); err == nil {
			t.Errorf("%s: no error", c.name)
		}
	}
	if _, err := New("acme-co", []Feature{{ID: "a-b_c.d9", Maturity: Preview}}); err != nil {
		t.Errorf("a valid declaration was refused: %v", err)
	}
}

func TestPatternMatching(t *testing.T) {
	cases := []struct {
		pat, id string
		match   bool
		lits    int
	}{
		{"*", "a", true, 0},
		{"*", "a.b.c", true, 0},
		{"a.b", "a.b", true, 2},
		{"a.b", "a.b.c", false, 2},
		{"a.*", "a", false, 1},
		{"a.*", "a.b", true, 1},
		{"a.*", "a.b.c.d", true, 1},
		{"a.*", "b.c", false, 1},
		{"a.*.c", "a.x.c", true, 2},
		{"a.*.c", "a.x.y.c", false, 2},
		{"a.*.c", "a.c", false, 2},
		{"*.c", "a.c", true, 1}, // a star that is not last is one part
		{"*.c", "a.b.c", false, 1},
		{"a.*.*", "a.x.y", true, 1},
		{"a.*.*", "a.x", false, 1},
	}
	for _, c := range cases {
		p, err := parsePattern(c.pat)
		if err != nil {
			t.Fatalf("%s: %v", c.pat, err)
		}
		if got := p.matches(c.id); got != c.match {
			t.Errorf("%q matches %q = %v, want %v", c.pat, c.id, got, c.match)
		}
		if got := p.literals(); got != c.lits {
			t.Errorf("%q literals = %d, want %d", c.pat, got, c.lits)
		}
	}
	for _, bad := range []string{"", "a..b", "a.", ".a", "A", "a.b*", "a.**", "a b", "-a"} {
		if _, err := parsePattern(bad); err == nil {
			t.Errorf("parsePattern(%q) was accepted", bad)
		}
	}
}

func TestParseSwitch(t *testing.T) {
	for in, want := range map[string]bool{"on": true, "ON": true, "true": true, "1": true, " True ": true, "off": false, "Off": false, "false": false, "0": false} {
		if on, ok := ParseSwitch(in); !ok || on != want {
			t.Errorf("ParseSwitch(%q) = %v, %v", in, on, ok)
		}
	}
	for _, in := range []string{"", "yes", "no", "2", "maybe"} {
		if on, ok := ParseSwitch(in); ok || on {
			t.Errorf("ParseSwitch(%q) = %v, %v, want not ok", in, on, ok)
		}
	}
}

func TestMaturityValues(t *testing.T) {
	for m, exact := range map[Maturity]bool{Stable: false, Preview: false, InDevelopment: true, OptIn: true} {
		if !m.valid() || m.needsExactName() != exact {
			t.Errorf("%s: valid=%v needsExactName=%v", m, m.valid(), m.needsExactName())
		}
	}
	if Maturity("").valid() || Maturity("beta").valid() {
		t.Error("an unknown maturity is valid")
	}
}

func TestProblemsAreSorted(t *testing.T) {
	r, _ := New("", []Feature{{ID: "a", Maturity: Stable}})
	res := r.Resolve(Inputs{Choices: []Choice{{Source: "z", Entries: map[string]bool{"q": true, "b": true}}, {Source: "a", Entries: map[string]bool{"m": true}}}})
	var order []string
	for _, p := range res.Problems {
		order = append(order, p.Source+":"+p.Name)
	}
	if got := strings.Join(order, " "); got != "a:m z:b z:q" {
		t.Errorf("problems order = %q", got)
	}
}

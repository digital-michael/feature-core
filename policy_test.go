package featurecore

import (
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
)

type policyCase struct {
	Name     string          `json:"name"`
	Text     string          `json:"text"`
	Refused  bool            `json:"refused"`
	Entries  map[string]bool `json:"entries"`
	Problems []struct {
		Kind string `json:"kind"`
		Name string `json:"name"`
		Code string `json:"code"`
		Arg  string `json:"arg"`
	} `json:"problems"`
}

func TestPolicyFixture(t *testing.T) {
	var fx struct {
		Cases []policyCase `json:"cases"`
	}
	loadJSON(t, "policy.json", &fx)
	if len(fx.Cases) < 15 {
		t.Fatalf("fixture has %d cases", len(fx.Cases))
	}
	for _, c := range fx.Cases {
		t.Run(c.Name, func(t *testing.T) {
			p, problems := ParsePolicy("policy.json", []byte(c.Text))
			if p.Refused != c.Refused {
				t.Errorf("refused = %v, want %v", p.Refused, c.Refused)
			}
			if !reflect.DeepEqual(p.Entries, c.Entries) {
				t.Errorf("entries %v, want %v", p.Entries, c.Entries)
			}
			if len(problems) != len(c.Problems) {
				t.Fatalf("problems %+v, want %+v", problems, c.Problems)
			}
			for i, w := range c.Problems {
				if problems[i].Kind != w.Kind || problems[i].Name != w.Name || problems[i].Code != w.Code || problems[i].Arg != w.Arg || problems[i].Source != "policy.json" {
					t.Errorf("problem %d = %+v, want %+v", i, problems[i], w)
				}
			}
			if !p.Present {
				t.Error("parsed data is a present file")
			}
		})
	}
}

// A refused file counts as everything off, even beside a default of on.
func TestRefusedPolicyFailsClosed(t *testing.T) {
	r, _ := New("", []Feature{{ID: "a", Maturity: Stable}})
	for _, text := range []string{`{"schema":2,"features":{"a":true}}`, `nope`, `{"features":{"a":true}}`} {
		p, _ := ParsePolicy("p", []byte(text))
		res := r.Resolve(Inputs{Choices: []Choice{p.Choice()}, Default: Default{On: true, Source: "env"}})
		if res.On("a") {
			t.Errorf("%q left a feature on", text)
		}
		if s, _ := res.State("a"); s.Decision.Source != "p" {
			t.Errorf("%q: the explanation should name the policy: %+v", text, s.Decision)
		}
	}
	ok, _ := ParsePolicy("p", []byte(`{"schema":1,"features":{"a":true}}`))
	if c := ok.Choice(); !c.Entries["a"] || c.Source != "p" {
		t.Errorf("a good policy's choice = %+v", c)
	}
}

func TestReadPolicyFromFile(t *testing.T) {
	dir := t.TempDir()

	// Missing: a normal state, no problem, nothing named.
	p, problems := ReadPolicy(filepath.Join(dir, "none.json"))
	if p.Present || p.Refused || len(p.Entries) != 0 || len(problems) != 0 {
		t.Errorf("missing file: %+v %+v", p, problems)
	}

	// Present and good.
	good := filepath.Join(dir, "features.json")
	if err := os.WriteFile(good, []byte(`{"schema":1,"features":{"a":true}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	p, problems = ReadPolicy(good)
	if !p.Present || p.Refused || !p.Entries["a"] || p.Source != good || len(problems) != 0 {
		t.Errorf("good file: %+v %+v", p, problems)
	}

	// Present but unreadable (a folder where a file should be): refused. A permission test would not bind a root user.
	bad := filepath.Join(dir, "folder.json")
	if err := os.Mkdir(bad, 0o700); err != nil {
		t.Fatal(err)
	}
	p, problems = ReadPolicy(bad)
	if !p.Refused || !p.Present || len(problems) != 1 || problems[0].Kind != ProblemUnreadable {
		t.Errorf("unreadable file: %+v %+v", p, problems)
	}
	if runtime.GOOS == "windows" {
		return
	}
	locked := filepath.Join(dir, "locked.json")
	if err := os.WriteFile(locked, []byte(`{}`), 0o000); err != nil {
		t.Fatal(err)
	}
	if os.Geteuid() != 0 {
		if p, problems = ReadPolicy(locked); !p.Refused || problems[0].Kind != ProblemUnreadable {
			t.Errorf("file with no read permission: %+v %+v", p, problems)
		}
	}
}

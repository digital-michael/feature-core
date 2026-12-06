package featurecore

import (
	"fmt"
	"sort"
)

// Maturity says how ready a feature is, and so what may turn it on.
type Maturity string

const (
	// Stable and Preview may be turned on by a pattern or by the default.
	Stable  Maturity = "stable"
	Preview Maturity = "preview"
	// InDevelopment and OptIn are turned on only by an exact name.
	InDevelopment Maturity = "in-development"
	OptIn         Maturity = "opt-in"
)

func (m Maturity) valid() bool {
	switch m {
	case Stable, Preview, InDevelopment, OptIn:
		return true
	}
	return false
}

// needsExactName reports whether only an exact name may turn the feature on.
func (m Maturity) needsExactName() bool { return m == InDevelopment || m == OptIn }

// Feature is one declared capability.
type Feature struct {
	ID       string   `json:"id"`
	Maturity Maturity `json:"maturity"`
	Since    string   `json:"since,omitempty"` // the component version it first appeared in; shown, never used to decide
}

// CeilingKind says how a ceiling's names are read.
type CeilingKind string

const (
	// Deny turns off every feature a name covers.
	Deny CeilingKind = "deny"
	// Allow turns off every feature no name covers.
	Allow CeilingKind = "allow"
)

// Ceiling is an input that can only lower: an entitlement, a deployment limit, a level.
type Ceiling struct {
	Source string      `json:"source"`
	Kind   CeilingKind `json:"kind"`
	Names  []string    `json:"names"`
}

// Choice is an input that names features: a policy file, a deployment switch. Entries map a name or pattern to on (true) or off.
type Choice struct {
	Source  string          `json:"source"`
	Entries map[string]bool `json:"entries"`
}

// Default is the state of a feature no choice names. The zero value is off with no source.
type Default struct {
	On     bool   `json:"on"`
	Source string `json:"source,omitempty"`
}

// Inputs is everything the resolver is given.
type Inputs struct {
	Ceilings []Ceiling `json:"ceilings,omitempty"`
	Choices  []Choice  `json:"choices,omitempty"`
	Default  Default   `json:"default"`
}

// The rule that decided a feature.
const (
	RuleCeiling = "ceiling" // a ceiling turned it off
	RuleExact   = "exact"   // a choice named it exactly
	RulePattern = "pattern" // a choice named it through a pattern
	RuleDefault = "default" // no choice named it; the default decided
	RuleLimited = "limited" // a pattern or the default would turn it on, but its maturity needs an exact name
)

// Decision is why a feature has its state.
type Decision struct {
	Rule   string `json:"rule"`
	Source string `json:"source,omitempty"` // the ceiling, choice or default that decided
	Name   string `json:"name,omitempty"`   // the entry that decided, as written
	Tie    bool   `json:"tie,omitempty"`    // equally specific entries disagreed, so the answer is off
}

// State is the answer for one feature.
type State struct {
	ID       string   `json:"id"`
	On       bool     `json:"on"`
	Maturity Maturity `json:"maturity"`
	Since    string   `json:"since,omitempty"`
	Decision Decision `json:"decision"`
}

// The kinds of problem a resolution reports.
const (
	ProblemUnknownName   = "unknown-name"   // a name that matches no declared feature
	ProblemMalformedName = "malformed-name" // a name that is not a valid id or pattern
	ProblemBadValue      = "bad-value"      // a policy entry whose value is not true or false
	ProblemDuplicate     = "duplicate"      // a name written twice in one policy file
	ProblemUnknownKey    = "unknown-key"    // a policy file key this package does not know
	ProblemNewerSchema   = "newer-schema"   // a policy file written for a later schema; refused
	ProblemBadSchema     = "bad-schema"     // a policy file with no usable schema number; refused
	ProblemBadFile       = "bad-file"       // a policy file that is not valid JSON of the right shape; refused
	ProblemUnreadable    = "unreadable"     // a policy file that exists but cannot be read; refused
)

// The reasons a Problem carries in Code. A kind says what sort of thing is wrong; a code says which, precisely enough to translate.
const (
	CodeNamespaceInvalid = "namespace-invalid" // a qualified name whose namespace is malformed
	CodeNameInvalid      = "name-invalid"      // a name whose parts are not lower case letters, digits, '-' and '_' (or a whole-part '*')
	CodeNoSuchFeature    = "no-such-feature"   // a name that matches no declared feature
	CodeCeilingKind      = "ceiling-kind"      // a ceiling that is neither deny nor allow; Arg is what it said
	CodeNotObject        = "not-object"        // the policy file is not a JSON object
	CodeNotJSON          = "not-json"          // the policy file is not valid JSON
	CodeTrailing         = "trailing"          // more after the JSON object
	CodeSchemaBad        = "schema-bad"        // the schema is not a whole number of 1 or more
	CodeSchemaMissing    = "schema-missing"    // the schema number is absent
	CodeSchemaNewer      = "schema-newer"      // the schema is newer than this reader; Arg is the file's number
	CodeFeaturesNotMap   = "features-not-map"  // "features" is not an object of names to true or false
	CodeFeaturesMissing  = "features-missing"  // no "features" object, so the file names nothing
	CodeIgnoredKey       = "ignored-key"       // a key the reader does not know, ignored
	CodeWrittenTwice     = "written-twice"     // a name written more than once; off
	CodeNotBool          = "not-bool"          // a value that is not true or false; skipped
	CodeUnreadable       = "unreadable"        // the file could not be read; Arg is the system's reason
)

// Problem is something wrong in an input. A problem never turns a feature on.
type Problem struct {
	Kind   string `json:"kind"`
	Source string `json:"source,omitempty"`
	Name   string `json:"name,omitempty"`
	Detail string `json:"detail,omitempty"` // English, for a log or a person with no translation
	// Code names the reason and Arg carries the one value it may need, so a consumer can word it in its own language. The codes are
	// part of the contract and shared by every implementation (testdata/*.json); Detail is the same reason in English.
	Code string `json:"code,omitempty"`
	Arg  string `json:"arg,omitempty"`
}

// Resolution is the answer for every declared feature, in id order, and the problems found in the inputs.
type Resolution struct {
	States   []State   `json:"states"`
	Problems []Problem `json:"problems"`
}

// State returns the state of one feature, and false when the id is not declared.
func (r Resolution) State(id string) (State, bool) {
	i := sort.Search(len(r.States), func(i int) bool { return r.States[i].ID >= id })
	if i < len(r.States) && r.States[i].ID == id {
		return r.States[i], true
	}
	return State{}, false
}

// On reports whether a feature is on. An undeclared id is off.
func (r Resolution) On(id string) bool {
	s, ok := r.State(id)
	return ok && s.On
}

// Resolver holds the declared features of one provider.
type Resolver struct {
	namespace string
	features  []Feature // sorted by id
}

// New declares the features of one provider. The namespace may be empty. A malformed id, an unknown maturity or a repeated id is an
// error: declarations are code, and a mistake there should stop the program rather than start it half-configured.
func New(namespace string, features []Feature) (*Resolver, error) {
	if namespace != "" && !validPart(namespace) {
		return nil, fmt.Errorf("featurecore: %q is not a valid namespace", namespace)
	}
	seen := map[string]bool{}
	fs := make([]Feature, 0, len(features))
	for _, f := range features {
		switch {
		case !ValidID(f.ID):
			return nil, fmt.Errorf("featurecore: %q is not a valid feature id", f.ID)
		case !f.Maturity.valid():
			return nil, fmt.Errorf("featurecore: feature %q has unknown maturity %q", f.ID, f.Maturity)
		case seen[f.ID]:
			return nil, fmt.Errorf("featurecore: feature %q is declared twice", f.ID)
		}
		seen[f.ID] = true
		fs = append(fs, f)
	}
	sort.Slice(fs, func(i, j int) bool { return fs[i].ID < fs[j].ID })
	return &Resolver{namespace: namespace, features: fs}, nil
}

// entry is one usable name from an input.
type entry struct {
	source string
	name   string // as written
	pat    pattern
	on     bool
}

// compile reads the names of one input: it drops names for another namespace, reports and drops malformed names, and reports names
// that match no declared feature.
func (r *Resolver) compile(source, name string, problems *[]Problem) (pattern, bool) {
	ns, bare := splitNamespace(name)
	if ns != "" {
		if !validPart(ns) {
			*problems = append(*problems, Problem{Kind: ProblemMalformedName, Source: source, Name: name, Code: CodeNamespaceInvalid, Detail: "the namespace is not valid"})
			return pattern{}, false
		}
		if ns != r.namespace {
			return pattern{}, false // another provider's name
		}
	}
	p, err := parsePattern(bare)
	if err != nil {
		*problems = append(*problems, Problem{Kind: ProblemMalformedName, Source: source, Name: name, Code: CodeNameInvalid, Detail: err.Error()})
		return pattern{}, false
	}
	for _, f := range r.features {
		if p.matches(f.ID) {
			return p, true
		}
	}
	*problems = append(*problems, Problem{Kind: ProblemUnknownName, Source: source, Name: name, Code: CodeNoSuchFeature, Detail: "matches no declared feature"})
	return p, true // still usable: it matches nothing, so it changes nothing
}

// compiledCeiling is a ceiling with its names parsed.
type compiledCeiling struct {
	source string
	kind   CeilingKind
	pats   []pattern
}

// lowers reports whether the ceiling turns the feature off.
func (c compiledCeiling) lowers(id string) bool {
	covered := false
	for _, p := range c.pats {
		if p.matches(id) {
			covered = true
			break
		}
	}
	if c.kind == Deny {
		return covered
	}
	return !covered
}

// Resolve answers for every declared feature.
func (r *Resolver) Resolve(in Inputs) Resolution {
	var problems []Problem

	var ceilings []compiledCeiling
	for _, c := range in.Ceilings {
		cc := compiledCeiling{source: c.Source, kind: c.Kind}
		if c.Kind != Deny && c.Kind != Allow {
			// Fail closed: a ceiling that cannot be read allows nothing.
			problems = append(problems, Problem{Kind: ProblemBadFile, Source: c.Source, Code: CodeCeilingKind, Arg: string(c.Kind), Detail: fmt.Sprintf("a ceiling is deny or allow, not %q", c.Kind)})
			cc.kind = Allow
		} else {
			for _, n := range c.Names {
				if p, ok := r.compile(c.Source, n, &problems); ok {
					cc.pats = append(cc.pats, p)
				}
			}
		}
		ceilings = append(ceilings, cc)
	}

	var entries []entry
	for _, ch := range in.Choices {
		names := make([]string, 0, len(ch.Entries))
		for n := range ch.Entries {
			names = append(names, n)
		}
		sort.Strings(names)
		for _, n := range names {
			if p, ok := r.compile(ch.Source, n, &problems); ok {
				entries = append(entries, entry{source: ch.Source, name: n, pat: p, on: ch.Entries[n]})
			}
		}
	}

	res := Resolution{States: make([]State, 0, len(r.features)), Problems: []Problem{}}
	for _, f := range r.features {
		on, d := decide(f, ceilings, entries, in.Default)
		res.States = append(res.States, State{ID: f.ID, On: on, Maturity: f.Maturity, Since: f.Since, Decision: d})
	}
	sortProblems(problems)
	if problems != nil {
		res.Problems = problems
	}
	return res
}

// decide applies the rules to one feature.
func decide(f Feature, ceilings []compiledCeiling, entries []entry, def Default) (bool, Decision) {
	for _, c := range ceilings {
		if c.lowers(f.ID) {
			return false, Decision{Rule: RuleCeiling, Source: c.source}
		}
	}

	// The most specific entries that cover the feature.
	best := -1
	var top []entry
	for _, e := range entries {
		if !e.pat.matches(f.ID) {
			continue
		}
		switch n := e.pat.literals(); {
		case n > best:
			best, top = n, []entry{e}
		case n == best:
			top = append(top, e)
		}
	}

	if len(top) == 0 {
		d := Decision{Rule: RuleDefault, Source: def.Source}
		if def.On && f.Maturity.needsExactName() {
			return false, Decision{Rule: RuleLimited, Source: def.Source}
		}
		return def.On, d
	}

	// Equally specific entries that disagree resolve to off: the winner is then the first entry that says off.
	win, tie := top[0], false
	for _, e := range top[1:] {
		if e.on != win.on {
			tie = true
		}
	}
	if tie {
		for _, e := range top {
			if !e.on {
				win = e
				break
			}
		}
	}
	rule := RulePattern
	if win.pat.exact {
		rule = RuleExact
	}
	if win.on && !win.pat.exact && f.Maturity.needsExactName() {
		return false, Decision{Rule: RuleLimited, Source: win.source, Name: win.name}
	}
	return win.on, Decision{Rule: rule, Source: win.source, Name: win.name, Tie: tie}
}

// sortProblems orders problems so the same inputs always give the same report.
func sortProblems(ps []Problem) {
	sort.SliceStable(ps, func(i, j int) bool {
		a, b := ps[i], ps[j]
		if a.Source != b.Source {
			return a.Source < b.Source
		}
		if a.Name != b.Name {
			return a.Name < b.Name
		}
		return a.Kind < b.Kind
	})
}

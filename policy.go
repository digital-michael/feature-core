package featurecore

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strconv"
)

// SchemaVersion is the newest policy-file schema this package reads.
const SchemaVersion = 1

// Policy is a policy file after reading.
type Policy struct {
	Source  string          // the file path, or the name the caller gave the data
	Entries map[string]bool // usable entries
	Refused bool            // the file could not be used; everything it covers is off
	Present bool            // the file exists
}

// Choice turns the policy into an input for Resolve. A refused file becomes "everything off", so a file nobody can trust never leaves
// a feature on.
func (p Policy) Choice() Choice {
	if p.Refused {
		return Choice{Source: p.Source, Entries: map[string]bool{"*": false}}
	}
	return Choice{Source: p.Source, Entries: p.Entries}
}

// ReadPolicy reads the policy file at path. A file that does not exist is an empty policy with no problem: having no file is a normal
// state. A file that exists but cannot be read is refused.
func ReadPolicy(path string) (Policy, []Problem) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return Policy{Source: path, Entries: map[string]bool{}}, nil
	}
	if err != nil {
		return Policy{Source: path, Entries: map[string]bool{}, Refused: true, Present: true},
			[]Problem{{Kind: ProblemUnreadable, Source: path, Code: CodeUnreadable, Arg: err.Error(), Detail: err.Error()}}
	}
	return ParsePolicy(path, data)
}

// ParsePolicy reads policy data. source names it in the explanation.
func ParsePolicy(source string, data []byte) (Policy, []Problem) {
	p := Policy{Source: source, Entries: map[string]bool{}, Present: true}
	refuse := func(kind, code, detail, arg string) (Policy, []Problem) {
		p.Refused = true
		p.Entries = map[string]bool{}
		return p, []Problem{{Kind: kind, Source: source, Code: code, Arg: arg, Detail: detail}}
	}

	dec := json.NewDecoder(bytes.NewReader(data))
	if tok, err := dec.Token(); err != nil || tok != json.Delim('{') {
		return refuse(ProblemBadFile, CodeNotObject, "the file is not a JSON object", "")
	}

	var problems []Problem
	schemaSeen, haveFeatures := false, false
	for dec.More() {
		keyTok, err := dec.Token()
		key, isString := keyTok.(string)
		if err != nil || !isString {
			return refuse(ProblemBadFile, CodeNotJSON, "the file is not valid JSON", "")
		}
		switch key {
		case "schema":
			var raw json.RawMessage
			if err := dec.Decode(&raw); err != nil {
				return refuse(ProblemBadFile, CodeNotJSON, "the file is not valid JSON", "")
			}
			v, err := strconv.Atoi(string(raw)) // a quoted number or a fraction does not parse
			if err != nil || v < 1 {
				return refuse(ProblemBadSchema, CodeSchemaBad, "schema must be a whole number of 1 or more", "")
			}
			if v > SchemaVersion {
				return refuse(ProblemNewerSchema, CodeSchemaNewer, fmt.Sprintf("the file is schema %d; this reader knows up to %d", v, SchemaVersion), strconv.Itoa(v))
			}
			schemaSeen = true
		case "features":
			haveFeatures = true
			ps, ok := readFeatures(dec, &p)
			problems = append(problems, ps...)
			if !ok {
				return refuse(ProblemBadFile, CodeFeaturesNotMap, "features must be an object of names to true or false", "")
			}
		default:
			var skip json.RawMessage
			if err := dec.Decode(&skip); err != nil {
				return refuse(ProblemBadFile, CodeNotJSON, "the file is not valid JSON", "")
			}
			problems = append(problems, Problem{Kind: ProblemUnknownKey, Source: source, Name: key, Code: CodeIgnoredKey, Detail: "ignored"})
		}
	}
	if _, err := dec.Token(); err != nil { // the closing brace
		return refuse(ProblemBadFile, CodeNotJSON, "the file is not valid JSON", "")
	}
	if _, err := dec.Token(); err != io.EOF {
		return refuse(ProblemBadFile, CodeTrailing, "there is more after the JSON object", "")
	}
	if !schemaSeen {
		return refuse(ProblemBadSchema, CodeSchemaMissing, "the schema number is required", "")
	}
	if !haveFeatures {
		problems = append(problems, Problem{Kind: ProblemBadFile, Source: source, Name: "features", Code: CodeFeaturesMissing, Detail: "no features object; the file names nothing"})
	}
	sortProblems(problems)
	return p, problems
}

// readFeatures reads the features object entry by entry so a name written twice is seen. It reports false when the value is not an object.
func readFeatures(dec *json.Decoder, p *Policy) ([]Problem, bool) {
	if tok, err := dec.Token(); err != nil || tok != json.Delim('{') {
		return nil, false
	}
	var problems []Problem
	seen := map[string]bool{}
	for dec.More() {
		keyTok, err := dec.Token()
		name, isString := keyTok.(string)
		if err != nil || !isString {
			return problems, false
		}
		var raw json.RawMessage
		if err := dec.Decode(&raw); err != nil {
			return problems, false
		}
		if seen[name] {
			// Written twice: whichever is meant, the safe answer is off.
			p.Entries[name] = false
			problems = append(problems, Problem{Kind: ProblemDuplicate, Source: p.Source, Name: name, Code: CodeWrittenTwice, Detail: "written more than once; treated as off"})
			continue
		}
		seen[name] = true
		switch string(raw) { // exactly true or false: null and anything else is not a choice
		case "true":
			p.Entries[name] = true
		case "false":
			p.Entries[name] = false
		default:
			problems = append(problems, Problem{Kind: ProblemBadValue, Source: p.Source, Name: name, Code: CodeNotBool, Detail: "the value must be true or false; skipped"})
		}
	}
	if _, err := dec.Token(); err != nil { // the closing brace
		return problems, false
	}
	return problems, true
}

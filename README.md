# feature-core

Decides whether a named feature is on or off, and says why. A program declares its features, hands the resolver the inputs it has, and gets the state of every feature with the input that decided it.

Pre-release (0.1.0), not published, and not promised to anyone until a second program uses it.

## Purpose

Switches for capabilities tend to grow one at a time: an environment variable here, a settings flag there, a licence check somewhere else, each with its own default and its own idea of what an unset value means. This module gives one answer from one set of rules, so a feature is on or off for one stated reason, in every program that follows the rules.

## Goals

- **One small, deterministic answer.** The same declarations and inputs give the same states in any program. `testdata/resolve.json` and `testdata/policy.json` hold the cases, so a port to another language runs the same tables.
- **Fail closed.** A missing, mistyped or refused input never turns a feature on, and a limit can only lower.
- **Explainable.** Every state carries the rule, the source and the entry that decided it.

## Non-goals

- Where files live, how an environment variable maps to a name, signing or licensing. The caller adapts its own inputs into the shapes here.
- Per-request permissions, user targeting, percentage rollouts, remote flag services.
- Linking a feature to a ticket or a release.

## Boundaries

| | |
|---|---|
| **Owns** | the id and pattern syntax, the resolution rules, the policy file format and its schema version, the explanation |
| **Depends on** | the standard library only |
| **Used by** | programs that declare features and gather inputs for them |

## Use

```go
r, err := featurecore.New("acme", []featurecore.Feature{
	{ID: "reports.export", Maturity: featurecore.Stable},
	{ID: "reports.beta", Maturity: featurecore.InDevelopment, Since: "1.4"},
})

policy, problems := featurecore.ReadPolicy(pathTheCallerChose)
res := r.Resolve(featurecore.Inputs{
	Ceilings: []featurecore.Ceiling{{Source: "licence", Kind: featurecore.Allow, Names: []string{"reports.*"}}},
	Choices:  []featurecore.Choice{policy.Choice()},
	Default:  featurecore.Default{On: false, Source: "built-in"},
})

if res.On("reports.export") { /* offer it */ }
for _, s := range res.States { fmt.Println(s.ID, s.On, s.Decision.Rule, s.Decision.Source, s.Decision.Name) }
for _, p := range append(problems, res.Problems...) { fmt.Println(p.Kind, p.Source, p.Name, p.Detail) }
```

## Rules

For each declared feature, in order:

1. If any **ceiling** turns it off, it is off. A ceiling is a `deny` list (off what it names) or an `allow` list (off what it does not name), and can only lower.
2. Else the **choices** that name it are read together. The most specific name wins: more literal parts beat fewer, and an exact name beats any pattern. Two equally specific names that disagree resolve to **off**, and the state says `Tie`.
3. A feature whose maturity is `in-development` or `opt-in` is turned on only by an **exact name**. A pattern, or the default, that would turn it on leaves it off with the rule `limited`.
4. With no name matching, the **default** decides. The zero `Default` is off.

A name in any input that matches no declared feature is reported as a problem, never ignored. A problem never turns a feature on.

A problem has a `Kind` (what sort of thing), a `Code` (which reason, precisely; the list is in `resolver.go`), an `Arg` (the one value the reason may need) and a `Detail` (the reason in English). A consumer that shows problems in another language words them from `Code` and `Arg`; `Detail` is for a log. The codes are part of the shared fixtures, so every port reports the same ones.

## Names

An id is dotted lower case (parts of `a-z`, `0-9`, `-`, `_`): `reports.export`. A pattern may use `*`: alone it is every feature; as the last part it is everything beneath that name at any depth (`reports.*` does not match `reports`); anywhere else it is exactly one part (`reports.*.read`).

A namespace belongs to the provider of the declarations and is not part of an id. A name may carry it (`acme:reports.export`) wherever one process meets two providers; a name qualified for another namespace is left to that provider.

## Policy file

```json
{
  "schema": 1,
  "features": { "*": false, "reports.export": true, "reports.*": false }
}
```

The `schema` number is required. A file with a newer schema than the module knows, or one that cannot be read or parsed, is **refused and reported**, and a refused file switches everything off. A single bad entry (a value that is not `true` or `false`, a name written twice) is reported and skipped, or treated as off for a duplicate. The caller supplies the path; the module never chooses a folder, and a missing file is a normal state with no problem.

## Tests

`make test` runs `go vet` and the tests; `make cover` fails under 95% coverage. The two fixtures are the specification: change a rule by changing the fixture first.

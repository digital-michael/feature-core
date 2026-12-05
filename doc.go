// Package featurecore decides whether a named feature is on or off, and says why.
//
// A feature is a capability a program can offer or withhold: a group of tools, a command, a screen. A program declares its features in
// code, then gives the resolver the inputs it has (limits, choices, one default) and asks for the state of every feature. The answer
// always carries the input that decided it, so "why is this off?" has a one-line reply.
//
// # Rules
//
// For each declared feature, in order:
//
//  1. If any ceiling turns it off, it is off (a ceiling can only lower: an entitlement, a deployment limit, a level).
//  2. Else the choices (a policy file, a deployment switch) that name it are looked at together. The most specific name wins: more
//     literal parts beat fewer, and an exact name beats any pattern. Two equally specific names that disagree resolve to off.
//  3. A feature whose maturity is in-development or opt-in is turned on only by an exact name. A pattern, or the default, that would
//     turn it on leaves it off and says so.
//  4. With no name matching, the default decides. With no default given, the default is off.
//
// A name in any input that matches no declared feature is reported, never ignored.
//
// # Names
//
// A feature id is dotted lower case (parts of a-z, 0-9, '-' and '_'): "reports.export". A pattern may use '*': alone it is every
// feature; as the last part it is everything beneath that name, at any depth ("reports.*" does not match "reports"); in any other place
// it is exactly one part ("reports.*.read"). A namespace belongs to the provider of the declarations and is never part of an id; a name
// may carry it ("acme:reports.export") wherever one process meets two providers, and a name qualified for another namespace is left to
// that provider.
//
// # The policy file
//
// A policy file is JSON: {"schema": 1, "features": {"*": false, "reports.*": true}}. The schema is required. A file with a newer schema
// than this package knows, or one that cannot be read or parsed, is refused and reported, and a refused file switches everything off
// (fail closed, never a guess). A single bad entry is reported and skipped. The caller supplies the path; the package never chooses a
// folder.
//
// # Goals
//
//   - One small, deterministic answer, the same in every program that follows the rules; testdata/resolve.json and
//     testdata/policy.json hold the cases, so a port to another language can run the same tables.
//   - Fail closed: a missing, mistyped or refused input never turns a feature on, and a limit can only lower.
//   - Explainable: the deciding input and its source for every feature.
//
// # Non-goals
//
//   - Where files live, how an environment variable maps to a name, signing or licensing: callers adapt their own inputs.
//   - Per-request permissions, user targeting, percentage rollouts or remote flag services.
//   - Linking a feature to a ticket or a release.
//
// # Boundaries
//
// Owns: the id and pattern syntax, the resolution rules, the policy file format and its schema version, the explanation.
// Depends on: the standard library only.
// Used by: programs that declare features and gather inputs for them.
package featurecore

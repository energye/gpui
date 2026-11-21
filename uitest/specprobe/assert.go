//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package specprobe

// Assertion grammar for behavior.then[] strings:
//
//	<path> <op> <expect>
//
// ops: == != >= <= > <   (single operator; path is specprobe syntax,
// expect is JSON-ish: number / true|false / "quoted" / bare word / a|b|c set)
// A bare <path> with no operator is an informational read (always passes).

import (
	"strconv"
	"strings"
)

// parseAssertion splits a then[] expression into path/op/expect.
func parseAssertion(expr string) (path, op string, want any, err string) {
	// Longest ops first so "==" is not read as "=".
	for _, o := range []string{"==", "!=", ">=", "<=", ">", "<"} {
		if idx := strings.Index(expr, " "+o+" "); idx >= 0 {
			path = strings.TrimSpace(expr[:idx])
			wantRaw := strings.TrimSpace(expr[idx+len(o)+2:])
			want, err = parseExpect(wantRaw)
			if err != "" {
				return "", "", nil, err
			}
			return path, o, want, ""
		}
	}
	return strings.TrimSpace(expr), "", nil, ""
}

// parseExpect decodes a JSON-ish literal: number, bool, "quoted" string,
// bare word, or a|b|c alternative set (kept as the raw string; CompareOp
// treats multi-alternative strings as in-sets via compare()).
func parseExpect(raw string) (any, string) {
	if raw == "" {
		return nil, "empty expect"
	}
	switch raw {
	case "true":
		return true, ""
	case "false":
		return false, ""
	}
	if strings.HasPrefix(raw, "\"") {
		if len(raw) < 2 || !strings.HasSuffix(raw, "\"") {
			return nil, "unterminated quoted string"
		}
		return raw[1 : len(raw)-1], ""
	}
	if n, perr := strconv.ParseFloat(raw, 64); perr == nil {
		return n, ""
	}
	return raw, ""
}

// CompareOp applies an operator to two values (exported wrapper over the
// internal compare semantics: numeric tolerance 1e-6, a|b|c sets, bools).
func CompareOp(got any, op string, want any) bool {
	switch op {
	case "==":
		return compare(got, want)
	case "!=":
		return !compare(got, want)
	}
	gf, gok := toFloat(got)
	wf, wok := toFloat(want)
	if !gok || !wok {
		// Non-numeric ordering is undefined for probes.
		return false
	}
	switch op {
	case ">=":
		return gf >= wf
	case "<=":
		return gf <= wf
	case ">":
		return gf > wf
	case "<":
		return gf < wf
	}
	return false
}

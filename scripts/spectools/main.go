//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

// spectools validates and audits component spec files (COMPONENT_MASTER_PLAN §3/§7).
// Usage:
//
//	go run ./scripts/spectools validate --spec examples/kit/divider/spec.json
//	go run ./scripts/spectools validate --dir examples/kit
package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	os.Exit(run())
}

func run() int {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: spectools validate|coverage [--spec <spec.json>]... [--dir <dir>]")
		return 2
	}
	switch os.Args[1] {
	case "validate":
		return cmdValidate(os.Args[2:])
	case "coverage":
		return cmdCoverage(os.Args[2:])
	case "ingest":
		return cmdIngest(os.Args[2:])
	case "regression":
		return cmdRegression(os.Args[2:])
	case "gcase":
		return cmdGCase(os.Args[2:])
	case "specgen":
		return cmdSpecGen(os.Args[2:])
	case "api-audit":
		return cmdAPIAudit(os.Args[2:])
	case "officialcheck":
		return cmdOfficialCheck(os.Args[2:])
	case "officialrect":
		return cmdOfficialRect(os.Args[2:])
	case "styletruth":
		return cmdStyleTruth(os.Args[2:])
	case "domtruth":
		return cmdDomTruth(os.Args[2:])
	case "typegen":
		return cmdTypegen(os.Args[2:])
	case "seqgen":
		return cmdSeqgen(os.Args[2:])
	default:
		fmt.Fprintf(os.Stderr, "unknown subcommand %q (want validate|coverage|ingest|regression|gcase|specgen|api-audit|officialcheck|officialrect|styletruth|domtruth|typegen|seqgen)\n", os.Args[1])
		return 2
	}
}

func cmdValidate(args []string) int {
	var files []string
	var dir string
	i := 0
	for i < len(args) {
		switch args[i] {
		case "--spec":
			if i+1 >= len(args) {
				fmt.Fprintln(os.Stderr, "--spec needs a path")
				return 2
			}
			files = append(files, args[i+1])
			i += 2
		case "--dir":
			if i+1 >= len(args) {
				fmt.Fprintln(os.Stderr, "--dir needs a directory")
				return 2
			}
			dir = args[i+1]
			i += 2
		default:
			fmt.Fprintf(os.Stderr, "unexpected arg %q\n", args[i])
			return 2
		}
	}
	if dir != "" {
		matches, err := filepath.Glob(filepath.Join(dir, "*", "spec.json"))
		if err != nil {
			fmt.Fprintln(os.Stderr, "glob:", err)
			return 2
		}
		files = append(files, matches...)
	}
	if len(files) == 0 {
		fmt.Fprintln(os.Stderr, "no spec files given (--spec / --dir)")
		return 2
	}

	bad := 0
	for _, f := range files {
		errs := ValidateSpecFile(f)
		if len(errs) == 0 {
			fmt.Printf("OK   %s\n", f)
			continue
		}
		bad++
		fmt.Printf("FAIL %s\n", f)
		for _, e := range errs {
			fmt.Printf("     - %s\n", e)
		}
	}
	if bad > 0 {
		fmt.Printf("\n%d/%d spec files failed\n", bad, len(files))
		return 1
	}
	fmt.Printf("\nall %d spec files valid\n", len(files))
	return 0
}

func cmdCoverage(args []string) int {
	var files []string
	var dir string
	i := 0
	for i < len(args) {
		switch args[i] {
		case "--spec":
			if i+1 >= len(args) {
				fmt.Fprintln(os.Stderr, "--spec needs a path")
				return 2
			}
			files = append(files, args[i+1])
			i += 2
		case "--dir":
			if i+1 >= len(args) {
				fmt.Fprintln(os.Stderr, "--dir needs a directory")
				return 2
			}
			dir = args[i+1]
			i += 2
		default:
			fmt.Fprintf(os.Stderr, "unexpected arg %q\n", args[i])
			return 2
		}
	}
	if dir != "" {
		matches, err := filepath.Glob(filepath.Join(dir, "*", "spec.json"))
		if err != nil {
			fmt.Fprintln(os.Stderr, "glob:", err)
			return 2
		}
		files = append(files, matches...)
	}
	if len(files) == 0 {
		fmt.Fprintln(os.Stderr, "no spec files given (--spec / --dir)")
		return 2
	}

	bad := 0
	for _, f := range files {
		res := runCoverage(f)
		status := "PASS"
		if !res.OK {
			status = "FAIL"
			bad++
		}
		fmt.Printf("%s %s (%s)\n", status, res.Component, f)
		for _, l := range res.Lines {
			fmt.Printf("     %s\n", l)
		}
		for _, sk := range res.Skips {
			fmt.Printf("     SKIP %s\n", sk)
		}
		for _, fail := range res.Fails {
			fmt.Printf("     !! %s\n", fail)
		}
	}
	if bad > 0 {
		fmt.Printf("\n%d/%d components failed coverage\n", bad, len(files))
		return 1
	}
	fmt.Printf("\nall %d components pass coverage\n", len(files))
	return 0
}

// cmdIngest extracts official complete forms: --component <name> (repeatable)
// or --all.
func cmdIngest(args []string) int {
	var comps []string
	all := false
	i := 0
	for i < len(args) {
		switch args[i] {
		case "--component":
			if i+1 >= len(args) {
				fmt.Fprintln(os.Stderr, "--component needs a name")
				return 2
			}
			comps = append(comps, args[i+1])
			i += 2
		case "--all":
			all = true
			i++
		default:
			fmt.Fprintf(os.Stderr, "unexpected arg %q\n", args[i])
			return 2
		}
	}
	home := antdHome()
	if all {
		comps = officialComponentDirs(home)
	}
	if len(comps) == 0 {
		fmt.Fprintln(os.Stderr, "no components given (--component / --all)")
		return 2
	}
	bad := 0
	for _, c := range comps {
		if code := ingestComponent(home, c, os.Stdout); code != 0 {
			bad++
		}
	}
	if bad > 0 {
		fmt.Printf("\n%d/%d components failed to ingest\n", bad, len(comps))
		return 1
	}
	fmt.Printf("\nall %d components ingested\n", len(comps))
	return 0
}

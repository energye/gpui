//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

// cmdStyleTruth extracts official antd truth values as numbers (DEV_MODE
// §6.8 styletruth). Two layers:
//
//	--tokens                 theme token layer: node runs the real antd
//	                         theme algorithms → full runtime token JSON
//	                         (extract_tokens.mjs).
//	--component <name>       official DOM reading layer: bundle the real
//	                         demo tsx sources (bundle_demo.mjs) → headless
//	                         chromium computed-style/rect/pseudo/structure
//	                         reading (read_demo.mjs). No screenshots.
//
// Usage:
//
//	go run ./scripts/spectools styletruth --tokens [--out ui/theme/testdata]
//	go run ./scripts/spectools styletruth --component divider \
//	    [--theme default|dark|compact|dark-compact] [--demos a,b] \
//	    [--profile generic|divider] [--width 1200] [--selector .anticon] \
//	    [--out examples/kit/divider/testdata]
//
// DOM reading output: <out>/official_dom_<theme>.json (testdata, committed);
// bundles live in scripts/browserbase/out (gitignored build artifacts).
func cmdStyleTruth(args []string) int {
	var tokens, hover, clickSim, portals bool
	var component, theme, demos, profile, width, selector, out string
	i := 0
	need := func(flag string) (string, bool) {
		if i+1 >= len(args) {
			fmt.Fprintf(os.Stderr, "%s needs a value\n", flag)
			return "", false
		}
		v := args[i+1]
		i += 2
		return v, true
	}
	for i < len(args) {
		switch args[i] {
		case "--tokens":
			tokens = true
			i++
		case "--hover":
			hover = true
			i++
		case "--click":
			clickSim = true
			i++
		case "--portals":
			portals = true
			i++
		case "--component":
			v, ok := need("--component")
			if !ok {
				return 2
			}
			component = v
		case "--theme":
			v, ok := need("--theme")
			if !ok {
				return 2
			}
			theme = v
		case "--demos":
			v, ok := need("--demos")
			if !ok {
				return 2
			}
			demos = v
		case "--profile":
			v, ok := need("--profile")
			if !ok {
				return 2
			}
			profile = v
		case "--width":
			v, ok := need("--width")
			if !ok {
				return 2
			}
			width = v
		case "--selector":
			v, ok := need("--selector")
			if !ok {
				return 2
			}
			selector = v
		case "--out":
			v, ok := need("--out")
			if !ok {
				return 2
			}
			out = v
		default:
			fmt.Fprintf(os.Stderr, "unexpected arg %q\n", args[i])
			return 2
		}
	}
	if theme == "" {
		theme = "default"
	}
	bb := filepath.Join("scripts", "browserbase")

	if tokens {
		if out == "" {
			out = filepath.Join("ui", "theme", "testdata")
		}
		return runNode(filepath.Join(bb, "extract_tokens.mjs"), []string{out}, nil)
	}
	if component == "" {
		fmt.Fprintln(os.Stderr, "styletruth: want --tokens or --component <name>")
		return 2
	}
	if profile == "" {
		profile = "generic"
	}
	if out == "" {
		out = filepath.Join("examples", "kit", component, "testdata")
	}

	// 1. bundle official demos → standalone page (build artifacts, gitignored)
	bundleArgs := []string{"--component", component, "--theme", theme, "--outdir", filepath.Join(bb, "out")}
	if demos != "" {
		bundleArgs = append(bundleArgs, "--demos", demos)
	}
	if code := runNode(filepath.Join(bb, "bundle_demo.mjs"), bundleArgs, nil); code != 0 {
		return code
	}

	// 2. headless DOM numeric reading → testdata JSON
	page := filepath.Join(bb, "out", component+"_page.html")
	readArgs := []string{page, "--profile", profile, "--component", component, "--theme", theme}
	if width != "" {
		readArgs = append(readArgs, "--width", width)
	}
	if selector != "" {
		readArgs = append(readArgs, "--selector", selector)
	}
	if hover {
		readArgs = append(readArgs, "--hover")
	}
	if clickSim {
		readArgs = append(readArgs, "--click")
	}
	if portals {
		readArgs = append(readArgs, "--portals")
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, "styletruth:", err)
		return 1
	}
	dest := filepath.Join(out, "official_dom_"+theme+".json")
	f, err := os.Create(dest)
	if err != nil {
		fmt.Fprintln(os.Stderr, "styletruth:", err)
		return 1
	}
	defer f.Close()
	if code := runNode(filepath.Join(bb, "read_demo.mjs"), readArgs, f); code != 0 {
		return code
	}
	fmt.Printf("{\"component\":%q,\"theme\":%q,\"profile\":%q,\"out\":%q}\n", component, theme, profile, dest)
	return 0
}

// runNode runs a browserbase node script; stdout goes to out (nil = inherit).
func runNode(script string, args []string, out *os.File) int {
	cmd := exec.Command("node", append([]string{script}, args...)...)
	cmd.Stderr = os.Stderr
	if out != nil {
		cmd.Stdout = out
	} else {
		cmd.Stdout = os.Stdout
	}
	if err := cmd.Run(); err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			return ee.ExitCode()
		}
		fmt.Fprintln(os.Stderr, "styletruth:", err)
		return 1
	}
	return 0
}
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

import "testing"

// domtruth parses the element skeleton from a Jest snapshot block body.
func TestDomTruthParseSnapshot(t *testing.T) {
	body := `
<div
  class="ant-alert ant-alert-success"
  role="alert"
>
  <span
    class="ant-alert-icon"
  >
    <svg
      data-icon="check-circle"
    />
  </span>
  <div
    class="ant-alert-title"
  >
    Success Tips
  </div>
</div>
`
	nodes := domTruthParseSnapshot(body)
	if len(nodes) < 3 {
		t.Fatalf("nodes = %d want >= 3", len(nodes))
	}
	if nodes[0].Tag != "div" || len(nodes[0].Classes) != 2 || nodes[0].Classes[0] != "ant-alert" {
		t.Fatalf("root node = %+v", nodes[0])
	}
	// Nested self-closing svg is still captured with its depth.
	found := false
	for _, n := range nodes {
		if n.Tag == "svg" && n.Depth >= 2 {
			found = true
		}
		if n.Tag == "div" && n.Text == "Success Tips" {
			found = found && true
		}
	}
	if !found {
		t.Fatalf("svg node missing: %+v", nodes)
	}
}

func TestDomTruthSplitBlocks(t *testing.T) {
	raw := "// Jest Snapshot v1\n\nexports[`renders A 1`] = `\n<div>\n</div>\n`;\n\nexports[`renders B 1`] = `\n<span />\n`;\n"
	blocks := domTruthSplitBlocks(raw)
	if len(blocks) != 2 || blocks[0].Name != "renders A 1" || blocks[1].Name != "renders B 1" {
		t.Fatalf("blocks = %+v", blocks)
	}
}

// typegen extracts the Props interface fields from a .d.ts source.
func TestTypegenParsePropsInterface(t *testing.T) {
	src := `import * as React from 'react';
export interface AlertProps {
    /** Type of Alert styles */
    type?: 'success' | 'info';
    title?: React.ReactNode;
    closable?: boolean | (Exclude<ClosableType, boolean> & {
        /** Callback when close Alert */
        onClose?: React.MouseEventHandler<HTMLButtonElement>;
    });
    disabled: boolean;
}
`
	iface, fields := typegenParsePropsInterface(src)
	if iface != "AlertProps" {
		t.Fatalf("iface = %q", iface)
	}
	if len(fields) != 4 {
		t.Fatalf("fields = %d want 4: %+v", len(fields), fields)
	}
	byName := map[string]TypegenField{}
	for _, f := range fields {
		byName[f.Name] = f
	}
	if f, ok := byName["type"]; !ok || !f.Optional {
		t.Fatalf("type field = %+v", f)
	}
	if f, ok := byName["disabled"]; !ok || f.Optional {
		t.Fatalf("disabled field = %+v", f)
	}
	if _, leaked := byName["onClose"]; leaked {
		t.Fatal("nested object member onClose must not be a top-level prop")
	}
}

// seqgen maps fireEvent actions to specprobe pointer/key steps.
func TestSeqgenExtractCaseSteps(t *testing.T) {
	body := `
fireEvent.click(container.querySelector('.ant-alert-close-icon')!);
fireEvent.keyDown(container.querySelector('.ant-select'), { key: 'Enter' });
fireEvent.mouseEnter(container.querySelector('.ant-popover'));
`
	steps := seqgenExtractCaseSteps(body)
	if len(steps) != 3 {
		t.Fatalf("steps = %d want 3: %+v", len(steps), steps)
	}
	if steps[0].Pointer != "click" || steps[0].Target != ".ant-alert-close-icon" {
		t.Fatalf("step0 = %+v", steps[0])
	}
	if steps[1].Pointer != "" || steps[1].Key != "Enter" {
		t.Fatalf("step1 = %+v", steps[1])
	}
	if steps[2].Pointer != "hover" {
		t.Fatalf("step2 = %+v", steps[2])
	}
}

func TestSeqgenParseTestFileFollowsHelper(t *testing.T) {
	src := `
function toggleOpen(container: any): void {
  fireEvent.mouseDown(container.querySelector('.ant-select')!);
}
describe('Select', () => {
  it('should have default notFoundContent', () => {
    const { container } = render(<Select mode="multiple" />);
    toggleOpen(container);
  });
});
`
	cases := seqgenParseTestFile(src)
	if len(cases) != 1 || len(cases[0].When) != 1 {
		t.Fatalf("cases = %+v", cases)
	}
	if cases[0].When[0].Pointer != "down" || cases[0].When[0].Target != ".ant-select" {
		t.Fatalf("when = %+v", cases[0].When)
	}
}

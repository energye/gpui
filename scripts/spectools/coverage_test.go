//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package main

import "testing"

// The real divider spec passes all six coverage checks against the local
// antd checkout (api 12/12, demos 9/9, tokens 3→8, docsync 12/12).
func TestCoverageDivider(t *testing.T) {
	res := runCoverage("../../examples/kit/divider/spec.json")
	if len(res.Fails) != 0 {
		t.Fatalf("divider coverage must pass: %v", res.Fails)
	}
	if res.Component != "divider" {
		t.Fatalf("component = %q", res.Component)
	}
}

// Parse the official API table shape (rows with strikethrough deprecated
// names, backticks, and aliases).
func TestAPITableNames(t *testing.T) {
	md := `# divider

## API

| 参数 | 说明 | 类型 | 默认值 |
| --- | --- | --- | --- |
| children | 嵌套的标题 | ReactNode | - |
| ~~orientationMargin~~ | 旧边距 | string \| number | - |
| size | 间距 | small / medium / large | - |
| type \| orientation | 方向 | horizontal \| vertical | - |

## Semantic DOM
`
	got := apiTableNames(md)
	if len(got) != 4 {
		t.Fatalf("names = %v, want 4", got)
	}
	for _, want := range []string{"children", "orientationMargin", "size", "type"} {
		found := false
		for _, n := range got {
			if n == want {
				found = true
			}
		}
		if !found {
			t.Fatalf("missing %q in %v", want, got)
		}
	}
}

// prepareComponentToken key extraction.
func TestPrepareComponentTokenKeys(t *testing.T) {
	if keys := prepareComponentTokenKeys("../../examples/kit/divider/spec.json"); keys != nil {
		t.Fatalf("non-style file must yield nil, got %v", keys)
	}
}

// Requirement doc #### sections + "antd 配置" tables both feed docsync.
func TestDocTableProps(t *testing.T) {
	if props := docTableProps("../../docs/antd/divider.md"); len(props) != 12 {
		t.Fatalf("divider doc props = %d, want 12", len(props))
	}
}

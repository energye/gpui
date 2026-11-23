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
// names, backticks, and aliases). Cell splitting mirrors ingest.go's
// splitMDCells, so escaped \| stays inside one cell and never splits a name.
func TestAPITableNames(t *testing.T) {
	md := `# divider

## API

| 参数 | 说明 | 类型 | 默认值 |
| --- | --- | --- | --- |
| children | 嵌套的标题 | ReactNode | - |
| ~~orientationMargin~~ | 旧边距 | string \| number | - |
| size | 间距 | small / medium / large | - |
| ~~type~~ | 方向 | ` + "`horizontal`" + ` \| ` + "`vertical`" + ` | - |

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

// The header row of an API table must never leak in as a prop, no matter which
// of the official header spellings the component uses (参数 vs 属性 vs 描述).
func TestAPITableNamesHeaderNotLeaked(t *testing.T) {
	md := `# segmented

## API

### Segmented

| 参数 | 说明 | 类型 | 默认值 |
| --- | --- | --- | --- |
| block | 铺满 | boolean | false |
| options | 选项 | SegmentedItemType[] | [] |

### SegmentedItemType

| 属性 | 描述 | 类型 | 默认值 |
| --- | --- | --- | --- |
| label | 显示文本 | ReactNode | - |
| value | 值 | string \| number | - |

## Semantic DOM
`
	got := apiTableNames(md)
	for _, bad := range []string{"参数", "属性", "描述"} {
		for _, n := range got {
			if n == bad {
				t.Fatalf("header word %q leaked into %v", bad, got)
			}
		}
	}
	for _, want := range []string{"block", "options", "label", "value"} {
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
	if len(got) != 4 {
		t.Fatalf("names = %v, want 4", got)
	}
}

// A fabricated table-header row in spec.api must be reported as bogus so the
// gate fails instead of the spec side silently inflating.
func TestHeaderWordRows(t *testing.T) {
	rows := []struct {
		Name   string `json:"name"`
		Status string `json:"status"`
	}{{Name: "block"}, {Name: "属性"}, {Name: "名称"}, {Name: "options"}}
	got := headerWordRows(rows)
	if len(got) != 2 || got[0] != "名称" || got[1] != "属性" {
		t.Fatalf("bogus rows = %v, want [名称 属性]", got)
	}
}

// Alignment-colon separator rows (`| :-- | :-- |`, `| :---: |`) must be
// treated as separators, never as API props (qr-code/color-picker tables use
// them; otherwise a ":--" row leaks into the official row set).
func TestIsSepRowAlignmentColons(t *testing.T) {
	sep := []string{"| :-- | :-- | :-- |", "| :---: | ---: |", "| --- | --- |", "| - | - |"}
	for _, l := range sep {
		if !isSepRow(l) {
			t.Fatalf("%q must be a separator", l)
		}
	}
	data := []string{"| value | 说明 |", "| a | b |", "| :-- | real |"}
	for _, l := range data {
		if isSepRow(l) {
			t.Fatalf("%q must NOT be a separator", l)
		}
	}
}

// A `:--` alignment separator in an API table must not leak in as a prop.
func TestAPITableNamesAlignmentSeparator(t *testing.T) {
	md := `# qr-code

## API

| 参数 | 说明 | 类型 | 默认值 |
| :-- | :-- | :-- | :-- |
| value | 文本 | string | - |
| size | 尺寸 | number | 160 |

## Semantic DOM
`
	got := apiTableNames(md)
	if len(got) != 2 {
		t.Fatalf("names = %v, want 2 (value,size)", got)
	}
	for _, n := range got {
		if n == ":--" || n == "参数" {
			t.Fatalf("separator/header leaked: %v", got)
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

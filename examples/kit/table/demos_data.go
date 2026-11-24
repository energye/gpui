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
	"strconv"

	"github.com/energye/gpui/ui/kit"
)

// demos_data.go — 共享数据/列构造。

func tbUserRows() []map[string]any {
	return []map[string]any{
		{"key": "1", "name": "John Brown", "age": 32.0, "address": "New York No. 1 Lake Park"},
		{"key": "2", "name": "Jim Green", "age": 42.0, "address": "London No. 1 Lake Park"},
		{"key": "3", "name": "Joe Black", "age": 32.0, "address": "Sydney No. 1 Lake Park"},
	}
}

func tbManyRows(n int) []map[string]any {
	out := make([]map[string]any, 0, n)
	for i := 0; i < n; i++ {
		out = append(out, map[string]any{
			"key": strconv.Itoa(i + 1), "name": fmt.Sprintf("User %d", i+1),
			"age": float64(20 + i%60), "address": fmt.Sprintf("City %d Road %d", i%7+1, i+1),
		})
	}
	return out
}

func tbTreeRows() []map[string]any {
	return []map[string]any{
		{"key": "1", "name": "John Brown", "age": 32.0, "address": "New York No. 1 Lake Park", "children": []map[string]any{
			{"key": "1-1", "name": "John Brown Jr.", "age": 10.0, "address": "New York No. 1 Lake Park"},
			{"key": "1-2", "name": "Jim Brown", "age": 12.0, "address": "New York No. 1 Lake Park"},
		}},
		{"key": "2", "name": "Jim Green", "age": 42.0, "address": "London No. 1 Lake Park", "children": []map[string]any{
			{"key": "2-1", "name": "Jim Green Jr.", "age": 8.0, "address": "London No. 1 Lake Park"},
		}},
		{"key": "3", "name": "Joe Black", "age": 32.0, "address": "Sydney No. 1 Lake Park"},
	}
}

func tbNameCol() kit.TableColumn {
	return kit.TableColumn{Key: "name", Title: "Name", DataIndex: "name", Width: 180}
}

func tbAgeCol() kit.TableColumn {
	return kit.TableColumn{Key: "age", Title: "Age", DataIndex: "age", Width: 90, Align: "center"}
}

func tbAddrCol() kit.TableColumn {
	return kit.TableColumn{Key: "address", Title: "Address", DataIndex: "address"}
}

func tbBaseColumns() []kit.TableColumn {
	return []kit.TableColumn{tbNameCol(), tbAgeCol(), tbAddrCol()}
}

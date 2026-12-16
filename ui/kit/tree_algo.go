//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package kit

import "slices"

// tree_algo.go — 树算法单一实现（收敛：Tree 与 TreeSelect 共用）。
//
// Tree 的节点键字段是 Key、TreeSelect 是 Value（官方 API 差异，节点类型
// 不合并），但展平/全部键/勾选父子联动/半选判断是同一算法。本文件用泛型
// + 节点访问器（key/children/disableCheckbox）写一份，两个节点类型各自
// 提供访问器接入——消除重复副本（AGENTS.md 收敛纪律）。

// treeKeyer 让树算法读取一个节点的键。
type treeKeyer[T any] func(n T) string

// treeKids 让树算法读取一个节点的子节点。
type treeKids[T any] func(n T) []T

// treeCheckDisabled 让树算法读取节点的 disableCheckbox。
type treeCheckDisabled[T any] func(n T) bool

// treeAllExpandableKeys 返回所有有子节点的键（defaultExpandAll 用）。
func treeAllExpandableKeys[T any](nodes []T, key treeKeyer[T], kids treeKids[T]) []string {
	var out []string
	var walk func(ns []T)
	walk = func(ns []T) {
		for _, n := range ns {
			if ch := kids(n); len(ch) > 0 {
				out = append(out, key(n))
				walk(ch)
			}
		}
	}
	walk(nodes)
	return out
}

// treePreorderKeys 返回前序全部键（稳定序，勾选输出用）。
func treePreorderKeys[T any](nodes []T, key treeKeyer[T], kids treeKids[T]) []string {
	var out []string
	var walk func(ns []T)
	walk = func(ns []T) {
		for _, n := range ns {
			out = append(out, key(n))
			if ch := kids(n); len(ch) > 0 {
				walk(ch)
			}
		}
	}
	walk(nodes)
	return out
}

// treeCheckedAfterToggle 计算勾选联动后（checkStrictly=false）的选中集：
// 勾/取消该节点及其子树，再按"子全选→父选"修正父节点。
func treeCheckedAfterToggle[T any](data []T, cur []string, target string, check bool, key treeKeyer[T], kids treeKids[T], checkDisabled treeCheckDisabled[T]) []string {
	set := map[string]bool{}
	for _, k := range cur {
		set[k] = true
	}
	if check {
		set[target] = true
	} else {
		delete(set, target)
	}
	// 定位目标节点，勾/取消其子树。
	var find func(ns []T) *T
	find = func(ns []T) *T {
		for i := range ns {
			if key(ns[i]) == target {
				return &ns[i]
			}
			if ch := kids(ns[i]); len(ch) > 0 {
				if f := find(ch); f != nil {
					return f
				}
			}
		}
		return nil
	}
	if node := find(data); node != nil {
		var walk func(n *T)
		walk = func(n *T) {
			if checkDisabled(*n) {
				return
			}
			if check {
				set[key(*n)] = true
			} else {
				delete(set, key(*n))
			}
			ch := kids(*n)
			for i := range ch {
				walk(&ch[i])
			}
		}
		ch := kids(*node)
		for i := range ch {
			walk(&ch[i])
		}
	}
	// 父节点：子全选→选中，否则取消。
	var fix func(ns []T) bool
	fix = func(ns []T) bool {
		all := true
		for i := range ns {
			if ch := kids(ns[i]); len(ch) > 0 {
				if fix(ch) {
					set[key(ns[i])] = true
				} else {
					delete(set, key(ns[i]))
					all = false
				}
			} else if !set[key(ns[i])] {
				all = false
			}
		}
		return all
	}
	fix(data)
	out := make([]string, 0, len(set))
	for _, k := range treePreorderKeys(data, key, kids) {
		if set[k] {
			out = append(out, k)
		}
	}
	return out
}

// treeIsHalfChecked 判断某节点的子孙是否部分选中（父节点显示半选态）。
func treeIsHalfChecked[T any](node T, checked []string, key treeKeyer[T], kids treeKids[T]) bool {
	ch := kids(node)
	if len(ch) == 0 {
		return false
	}
	on, off := 0, 0
	var walk func(ns []T)
	walk = func(ns []T) {
		for _, n := range ns {
			if c := kids(n); len(c) > 0 {
				walk(c)
			} else if slices.Contains(checked, key(n)) {
				on++
			} else {
				off++
			}
		}
	}
	walk(ch)
	return on > 0 && off > 0
}

// treeWithAncestorsKeys 给给定键补上全部祖先键（defaultExpandParent 用）。
func treeWithAncestorsKeys[T any](nodes []T, keys []string, key treeKeyer[T], kids treeKids[T]) []string {
	set := map[string]bool{}
	for _, k := range keys {
		set[k] = true
	}
	var walk func(ns []T, path []string) bool
	walk = func(ns []T, path []string) bool {
		hit := false
		for _, n := range ns {
			matched := set[key(n)]
			ch := kids(n)
			if len(ch) > 0 {
				if walk(ch, append(path, key(n))) || matched {
					for _, p := range path {
						set[p] = true
					}
					hit = true
				}
			} else if matched {
				for _, p := range path {
					set[p] = true
				}
				hit = true
			}
		}
		return hit
	}
	walk(nodes, nil)
	out := make([]string, 0, len(set))
	for _, k := range treePreorderKeys(nodes, key, kids) {
		if set[k] {
			out = append(out, k)
		}
	}
	return out
}

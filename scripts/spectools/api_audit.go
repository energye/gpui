//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package main

// api-audit: spec.api 逐行 ↔ kit 实现面三态对账（COMPONENT_DEV_MODE §6.8
// API 实现面层 + C9/C10，2026-11-21 typography 空壳轮新增）。
//
//	spectools api-audit --component typography [--spec path]
//
// spec.api 每行 "kit" 标注约定：
//   "Props.FieldName..."    → 映射 Go 字段，机器解析 props struct + 消费链
//                             自动判 implemented / props-shell
//   "absent"                → 无字段（官方功能未做），必须在 differences/gaps 有记载
//   "diff:DIFF-x"           → 语义等价/缺口挂差异编号，DIFF-x 必须在 differences 里
//   ""（未标注）             → 红（轮次未完成）
//
// 三态：implemented（有字段有消费链）/ diff（挂 DIFF-x）/ absent（无字段有记载）。
// props-shell（有字段无消费链）不许进 diff、直接红——假面≠语义等价。
// 退出码：红行数（0 = 通过）。

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

type apiAuditRow struct {
	Name     string `json:"name"`
	Kit      string `json:"kit"`
	State    string `json:"state"` // implemented | diff | absent | shell | unannotated | unknown-field
	Note     string `json:"note"`
	Evidence string `json:"evidence,omitempty"`
}

type apiAuditReport struct {
	Component string        `json:"component"`
	Spec      string        `json:"spec"`
	Rows      []apiAuditRow `json:"rows"`
	Summary   struct {
		Implemented int `json:"implemented"`
		Diff        int `json:"diff"`
		Absent      int `json:"absent"`
		Shell       int `json:"shell"`
		Unannotated int `json:"unannotated"`
		Unknown     int `json:"unknown_field"`
		Red         int `json:"red"`
	} `json:"summary"`
	OK bool `json:"ok"`
}

// structFields 用 AST 解析一个 Go struct 的导出字段名。
func structFields(src, structName string) []string {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "props.go", src, 0)
	if err != nil {
		return nil
	}
	var out []string
	ast.Inspect(f, func(n ast.Node) bool {
		ts, ok := n.(*ast.TypeSpec)
		if !ok || ts.Name.Name != structName {
			return true
		}
		st, ok := ts.Type.(*ast.StructType)
		if !ok {
			return true
		}
		for _, fl := range st.Fields.List {
			for _, id := range fl.Names {
				if id.IsExported() {
					out = append(out, id.Name)
				}
			}
		}
		return false
	})
	return out
}

// consumedGrep 检查字段消费链：在实现文件（非 props 声明、非测试）里找
// ".Field" 词边界命中。检测范围含 props 文件（字段在归一化/派生逻辑里的
// 内部消费也是真实消费，如 DividerProps.Dashed→variant 派生），但排除
// struct 声明行与注释。宽松模式会误报（如包级函数 kit.Text）——报告带
// 首个命中证据行供人工核读；漏报比误报致命，先宽后严（AST 化为工具迭代项）。
func consumedGrep(implFiles []string, field string) (bool, string) {
	return consumedGrepExtra(implFiles, nil, field)
}

// consumedGrepExtra 同 consumedGrep，附 exampleFiles（示例窗原子验证消费者）。
func consumedGrepExtra(implFiles, exampleFiles []string, field string) (bool, string) {
	implFiles = append(append([]string{}, implFiles...), exampleFiles...)
	re := regexp.MustCompile(`\.` + regexp.QuoteMeta(field) + `\b`)
	decl := regexp.MustCompile(`^\s*` + regexp.QuoteMeta(field) + `\s+\S`) // struct 字段声明形态
	for _, path := range implFiles {
		raw, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		for i, line := range strings.Split(string(raw), "\n") {
			if c := strings.Index(line, "//"); c >= 0 && strings.Index(line, field) > c {
				continue // 注释命中不算
			}
			if decl.MatchString(line) {
				continue // 声明行不算消费
			}
			if re.MatchString(line) {
				return true, fmt.Sprintf("%s:%d: %s", filepath.Base(path), i+1, strings.TrimSpace(line))
			}
		}
	}
	return false, ""
}

// funcConsumed 检查包级函数 API 的定义+调用链：定义行（func Name(）必须
// 存在于 kitFiles；调用命中扫 kitFiles + examples/kit/<comp>（非测试）。
func funcConsumed(implFiles []string, comp, name string) (string, string) {
	// 函数+方法两种定义形态（语义宿主控制面为 receiver 方法，如
	// ModalHostInstance.Depth()——2026-11-22 泛化）。
	defRe := regexp.MustCompile(`^func (` + regexp.QuoteMeta(name) + `\(|(?:\([^)]*\) )` + regexp.QuoteMeta(name) + `\()`)
	callRe := regexp.MustCompile(`\b` + regexp.QuoteMeta(name) + `\(`)
	scan := append([]string{}, implFiles...)
	if matches, _ := filepath.Glob(filepath.Join("examples", "kit", comp, "*.go")); len(matches) > 0 {
		for _, m := range matches {
			if !strings.HasSuffix(m, "_test.go") {
				scan = append(scan, m)
			}
		}
	}
	defined := false
	evidence := ""
	for _, path := range scan {
		raw, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		for i, line := range strings.Split(string(raw), "\n") {
			if c := strings.Index(line, "//"); c >= 0 && strings.Index(line, name) > c {
				continue
			}
			if defRe.MatchString(line) {
				defined = true
				continue
			}
			if evidence == "" && callRe.MatchString(line) {
				evidence = fmt.Sprintf("%s:%d: %s", filepath.Base(path), i+1, strings.TrimSpace(line))
			}
		}
	}
	if !defined {
		return "unknown-field", "函数 " + name + " 未在 kitFiles 定义"
	}
	if evidence == "" {
		return "shell", "函数 " + name + " 无调用方（kitFiles+示例窗范围）"
	}
	return "implemented", evidence
}

// exampleFiles lists non-test sources of the component window（函数/回调型
// API 的原子验证消费者）。
func exampleFiles(comp string) []string {
	matches, _ := filepath.Glob(filepath.Join("examples", "kit", comp, "*.go"))
	var out []string
	for _, m := range matches {
		if !strings.HasSuffix(m, "_test.go") {
			out = append(out, m)
		}
	}
	return out
}

// structFieldRe matches "Struct.Field" kit annotations (通用结构字段面).
var structFieldRe = regexp.MustCompile(`^[A-Z][A-Za-z0-9]*\.[A-Za-z]`)

func cmdAPIAudit(args []string) int {
	var comp, specPath string
	i := 0
	for i < len(args) {
		switch args[i] {
		case "--component":
			comp, i = args[i+1], i+1
		case "--spec":
			specPath, i = args[i+1], i+1
		}
		i++
	}
	if comp == "" {
		fmt.Fprintln(os.Stderr, "usage: spectools api-audit --component <name> [--spec path]")
		return 2
	}
	if specPath == "" {
		specPath = filepath.Join("examples", "kit", comp, "spec.json")
	}
	raw, err := os.ReadFile(specPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	var spec struct {
		API []struct {
			Name string `json:"name"`
			Kit  string `json:"kit"`
		} `json:"api"`
		Implementation struct {
			KitFiles []string `json:"kitFiles"`
		} `json:"implementation"`
		Differences []struct {
			ID       string `json:"id"`
			Item     string `json:"item"`
			Official string `json:"official"`
			Kit      string `json:"kit"`
			Why      string `json:"why"`
		} `json:"differences"`
		Benchmark struct {
			Gaps []string `json:"gaps"`
		} `json:"benchmark"`
	}
	if err := json.Unmarshal(raw, &spec); err != nil {
		fmt.Fprintln(os.Stderr, "spec parse:", err)
		return 2
	}

	// props struct 字段面（kitFiles 里主 Props + config struct，AST 解析）。
	// 多 props 文件组件（如 icon: IconProps + IconCardProps）：逐文件找主
	// struct，取命中者（旧实现取最后一个 _props.go 会误中副组件）。
	var propsCandidates []string
	var implFiles []string
	for _, kf := range spec.Implementation.KitFiles {
		if _, err := os.Stat(kf); err != nil {
			continue
		}
		if strings.HasSuffix(kf, "_test.go") {
			continue
		}
		if strings.HasSuffix(kf, "_props.go") {
			propsCandidates = append(propsCandidates, kf)
		}
		implFiles = append(implFiles, kf) // props 文件也在内：字段在归一化/派生里的内部消费是真实消费
	}
	if len(propsCandidates) == 0 {
		fmt.Fprintln(os.Stderr, "no *_props.go in kitFiles")
		return 2
	}

	// 找主 Props struct（名字 = 组件名 Pascalcased + "Props"）与 config structs。
	main := pascal(comp) + "Props"
	var propsPath string
	var propsSrc []byte
	var mainFields []string
	for _, c := range propsCandidates {
		src, _ := os.ReadFile(c)
		if f := structFields(string(src), main); f != nil {
			propsPath, propsSrc, mainFields = c, src, f
			break
		}
	}
	if propsPath == "" {
		fmt.Fprintf(os.Stderr, "struct %s not found in any of %v\n", main, propsCandidates)
		return 2
	}
	fset := token.NewFileSet()
	pf, _ := parser.ParseFile(fset, propsPath, propsSrc, 0)
	// allStructs: props 文件全部导出 struct（组件家族多 Props：Tag/
	// CheckableTag/CheckableTagGroup/CheckableTagOption 等，2026-11-22 泛化）。
	allStructs := map[string][]string{}
	ast.Inspect(pf, func(n ast.Node) bool {
		ts, ok := n.(*ast.TypeSpec)
		if !ok || !ts.Name.IsExported() {
			return true
		}
		st, ok := ts.Type.(*ast.StructType)
		if !ok {
			return true
		}
		var names []string
		for _, fl := range st.Fields.List {
			for _, id := range fl.Names {
				if id.IsExported() {
					names = append(names, id.Name)
				}
			}
		}
		allStructs[ts.Name.Name] = names
		return true
	})
	// 语义宿主泛化（2026-11-22）：implFiles（state/render/widget 等非 props
	// 文件）的导出 struct 字段 + 方法也入消费链面——宿主控制面（如
	// ModalHostInstance.Depth()/Entries()）是真实消费，不宜误标 unknown。
	for _, f := range implFiles {
		if f == propsPath {
			continue
		}
		src, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		pf2, _ := parser.ParseFile(fset, f, src, 0)
		ast.Inspect(pf2, func(n ast.Node) bool {
			ts, ok := n.(*ast.TypeSpec)
			if !ok || !ts.Name.IsExported() {
				return true
			}
			if st, okS := ts.Type.(*ast.StructType); okS {
				var names []string
				for _, fl := range st.Fields.List {
					for _, id := range fl.Names {
						if id.IsExported() {
							names = append(names, id.Name)
						}
					}
				}
				allStructs[ts.Name.Name] = append(allStructs[ts.Name.Name], names...)
			}
			return true
		})
		ast.Inspect(pf2, func(n ast.Node) bool {
			fd, ok := n.(*ast.FuncDecl)
			if !ok || fd.Recv == nil || !fd.Name.IsExported() {
				return true
			}
			if len(fd.Recv.List) == 0 {
				return true
			}
			star, okS := fd.Recv.List[0].Type.(*ast.StarExpr)
			if !okS {
				return true
			}
			ident, okI := star.X.(*ast.Ident)
			if !okI || !ident.IsExported() {
				return true
			}
			allStructs[ident.Name] = append(allStructs[ident.Name], fd.Name.Name)
			return true
		})
	}
	configFields := map[string][]string{} // 属性访问名 → 字段（嵌套 config）
	ast.Inspect(pf, func(n ast.Node) bool {
		ts, ok := n.(*ast.TypeSpec)
		if !ok || !strings.HasSuffix(ts.Name.Name, "Props") && !strings.HasSuffix(ts.Name.Name, "Copyable") &&
			!strings.HasSuffix(ts.Name.Name, "Editable") && !strings.HasSuffix(ts.Name.Name, "Ellipsis") {
			return true
		}
		st, ok := ts.Type.(*ast.StructType)
		if !ok || ts.Name.Name == main {
			return true
		}
		var names []string
		for _, fl := range st.Fields.List {
			for _, id := range fl.Names {
				if id.IsExported() {
					names = append(names, id.Name)
				}
			}
		}
		configFields[ts.Name.Name] = names
		return false
	})

	// 差异/缺口文本（absent 核对源）。
	diffText := ""
	for _, d := range spec.Differences {
		diffText += d.ID + " " + d.Item + " " + d.Official + " " + d.Kit + " " + d.Why + " "
	}
	gapText := strings.Join(spec.Benchmark.Gaps, " ")
	hasDiff := func(id string) bool { return strings.Contains(diffText, id) }
	absentRecorded := func(name string) bool {
		return strings.Contains(diffText, name) || strings.Contains(gapText, name)
	}

	rep := &apiAuditReport{Component: comp, Spec: specPath}
	lower := strings.ToLower
	fieldByLower := map[string]string{}
	for _, f := range mainFields {
		fieldByLower[lower(f)] = f
	}
	configByLower := map[string]string{} // 属性访问名 → struct 名（TypographyCopyable→Copyable）
	for cf := range configFields {
		attr := strings.TrimPrefix(cf, pascal(comp))
		configByLower[lower(attr)] = cf
	}

	red := 0
	for _, row := range spec.API {
		r := apiAuditRow{Name: row.Name, Kit: row.Kit}
		kit := strings.TrimSpace(row.Kit)
		switch {
		case kit == "":
			r.State = "unannotated"
			r.Note = "kit 标注缺失（轮次未完成）"
		case strings.HasPrefix(kit, "diff:"):
			id := strings.TrimPrefix(kit, "diff:")
			if hasDiff(id) {
				r.State = "diff"
				r.Note = "挂 " + id
			} else {
				r.State = "shell" // absent 差异未挂 = 红（借 shell 桶计红）
				r.Note = "DIFF " + id + " 不在 differences"
			}
		case strings.HasPrefix(lower(kit), "absent"):
			if absentRecorded(row.Name) {
				r.State = "absent"
			} else {
				r.State = "shell"
				r.Note = "absent 未在 differences/gaps 记载"
			}
		case strings.HasPrefix(kit, "Func."):
			// 包级函数 API（createFromIconfontCN/getTwoToneColor 等）：
			// 定义存在 + 调用方（kitFiles 或本组件示例窗——函数型 API 的
			// 消费证据=接线调用，示例窗是原子验证消费者）。
			seg := kit[len("Func."):]
			name := strings.FieldsFunc(seg, func(r rune) bool { return r == '(' || r == ' ' || r == '/' || r == ',' })[0]
			r.State, r.Evidence = funcConsumed(implFiles, comp, name)
		case strings.Contains(kit, "Options."):
			// 配置结构字段（IconfontOptions.Sources 等）：消费链 grep
			// （.Field 命中即消费；字段不存在则无命中=shell，自校验）。
			seg := kit[strings.Index(kit, "Options.")+len("Options."):]
			field := strings.FieldsFunc(seg, func(r rune) bool { return r == '(' || r == ' ' || r == '/' || r == ',' })[0]
			consumed, ev := consumedGrepExtra(implFiles, exampleFiles(comp), field)
			r.State = tri(consumed)
			r.Evidence = ev
		case structFieldRe.MatchString(kit):
			// Struct.Field 通用面："Props.X"=主 Props 别名；"CheckableTagProps.X"/
			// "CheckableTagOption.X"=props 文件任意导出 struct（组件家族）。
			dot := strings.Index(kit, ".")
			structName := kit[:dot]
			fields := mainFields
			if structName != "Props" {
				var okS bool
				fields, okS = allStructs[structName]
				if !okS {
					r.State = "unknown-field"
					r.Note = "struct " + structName + " 不在 props 文件"
					break
				}
			}
			fieldByLowerS := map[string]string{}
			for _, f := range fields {
				fieldByLowerS[lower(f)] = f
			}
			seg := kit[dot+1:]
			seg = strings.FieldsFunc(seg, func(r rune) bool { return r == '(' || r == ' ' || r == '/' || r == ',' })[0]
			parts := strings.Split(seg, ".")
			field := parts[0]
			// 两段形态（Props.<Config>.<Sub>）优先走 config 子字段检测——主
			// config 属性（如 Ellipsis）整体有消费不代表子字段（OnEllipsis）
			// 有消费，先查子字段才能抓住假绿。
			if len(parts) > 1 {
				if cf, ok2 := configByLower[lower(parts[0])]; ok2 {
					field = parts[1]
					r.Evidence = "config " + cf + "." + field
					consumed, ev := consumedGrep(implFiles, cf+"."+field)
					if !consumed {
						// config 字段解构消费（in.props.Editable 下 OnStart 直接读）——退一层查裸名
						consumed, ev = consumedGrepExtra(implFiles, exampleFiles(comp), field)
					}
					r.State = tri(consumed)
					r.Evidence = ev
					break
				}
			}
			if _, ok := fieldByLowerS[lower(field)]; !ok {
				r.State = "unknown-field"
				r.Note = "标注字段 " + field + " 不在 " + structName
			} else {
				consumed, ev := consumedGrepExtra(implFiles, exampleFiles(comp), field)
				r.State = tri(consumed)
				r.Evidence = ev
			}
		default:
			r.State = "unannotated"
			r.Note = "kit 标注格式未识别（约定：Props.X / absent / diff:DIFF-x）"
		}
		switch r.State {
		case "implemented":
			rep.Summary.Implemented++
		case "diff":
			rep.Summary.Diff++
		case "absent":
			rep.Summary.Absent++
		case "shell":
			rep.Summary.Shell++
			red++
		case "unknown-field":
			rep.Summary.Unknown++
			red++
		case "unannotated":
			rep.Summary.Unannotated++
			red++
		}
		rep.Rows = append(rep.Rows, r)
	}
	rep.Summary.Red = red
	rep.OK = red == 0

	out, _ := json.MarshalIndent(rep, "", "  ")
	fmt.Println(string(out))
	return red
}

func tri(consumed bool) string {
	if consumed {
		return "implemented"
	}
	return "shell"
}

func pascal(s string) string {
	// 缩写词白名单：组件名里的连字符分段若是常见首字母缩写，整体大写
	// （qr-code → QRCodeProps，与实现 struct 命名一致）。
	acronyms := map[string]string{"qr": "QR", "ui": "UI", "id": "ID", "url": "URL"}
	parts := strings.Split(s, "-")
	for i, p := range parts {
		if p == "" {
			continue
		}
		if up, ok := acronyms[strings.ToLower(p)]; ok {
			parts[i] = up
			continue
		}
		parts[i] = strings.ToUpper(p[:1]) + p[1:]
	}
	return strings.Join(parts, "")
}

var _ = sort.Strings

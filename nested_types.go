package gormcngen

import (
	"bytes"
	"go/ast"
	"go/build"
	"go/format"
	"go/parser"
	"go/token"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"

	"github.com/yylego/erero"
	"github.com/yylego/gormcngen/internal/utils"
	"github.com/yylego/rese"
	"github.com/yylego/syntaxgo/syntaxgo_astnode"
	"github.com/yylego/syntaxgo/syntaxgo_search"
)

// nestedTypeComment sits above each shared type that gormcngen writes, Configs.Gen updates and removes just the types with it
// nestedTypeComment 写在生成的每个共用类型上方，Configs.Gen 只更新、只移除带这行注释的类型
const nestedTypeComment = "// GORMCNGEN: nested columns. DO NOT EDIT."

// nestedType is a shared type of the batch, such as ModelColumns
// nestedType 是同一批里共用的类型，如 ModelColumns
type nestedType struct {
	name       string       // Name of the type // 类型名
	structType reflect.Type // Go type of the embedded field that it stands in place of // 对应的嵌入字段的 Go 类型
	fieldPath  string       // Struct field it comes from, shown in conflict messages // 来自模型的哪个字段，冲突报错时写明
	code       string       // Code of the type // 类型的代码
}

// findNestedTypes finds the shared types that gormcngen wrote into the file
// findNestedTypes 找出文件里由生成器写入的共用类型
func findNestedTypes(file *ast.File) map[string]*ast.GenDecl {
	oldTypes := map[string]*ast.GenDecl{}
	for _, node := range file.Decls {
		block, ok := node.(*ast.GenDecl)
		if !ok || block.Tok != token.TYPE || block.Lparen.IsValid() || block.Doc == nil {
			continue
		}
		if len(block.Doc.List) != 1 || block.Doc.List[0].Text != nestedTypeComment {
			continue
		}
		oldTypes[block.Specs[0].(*ast.TypeSpec).Name.Name] = block
	}
	return oldTypes
}

// nestedTypeNode spans the type and the comment above it
// nestedTypeNode 覆盖类型声明和它上方的注释
func nestedTypeNode(block *ast.GenDecl) ast.Node {
	return syntaxgo_astnode.NewNode(block.Doc.Pos(), block.End())
}

// findUsedTypes gives the names of the old shared types that remain in use in the files, leaving out the code that this batch replaces.
// A shared type can hold a second one, so the types used inside a used type count too.
//
// findUsedTypes 给出除了这一批要替换的代码以外，这些文件仍在使用的旧共用类型的名字。
// 共用类型里可以再含共用类型，所以在用的类型里面用到的也算在用。
func findUsedTypes(files map[string]*ast.File, oldTypes map[string]*ast.GenDecl, replaced map[ast.Node]bool) map[string]bool {
	oldNodes := map[ast.Node]bool{}
	for _, block := range oldTypes {
		oldNodes[block] = true
	}
	used := map[string]bool{}
	var visit func(ast.Node) bool
	visit = func(node ast.Node) bool {
		if replaced[node] || oldNodes[node] {
			return false
		}
		if ident, ok := node.(*ast.Ident); ok {
			if block := oldTypes[ident.Name]; block != nil && !used[ident.Name] {
				used[ident.Name] = true
				ast.Inspect(block.Specs[0].(*ast.TypeSpec).Type, visit)
			}
		}
		return true
	}
	for _, file := range files {
		ast.Inspect(file, visit)
	}
	return used
}

// checkSameColumns checks that updating a shared type leaves its columns unchanged, since a columns struct outside the batch uses it too:
// a column added here would get no name in that struct and come out blank in the SQL.
//
// checkSameColumns 检查更新共用类型时它的列没有变，因为批次以外的列结构体也在用它：
// 在这里新增的列，在那个结构体里得不到列名，写进 SQL 就是空的。
func checkSameColumns(source []byte, block *ast.GenDecl, nested nestedType) {
	oldCode := rese.V1(format.Source(syntaxgo_astnode.GetCode(source, block)))
	newCode := rese.V1(format.Source([]byte(nested.code)))
	if !bytes.Equal(bytes.TrimSpace(oldCode), bytes.TrimSpace(newCode)) {
		panic(erero.Errorf("nested columns type %s at %s changes while a columns struct outside the batch uses it, put those models into one batch", nested.name, nested.fieldPath))
	}
}

// checkNestedTypeNames checks the shared type names against the columns structs of the batch and the declarations in the output package
// checkNestedTypeNames 检查共用类型的名字是否与这一批的列结构体、输出包里已有的声明冲突
func checkNestedTypeNames(path string, files map[string]*ast.File, nestedTypes map[string]nestedType, oldTypes map[string]*ast.GenDecl, columnTypes map[string]bool) {
	for name := range columnTypes {
		if oldTypes[name] != nil {
			panic(erero.Errorf("columns type %s conflicts with an existing nested columns type in %s", name, path))
		}
		if nested, ok := nestedTypes[name]; ok {
			panic(erero.Errorf("nested columns type %s at %s conflicts with a root columns type", name, nested.fieldPath))
		}
	}

	check := func(name string, path string) {
		if nested, ok := nestedTypes[name]; ok {
			panic(erero.Errorf("nested columns type %s at %s conflicts with a declaration in %s", name, nested.fieldPath, path))
		}
	}
	for _, path := range slices.Sorted(maps.Keys(files)) {
		for _, node := range files[path].Decls {
			switch block := node.(type) {
			case *ast.FuncDecl:
				if block.Recv == nil {
					check(block.Name.Name, path)
				}
			case *ast.GenDecl:
				for _, spec := range block.Specs {
					switch spec := spec.(type) {
					case *ast.TypeSpec:
						if oldTypes[spec.Name.Name] != block {
							check(spec.Name.Name, path)
						}
					case *ast.ValueSpec:
						for _, name := range spec.Names {
							check(name.Name, path)
						}
					case *ast.ImportSpec:
						if spec.Name != nil {
							check(spec.Name.Name, path)
						} else {
							check(utils.PackageNameOfPath(rese.C1(strconv.Unquote(spec.Path.Value))), path)
						}
					}
				}
			}
		}
	}
}

// checkNestedTypeQualifiers checks the shared type names against the package names that the column types use, before the imports get added
// checkNestedTypeQualifiers 在添加导入声明之前，检查共用类型的名字是否与列类型用到的包名冲突
func checkNestedTypeQualifiers(source []byte, nestedTypes map[string]nestedType) {
	file := rese.P1(parser.ParseFile(token.NewFileSet(), "", source, parser.SkipObjectResolution))
	for _, spec := range syntaxgo_search.FindTypes(file) {
		ast.Inspect(spec.Type, func(node ast.Node) bool {
			access, ok := node.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			if pkg, ok := access.X.(*ast.Ident); ok {
				if nested, ok := nestedTypes[pkg.Name]; ok {
					panic(erero.Errorf("nested columns type %s at %s conflicts with a package name in the generated columns", nested.name, nested.fieldPath))
				}
			}
			return true
		})
	}
}

// readPackageFiles parses the files of the output package, reusing the ones in parsed, so the nodes to be replaced can be recognized
// readPackageFiles 解析输出包里的各个文件，已经解析过的直接沿用，这样仍能认出即将替换的节点
func readPackageFiles(path string, parsed map[string]*ast.File) map[string]*ast.File {
	target := parsed[path]
	files := map[string]*ast.File{path: target}
	root := filepath.Dir(path)
	for _, item := range rese.V1(os.ReadDir(root)) {
		filePath := filepath.Join(root, item.Name())
		if item.IsDir() || filepath.Ext(item.Name()) != ".go" || filePath == path {
			continue
		}
		file := parsed[filePath]
		if file == nil {
			if !rese.V1(build.Default.MatchFile(root, item.Name())) {
				continue
			}
			file = rese.P1(parser.ParseFile(token.NewFileSet(), filePath, nil, parser.SkipObjectResolution))
		}
		if file.Name.Name == target.Name.Name {
			files[filePath] = file
		}
	}
	return files
}

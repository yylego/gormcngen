package gormcngen

import (
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/yylego/erero"
	"github.com/yylego/gormcngen/internal/utils"
	"github.com/yylego/rese"
)

// readPackageTypes gives the names of the types that the package of the output file declares, test files and files behind build constraints included.
// readPackageTypes 给出输出文件所在的包里声明的类型名，测试文件和带构建约束的文件也算在内。
func readPackageTypes(path string, pkgName string) map[string]bool {
	declared := map[string]bool{}
	root := filepath.Dir(path)
	for _, item := range rese.V1(os.ReadDir(root)) {
		name := item.Name()
		if item.IsDir() || filepath.Ext(name) != ".go" || strings.HasPrefix(name, "_") || strings.HasPrefix(name, ".") {
			continue
		}
		file := rese.P1(parser.ParseFile(token.NewFileSet(), filepath.Join(root, name), nil, parser.SkipObjectResolution))
		if file.Name.Name != pkgName {
			continue
		}
		for _, node := range file.Decls {
			if block, ok := node.(*ast.GenDecl); ok {
				for _, spec := range block.Specs {
					if typeSpec, ok := spec.(*ast.TypeSpec); ok {
						declared[typeSpec.Name.Name] = true
					}
				}
			}
		}
	}
	return declared
}

// staleMethod is a generated method of a struct that the package does not declare anymore, e.g. the struct has a new name
// staleMethod 是模型改名或删除后剩下的生成方法，包里已经没有声明这个模型
type staleMethod struct {
	node       *ast.FuncDecl // The method // 方法的声明
	structName string        // Name of the struct in the recv // 接收者里的模型名
	columnType string        // Name of the columns struct that it returns // 返回的列结构体名字
}

// findStaleMethods finds the Columns() and TableColumns() methods whose struct is not in declared.
// findStaleMethods 找出模型不在 declared 里的 Columns() 和 TableColumns() 方法。
func findStaleMethods(file *ast.File, declared map[string]bool) []staleMethod {
	var methods []staleMethod
	for _, node := range file.Decls {
		method, ok := node.(*ast.FuncDecl)
		if !ok || method.Recv == nil || (method.Name.Name != "Columns" && method.Name.Name != "TableColumns") {
			continue
		}
		structName := resolveReferencedName(method.Recv)
		if structName == "" || declared[structName] {
			continue
		}
		// The generated methods return the columns struct with the struct name in front, a handwritten one with a different result stays in place
		// 生成的方法返回以模型命名的列结构体，返回值不同的是手写的，保留
		columnType := resolveReferencedName(method.Type.Results)
		if columnType != structName+columnsSuffix && columnType != utils.ConvertToUnexportable(structName)+columnsSuffix {
			continue
		}
		methods = append(methods, staleMethod{
			node:       method,
			structName: structName,
			columnType: columnType,
		})
	}
	return methods
}

// resolveReferencedName gives Name when the list holds just one *Name, otherwise blank
// resolveReferencedName 列表里只有一个 *Name 时给出 Name，否则为空
func resolveReferencedName(fields *ast.FieldList) string {
	if fields.NumFields() != 1 {
		return ""
	}
	if reference, ok := fields.List[0].Type.(*ast.StarExpr); ok {
		if ident, ok := reference.X.(*ast.Ident); ok {
			return ident.Name
		}
	}
	return ""
}

// resolveBlock gives the whole declaration when the spec is alone in it, so the keyword goes too, otherwise just the spec
// resolveBlock 声明里只有这一项时给出整个声明，连同关键字一起移除；同组还有其他项时只给出这一项
func resolveBlock(file *ast.File, spec ast.Spec) ast.Node {
	for _, node := range file.Decls {
		if block, ok := node.(*ast.GenDecl); ok && len(block.Specs) == 1 && block.Specs[0] == spec {
			return block
		}
	}
	return spec
}

// checkPackageNames checks that the import paths of one output file have distinct package names, since the generated code refers to types through these names.
// checkPackageNames 检查同一个输出文件的各条导入路径包名互不相同，因为生成的代码靠包名引用类型。
func checkPackageNames(path string, pkgNames map[string]string) {
	name2path := make(map[string]string, len(pkgNames))
	for _, pkgPath := range slices.Sorted(maps.Keys(pkgNames)) {
		name := pkgNames[pkgPath]
		if previous, ok := name2path[name]; ok {
			panic(erero.Errorf("columns in %s use two packages named %s: %s and %s, one file can import just one of them", path, name, previous, pkgPath))
		}
		name2path[name] = pkgPath
	}
}

// findStaleImports finds the imports whose package name now belongs to a different import path, as happens once a field type moves to a new path.
// It panics when the code that remains in the file uses the old import too, since one name can not mean both.
//
// findStaleImports 找出包名已经改由另一条导入路径使用的导入声明，字段类型所在的包换了路径时就会这样。
// 文件里保留的代码仍在使用旧的导入时 panic，因为一个名字不能同时代表两个包。
func findStaleImports(path string, file *ast.File, pkgNames map[string]string, replaced []ast.Node) []ast.Node {
	name2path := make(map[string]string, len(pkgNames))
	for pkgPath, name := range pkgNames {
		name2path[name] = pkgPath
	}
	var blocks []ast.Node
	for _, spec := range file.Imports {
		oldPath := rese.C1(strconv.Unquote(spec.Path.Value))
		name := utils.PackageNameOfPath(oldPath)
		if spec.Name != nil {
			name = spec.Name.Name
		}
		newPath, ok := name2path[name]
		if !ok || newPath == oldPath {
			continue
		}
		if isPackageUsed(file, name, replaced) {
			panic(erero.Errorf("package name %s in %s changes from %s to %s while code outside the batch uses it, put those structs into one batch", name, path, oldPath, newPath))
		}
		blocks = append(blocks, resolveBlock(file, spec))
	}
	return blocks
}

// isPackageUsed checks if code refers to the package name, leaving out the blocks that this batch replaces
// isPackageUsed 检查除了这一批要替换的代码块以外，是否还有代码引用这个包名
func isPackageUsed(file *ast.File, pkgName string, replaced []ast.Node) bool {
	used := false
	ast.Inspect(file, func(node ast.Node) bool {
		if node == nil || used {
			return false
		}
		if slices.ContainsFunc(replaced, func(block ast.Node) bool {
			return block.Pos() <= node.Pos() && node.End() <= block.End()
		}) {
			return false
		}
		if access, ok := node.(*ast.SelectorExpr); ok {
			if ident, ok := access.X.(*ast.Ident); ok && ident.Name == pkgName {
				used = true
			}
		}
		return true
	})
	return used
}

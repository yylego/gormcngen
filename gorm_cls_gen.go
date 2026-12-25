// Package gormcngen generates type-safe column structs and Columns() methods from GORM models
// Supports embedded fields, custom tags, and field names in native languages
// Running it again updates the generated code in place, and removes the code of structs that are gone
//
// gormcngen: 从 GORM 模型生成类型安全的列结构体和 Columns() 方法
// 支持嵌入字段、自定义标签和母语字段名
// 再次运行时原地更新生成的代码，并移除已经不存在的模型的代码
package gormcngen

import (
	"errors"
	"go/ast"
	"go/build/constraint"
	"go/parser"
	"go/token"
	"go/types"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"

	"github.com/yylego/done"
	"github.com/yylego/erero"
	"github.com/yylego/formatgo"
	"github.com/yylego/gormcngen/internal/utils"
	"github.com/yylego/gormcnm"
	"github.com/yylego/must"
	"github.com/yylego/rese"
	"github.com/yylego/sortx"
	"github.com/yylego/syntaxgo/syntaxgo_ast"
	"github.com/yylego/syntaxgo/syntaxgo_astnode"
	"github.com/yylego/syntaxgo/syntaxgo_search"
	"github.com/yylego/zaplog"
	"go.uber.org/zap"
)

// CodeGenerationConfig holds one generation batch: the schemas, the output paths and the settings of the generated files
// CodeGenerationConfig 保存一批生成任务：各个 schema、输出路径和生成文件的设置
type CodeGenerationConfig struct {
	schemas          []*SchemaConfig         // Schema configurations used in code generation // 用于代码生成的 schema 配置
	methodOutputPath string                  // Output path of generated method code // 生成方法代码的输出路径
	structOutputPath string                  // Output path of generated struct code // 生成结构体代码的输出路径
	generatedFromPos string                  // Position where code generation was triggered // 代码生成的触发位置
	goBuildDirective string                  // Go build directive at file top (e.g. "!gormcngen_generate") // 文件顶部的 go 构建指令
	nestedTypeNames  map[reflect.Type]string // Shared type names, see WithNestedTypeNames // 共用类型的名字，见 WithNestedTypeNames
}

// NewCodeGenerationConfig creates a new instance of CodeGenerationConfig
// Initializes configuration with provided schema definitions used in code generation
// Returns a configured instance, which is then used to set method and struct output paths
//
// NewCodeGenerationConfig 创建一个新的 CodeGenerationConfig 实例
// 使用提供的 schema 定义初始化代码生成配置
// 返回一个已配置的实例，准备进行方法和结构体路径指定
func NewCodeGenerationConfig(schemas []*SchemaConfig) *CodeGenerationConfig {
	return &CodeGenerationConfig{
		schemas:          schemas,
		methodOutputPath: "",
		structOutputPath: "",
		generatedFromPos: utils.GetGenPosFuncMark(1), // The position that invokes this function, shown in the file heading // 调用这个函数的位置，写在生成文件的头部
		goBuildDirective: DirectiveSkipGenerate,      // Default to skip compilation during code generation // 默认在代码生成时跳过编译
		nestedTypeNames:  map[reflect.Type]string{},  // Default to no shared types, each group stays inline // 默认没有共用类型，各个分组保持内联
	}
}

// Configs is an alias of CodeGenerationConfig, used in code generation tasks
// Configs 是 CodeGenerationConfig 的别名，用于代码生成任务
type Configs = CodeGenerationConfig

// NewConfigs initializes a Configs instance based on provided models and options.
// NewConfigs 根据提供的模型和选项初始化 Configs 实例
func NewConfigs(models []any, options *Options, outputPath string) *Configs {
	schemas := make([]*SchemaConfig, 0, len(models))
	for _, object := range models {
		schemas = append(schemas, NewSchemaConfig(object, options)) // Convert models into schema configurations. // 将模型转化为 Schema 配置
	}
	return NewCodeGenerationConfig(schemas).
		WithMethodOutputPath(outputPath).
		WithStructOutputPath(outputPath).
		WithGeneratedFromPos(utils.GetGenPosFuncMark(1))
}

// WithMethodOutputPath specifies the output path of generated method code
// Configures where Columns() methods are written during code generation, a missing file gets created
// Returns the configuration instance, enabling method chaining
//
// WithMethodOutputPath 指定生成方法代码的输出路径
// 配置 Columns() 方法在代码生成过程中的写入位置，文件不存在时自动创建
// 返回配置实例以支持方法链式调用
func (cfg *Configs) WithMethodOutputPath(path string) *Configs {
	cfg.methodOutputPath = path
	return cfg
}

// WithStructOutputPath specifies the output path of generated struct code
// Configures where column struct definitions are written during code generation, a missing file gets created
// Returns the configuration instance, enabling method chaining
//
// WithStructOutputPath 指定生成结构体代码的输出路径
// 配置列结构体定义在代码生成过程中的写入位置，文件不存在时自动创建
// 返回配置实例以支持方法链式调用
func (cfg *Configs) WithStructOutputPath(path string) *Configs {
	cfg.structOutputPath = path
	return cfg
}

// WithNestedTypeNames gives the groups of WithNestedColumns(true) named types that the whole batch shares, e.g. ModelColumns in place of inline structs.
// The map goes from the Go type of the embedded field to the type name, gorm.Model and *gorm.Model count as two types; each group outside the map remains inline.
//
// WithNestedTypeNames 给 WithNestedColumns(true) 的分组配上整批共用的具名类型，如用 ModelColumns 代替内联结构体。
// map 的键是嵌入字段的 Go 类型，值是类型名，gorm.Model 和 *gorm.Model 算两种类型；没登记的分组保持内联。
func (cfg *Configs) WithNestedTypeNames(names map[reflect.Type]string) *Configs {
	nestedTypeNames := make(map[reflect.Type]string, len(names))
	for typ, name := range names {
		must.OK(typ)
		must.True(token.IsIdentifier(name))
		must.Diff(name, "_")
		must.Diff(name, "init")
		must.Zero(types.Universe.Lookup(name)) // Names such as string and error come with Go itself // string、error 这类名字由 Go 自带
		nestedTypeNames[typ] = name
	}
	cfg.nestedTypeNames = nestedTypeNames
	return cfg
}

// WithGeneratedFromPos sets custom source location info in generated files
// NewConfigs records the position where it gets called, so use this just to replace that position
// Pass blank string to disable source location info
// Pass non-blank string to show custom location info in generated file headings
//
// WithGeneratedFromPos 为生成文件设置自定义源位置信息
// NewConfigs 已自动记下调用它的位置，只在要改写时才需要调用本方法
// 传入空字符串禁用源位置显示
// 传入非空字符串在生成文件头部显示自定义位置信息
func (cfg *Configs) WithGeneratedFromPos(generatedFromPos string) *Configs {
	cfg.generatedFromPos = generatedFromPos
	return cfg
}

// WithGoBuildDirective sets the go:build directive at the top of generated files
// Pass non-blank string to add "//go:build {directive}" line at file top
// Use "!gormcngen_generate" to skip compilation during code generation
// Run "go test -tags=gormcngen_generate" to regenerate once the models change
//
// WithGoBuildDirective 设置生成文件顶部的 go:build 指令
// 传入非空字符串在文件顶部添加 "//go:build {directive}" 行
// 使用 "!gormcngen_generate" 在代码生成时跳过编译
// 运行 "go test -tags=gormcngen_generate" 在模型变更后生成代码
func (cfg *Configs) WithGoBuildDirective(goBuildDirective string) *Configs {
	cfg.goBuildDirective = goBuildDirective
	return cfg
}

// WithNoBuildDirective clears the go:build directive so generated files have no build constraint
// Use this when you don't want the default "!gormcngen_generate" directive in generated files
//
// WithNoBuildDirective 清除 go:build 指令，使生成的文件没有构建约束
// 当不需要默认的 "!gormcngen_generate" 指令时使用此方法
func (cfg *Configs) WithNoBuildDirective() *Configs {
	cfg.goBuildDirective = ""
	return cfg
}

// Generate works the same as Gen
// Generate 与 Gen 相同
func (cfg *Configs) Generate() {
	cfg.Gen()
}

// Gen writes the columns structs and methods of the batch into the output files
// Code of these structs that the files have gets updated in place, new code goes to the end of the file
// Code of a struct that the package does not declare anymore gets removed, code of the remaining structs outside the batch stays
// When something conflicts it panics before the first write, leaving the files unchanged
//
// Gen 把这一批模型的列结构体和方法写进输出文件
// 文件里已有这些模型的代码时原地更新，新的代码追加到文件末尾
// 包里已经不再声明的模型，它的代码会移除；批次以外、仍然存在的模型，它的代码保留
// 遇到冲突时在写第一个文件之前 panic，各个文件保持原样
func (cfg *Configs) Gen() {
	if len(cfg.nestedTypeNames) != 0 && !slices.ContainsFunc(cfg.schemas, func(schemaConfig *SchemaConfig) bool {
		return schemaConfig.options.nestedColumns
	}) {
		panic(erero.New("WithNestedTypeNames(names) needs WithNestedColumns(true) in the options"))
	}

	// Define the elementType struct to store information about code blocks that need editing. // 定义 elementType 结构体，用于存储需要编辑的代码块信息
	type elementType struct {
		sourcePath     string            // Path to the source file containing the code block // 源文件路径
		astNode        ast.Node          // AST node representing the code block // 代码块对应的 AST 节点
		exist          bool              // Flag indicating code block existence // 标志位，指示代码块是否已存在
		newSourceBlock string            // The new content of the code block to be inserted // 新代码块内容
		pkgNames       map[string]string // Import paths needed, each with its package name // 需要的导入路径，以及各自的包名
	}

	// determine the position-sequence of new code blocks. // 确定新增代码块的顺序位置。
	var newCodeSequence int

	// Create a slice to store elements that need edits. // 创建一个切片，用于存储所有需要编辑的元素
	var editingElements = make([]*elementType, 0, len(cfg.schemas)*3)

	// addEditingElement updates the block when it exists, otherwise appends it as a new block at the end of the file
	// addEditingElement 代码块已存在时更新它，否则作为新代码块追加到文件末尾
	addEditingElement := func(path string, astNode ast.Node, exist bool, newSourceBlock string, pkgNames map[string]string) {
		if !exist {
			newCodeSequence++
			astNode = syntaxgo_astnode.NewNode(token.Pos(newCodeSequence), 0)
		}
		editingElements = append(editingElements, &elementType{
			sourcePath:     path,
			astNode:        astNode,
			exist:          exist,
			newSourceBlock: newSourceBlock,
			pkgNames:       pkgNames,
		})
	}

	// The files get written back once at the end, so each one gets read and parsed once and the positions remain valid across the schemas
	// 文件到最后才统一写回，所以每个文件只读取、解析一次，各个 schema 用到的位置都以它为准
	var path2source = map[string][]byte{}
	var path2astFile = map[string]*ast.File{}
	parseAstFile := func(path string, schemaConfig *SchemaConfig) *ast.File {
		if astFile, ok := path2astFile[path]; ok {
			return astFile
		}
		source := readOutputFile(path, schemaConfig.sch.ModelType)
		astFile := rese.P1(parser.ParseFile(token.NewFileSet(), path, source, parser.ParseComments))
		if isHandwritten(source, astFile) {
			panic(erero.Errorf("%s is not generated using gormcngen, check the output path", path))
		}
		path2source[path] = source
		path2astFile[path] = astFile
		return astFile
	}

	nestedTypes := map[string]nestedType{} // Shared types of the batch // 这一批的共用类型
	columnTypes := map[string]bool{}       // Names of the columns structs of the batch // 这一批的列结构体名字
	schemaNames := map[string]bool{}       // Names of the models handled up to now // 已处理过的模型名字
	var methodPath string                  // Absolute path of the method output // 方法输出文件的绝对路径
	var structPath string                  // Absolute path of the struct output // 结构体输出文件的绝对路径
	// Iterate through each schema configuration to generate the corresponding code. // 遍历每个 schema 配置，生成相应的代码
	for _, schemaConfig := range cfg.schemas {
		if schemaNames[schemaConfig.sch.Name] {
			panic(erero.Errorf("struct name %s occurs twice in the generation batch", schemaConfig.sch.Name))
		}
		schemaNames[schemaConfig.sch.Name] = true

		// Generate code of the current schema. // 生成当前 schema 的代码
		output := schemaConfig.gen(cfg.nestedTypeNames)

		// Handle method-related code logic. // 处理与方法相关的代码逻辑
		if path := cfg.methodOutputPath; path != "" {
			path = rese.V1(filepath.Abs(path))
			methodPath = path
			astFile := parseAstFile(path, schemaConfig)

			// Locate the AST definition of the method. // 查找方法的 AST 定义
			methodTypeDeclaration, ok := syntaxgo_search.FindFunctionByReceiverAndName(astFile, schemaConfig.sch.Name, schemaConfig.methodName)
			// 当函数不存在时，是否生成它。前面的当函数已存在时，就必须更新它的内容，避免剩个不维护的函数，被其他逻辑误用
			if ok || schemaConfig.options.columnsMethod {
				addEditingElement(path, methodTypeDeclaration, ok, output.methodCode, output.pkgNames)
			} else {
				zaplog.LOG.Debug("choose not gen new simple columns function so skip", zap.String("name", schemaConfig.sch.Name+"."+schemaConfig.methodName))
			}

			methodTypeDeclaration, ok = syntaxgo_search.FindFunctionByReceiverAndName(astFile, schemaConfig.sch.Name, schemaConfig.methodNameTableColumns)
			if schemaConfig.options.tableColumns {
				addEditingElement(path, methodTypeDeclaration, ok, output.tableColumnsCode, output.pkgNames)
			} else if ok && isGeneratedTableColumns(astFile, methodTypeDeclaration) {
				addEditingElement(path, methodTypeDeclaration, true, "", nil)
			}
		}

		// Handle struct-related code logic. // 处理与结构体相关的代码逻辑
		if path := cfg.structOutputPath; path != "" {
			path = rese.V1(filepath.Abs(path))
			structPath = path
			astFile := parseAstFile(path, schemaConfig)

			// Locate the AST definition of the struct. // 查找结构体的 AST 定义
			// Find the struct declaration in the AST using its name.
			structTypeDeclaration := findColumnStruct(astFile, schemaConfig.structName)
			ok := structTypeDeclaration != nil
			if !ok {
				// If the struct declaration was not found, check if we should ignore the exportable status.
				// 如果没有找到结构体声明，检查是否需要忽略导出状态
				if schemaConfig.options.matchIgnoreExportable {
					// If the struct name is not found, toggle the exportable statue of the struct name.
					// 如果结构体名称未找到，则切换结构体名称的导出性（首字母大小写）
					newStructName := utils.ToggleExportable(schemaConfig.structName)
					// If the toggled struct name differs from the first name, search again with the new name.
					// 如果切换后的结构体名称与原名称不同，使用新名称再次查找
					if newStructName != schemaConfig.structName {
						// Find the struct declaration using the new name with the toggled exportable.
						// 使用切换后的名称查找结构体声明
						structTypeDeclaration = findColumnStruct(astFile, newStructName)
						ok = structTypeDeclaration != nil
					}
				}
			}
			structCode := output.structCode
			if ok { // The located node starts at the type name, the "type" keyword in front of it stays in the file // 找到的节点从类型名开始，前面的 type 关键字留在文件里
				structCode = strings.TrimPrefix(structCode, "type ")
			}
			addEditingElement(path, structTypeDeclaration, ok, structCode, output.pkgNames)
			columnTypes[schemaConfig.structName] = true
			for _, nested := range output.nestedTypes {
				if previous, ok := nestedTypes[nested.name]; ok {
					if previous.structType != nested.structType || previous.code != nested.code {
						panic(erero.Errorf("nested columns type %s conflicts between %s and %s", nested.name, previous.fieldPath, nested.fieldPath))
					}
					continue
				}
				nestedTypes[nested.name] = nested
			}
		}
	}

	// Remove the code of the structs that the package does not declare anymore, since it refers to a missing type and breaks the build.
	// This goes on just when the package of the output file declares each struct of the batch, otherwise the declarations sit elsewhere.
	//
	// 移除已改名或删除的模型留下的代码，它引用的类型已经不存在，会让编译失败。
	// 输出文件所在的包声明了这一批的每个模型时才这样做，否则模型的声明在别处，无从判断。
	if methodPath != "" {
		methodFile := path2astFile[methodPath]
		declared := readPackageTypes(methodPath, methodFile.Name.Name)
		if !slices.ContainsFunc(cfg.schemas, func(schemaConfig *SchemaConfig) bool {
			return !declared[schemaConfig.sch.Name]
		}) {
			replaced := map[ast.Node]bool{}
			for _, elem := range editingElements {
				replaced[elem.astNode] = true
			}
			for _, method := range findStaleMethods(methodFile, declared) {
				zaplog.LOG.Debug("remove columns method of a missing struct", zap.String("name", method.structName+"."+method.node.Name.Name))
				addEditingElement(methodPath, method.node, true, "", nil)
				if structPath == "" {
					continue
				}
				structFile := path2astFile[structPath]
				if spec := findColumnStruct(structFile, method.columnType); spec != nil && !replaced[spec] {
					replaced[spec] = true // Columns() and TableColumns() lead to the same struct // Columns() 和 TableColumns() 指向同一个结构体
					addEditingElement(structPath, resolveBlock(structFile, spec), true, "", nil)
				}
			}
		}
	}

	// Handle the shared types once the whole batch is known. // 整批模型都处理完以后，再处理它们的共用类型
	if structPath != "" {
		astFile := path2astFile[structPath]
		oldTypes := findNestedTypes(astFile)
		if len(nestedTypes) != 0 || len(oldTypes) != 0 {
			replaced := map[ast.Node]bool{}
			for _, elem := range editingElements {
				if elem.exist {
					replaced[elem.astNode] = true
				}
			}
			files := readPackageFiles(structPath, path2astFile)
			checkNestedTypeNames(structPath, files, nestedTypes, oldTypes, columnTypes)

			// The columns structs outside the batch sit in this file, handwritten code that uses a shared type sits in different files
			// 批次以外的列结构体在这个文件里，用到共用类型的手写代码在别的文件里
			usedInColumns := findUsedTypes(map[string]*ast.File{structPath: astFile}, oldTypes, replaced)
			for _, name := range slices.Sorted(maps.Keys(nestedTypes)) {
				nested := nestedTypes[name]
				newCode := nestedTypeComment + "\n" + nested.code
				block := oldTypes[name]
				if block == nil {
					addEditingElement(structPath, nil, false, newCode, nil)
					continue
				}
				if usedInColumns[name] {
					checkSameColumns(path2source[structPath], block, nested)
				}
				addEditingElement(structPath, nestedTypeNode(block), true, newCode, nil)
			}

			used := findUsedTypes(files, oldTypes, replaced)
			for name, block := range oldTypes {
				if _, ok := nestedTypes[name]; !ok && !used[name] {
					addEditingElement(structPath, nestedTypeNode(block), true, "", nil)
				}
			}
		}
	}

	// Collect the imports that each file needs, and drop the old ones whose package name now belongs to a different path
	// 收集每个文件需要的导入路径，并去掉包名已经改由另一条路径使用的旧导入声明
	var path2pkgNames = map[string]map[string]string{}
	var path2replaced = map[string][]ast.Node{}
	for _, elem := range editingElements {
		if path2pkgNames[elem.sourcePath] == nil {
			path2pkgNames[elem.sourcePath] = map[string]string{}
		}
		maps.Copy(path2pkgNames[elem.sourcePath], elem.pkgNames)
		if elem.exist {
			path2replaced[elem.sourcePath] = append(path2replaced[elem.sourcePath], elem.astNode)
		}
	}
	for path, pkgNames := range path2pkgNames {
		checkPackageNames(path, pkgNames)
		for _, node := range findStaleImports(path, path2astFile[path], pkgNames, path2replaced[path]) {
			addEditingElement(path, node, true, "", nil)
		}
	}

	// Sort the elements based on existence, with existing code blocks prioritized. // 根据代码块的存在性进行排序，优先处理已存在的代码块
	sortx.SortVStable(editingElements, func(a, b *elementType) bool {
		if a.exist != b.exist {
			return a.exist // Sort existing code blocks to the front // 已存在的代码块排在前面
		} else {
			if a.exist { // If both blocks exist, place the one with subsequent line position first // 如果都已存在，优先排在后面行号更大的代码块
				return a.astNode.Pos() > b.astNode.Pos() // Position with high line count comes first // 按行号较大的排在前面
			} else { // When none of the blocks exist, maintain the creation sequence // 如果都不存在，按创建顺序排序
				return a.astNode.Pos() < b.astNode.Pos() // Keep code blocks created first at the front // 保持先创建的代码块排在前面
			}
		}
	})

	// Map file paths to corresponding source code and imports. // 将文件路径与其对应的源代码和导入包映射
	type sourceAndImportsTuple struct {
		sourceCode []byte            // Source code of the go file // 源文件的完整源代码
		pkgNames   map[string]string // Import paths needed, each with its package name // 需要的导入路径，以及各自的包名
	}

	var path2codeMap = map[string]*sourceAndImportsTuple{} // 文件路径与源代码映射

	// Initialize the mapping of each file that needs editing. // 为每个需要编辑的文件初始化映射
	for path, pkgNames := range path2pkgNames {
		path2codeMap[path] = &sourceAndImportsTuple{
			sourceCode: path2source[path], // The source code before the edits // 编辑之前的源代码
			pkgNames:   pkgNames,
		}
	}

	// Update source code of each file based on collected edit elements // 根据收集的编辑元素更新每个文件的源代码
	for _, elem := range editingElements {
		tuple := path2codeMap[elem.sourcePath]
		if elem.exist { // If the code block exists, replace it with the new content. // 如果代码块已存在，用新内容替换它
			if _, ok := elem.astNode.(*ast.TypeSpec); ok || elem.newSourceBlock == "" {
				tuple.sourceCode = syntaxgo_astnode.ChangeNodeCode(tuple.sourceCode, elem.astNode, []byte(elem.newSourceBlock))
			} else {
				tuple.sourceCode = syntaxgo_astnode.ChangeNodeCodeSetSomeNewLines(tuple.sourceCode, elem.astNode, []byte(elem.newSourceBlock), 2)
			}
		} else { // If the code block does not exist, append the new content. // 如果代码块不存在，追加新内容
			tuple.sourceCode = append(tuple.sourceCode, byte('\n'), byte('\n'))
			codeBlockBytes := []byte(elem.newSourceBlock)
			tuple.sourceCode = append(tuple.sourceCode, codeBlockBytes...)
		}
	}

	if len(nestedTypes) != 0 {
		checkNestedTypeQualifiers(path2codeMap[structPath].sourceCode, nestedTypes)
	}

	// Inject the required imports into the source code. // 将必要的导入包注入源代码
	for _, tuple := range path2codeMap {
		options := syntaxgo_ast.NewPackageImportOptions()
		options.AddPkgPaths(slices.Sorted(maps.Keys(tuple.pkgNames)))
		options.AddInferredObject(gormcnm.ColumnOperationClass{})

		tuple.sourceCode = rese.A1(options.InjectImports(tuple.sourceCode))
	}

	// Put the generated heading at the top of each file // 在每个文件开头写上生成文件头
	for _, tuple := range path2codeMap {
		tuple.sourceCode = setGeneratedHeading(tuple.sourceCode, cfg.generatedFromPos, cfg.goBuildDirective)
	}

	// Format each file before writing the first one, so code that can not be formatted leaves the files unchanged
	// 先把每个文件都格式化好再开始写，遇到格式化不通过的代码时，各个文件都保持原样
	for _, tuple := range path2codeMap {
		tuple.sourceCode = done.VAE(formatgo.FormatBytes(tuple.sourceCode)).Nice()
	}
	for absPath, tuple := range path2codeMap {
		done.Done(os.WriteFile(absPath, tuple.sourceCode, 0644))
	}
}

// readOutputFile reads the file that the code goes into; a file that does not exist yet starts with just the package clause of the struct
// readOutputFile 读取要写入代码的文件；文件还不存在时，从只有模型包声明的内容开始
func readOutputFile(path string, structType reflect.Type) []byte {
	source, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		pkgName, _, _ := strings.Cut(structType.String(), ".") // reflect puts the package name first, e.g. models.Student // reflect 在开头写包名，如 models.Student
		return []byte("package " + pkgName + "\n")
	}
	return rese.A1(source, err)
}

// isHandwritten detects handwritten content: something besides the package clause, in a file that does not start with the first line of the generated heading.
// A mistaken output path can point at such a file, e.g. models.go in place of models.gen.go, and writing into it would damage the work of someone else.
//
// isHandwritten 判断文件里是不是手写的内容：有代码或注释，而且开头不是生成文件头的第一行。
// 输出路径写错时可能正好指到这样的文件，例如把 models.gen.go 写成 models.go，往里面写就会弄坏别人写好的东西。
func isHandwritten(source []byte, astFile *ast.File) bool {
	if strings.HasPrefix(string(source), headingPrefix) {
		return false
	}
	if len(astFile.Decls) != 0 {
		return true
	}
	for _, group := range astFile.Comments {
		for _, comment := range group.List {
			if !constraint.IsGoBuild(comment.Text) { // A build constraint can go with the package clause // 包声明上面可以带构建约束
				return true
			}
		}
	}
	return false
}

// findColumnStruct locates a single type within a declaration so grouped types survive edits.
// findColumnStruct 定位单个类型声明，更新时保留同组其他类型。
func findColumnStruct(file *ast.File, name string) *ast.TypeSpec {
	for _, spec := range syntaxgo_search.FindTypes(file) {
		if spec.Name.Name == name {
			if _, ok := spec.Type.(*ast.StructType); ok {
				return spec
			}
		}
	}
	return nil
}

// isGeneratedTableColumns checks if a TableColumns() method comes from gormcngen, based on the comment inside it.
// isGeneratedTableColumns 根据方法里的注释，判断 TableColumns() 是不是生成器写的。
func isGeneratedTableColumns(file *ast.File, method *ast.FuncDecl) bool {
	for _, group := range file.Comments {
		if group.Pos() <= method.Pos() || group.Pos() >= method.End() {
			continue
		}
		for _, comment := range group.List {
			if strings.HasPrefix(comment.Text, tableColumnsComment) {
				return true
			}
		}
	}
	return false
}

// The first line of the generated heading tells that gormcngen wrote the file, the last line tells where the heading ends
// 生成文件头的第一行用来认出文件是 gormcngen 写的，最后一行用来找到文件头在哪里结束
const (
	headingPrefix = "// Code generated using gormcngen. DO NOT EDIT.\n"
	headingSuffix = "// ========== GORMCNGEN:DO-NOT-EDIT-MARKER:END =========="
)

// setGeneratedHeading puts the "DO NOT EDIT" heading at the top of the file, replacing the one of the previous generation
// When goBuildDirective is non-blank, embeds "//go:build" directive inside the comment block
// Accepts both "!tag" and "//go:build !tag" formats, auto adds prefix if missing
// Returns the source code with correct heading processing and spacing
//
// setGeneratedHeading 在文件开头写上"请勿编辑"的文件头，替换上一次生成时写的那份
// 当 goBuildDirective 非空时，在注释块中间添加 "//go:build" 指令
// 同时支持 "!tag" 和 "//go:build !tag" 两种格式，缺少前缀时自动补全
// 返回经过正确头部处理和间距的源代码
func setGeneratedHeading(sourceCode []byte, generatedFromPos string, goBuildDirective string) []byte {
	notEditComment := headingPrefix
	notEditComment += `// This file was auto generated via github.com/yylego/gormcngen` + "\n"
	if goBuildDirective != "" {
		const goBuildPrefix = "//go:build "
		if !strings.HasPrefix(goBuildDirective, goBuildPrefix) {
			notEditComment += "\n" + goBuildPrefix + goBuildDirective + "\n\n"
		} else {
			notEditComment += "\n" + goBuildDirective + "\n\n"
		}
	}
	if generatedFromPos != "" {
		notEditComment += `// Generated from: ` + generatedFromPos + "\n"
	}
	notEditComment += headingSuffix + "\n\n"

	newSource := string(sourceCode)
	if strings.HasPrefix(newSource, headingPrefix) {
		edx := strings.Index(newSource, headingSuffix)
		if edx < 0 {
			panic(erero.Errorf("generated heading has no end line %q, delete the file and generate it again", headingSuffix))
		}
		edx += len(headingSuffix)
		newSource = newSource[edx:]
	}

	// Go rejects a file with two //go:build lines, so stop before writing it
	// Go 不接受一个文件里有两行 //go:build，所以写入前就报错
	if goBuildDirective != "" {
		heading := rese.P1(parser.ParseFile(token.NewFileSet(), "", newSource, parser.PackageClauseOnly|parser.ParseComments))
		for _, group := range heading.Comments {
			for _, comment := range group.List {
				if comment.Pos() < heading.Package && constraint.IsGoBuild(comment.Text) {
					panic(erero.New("generated build constraint conflicts with an existing //go:build line, use WithNoBuildDirective() to keep the existing one"))
				}
			}
		}
	}
	return []byte(notEditComment + newSource)
}

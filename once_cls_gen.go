package gormcngen

import (
	"cmp"
	"fmt"
	"go/token"
	"maps"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/yylego/erero"
	"github.com/yylego/gormcngen/internal/utils"
	"github.com/yylego/gormcnm"
	"github.com/yylego/must"
	"github.com/yylego/printgo"
	"github.com/yylego/rese"
	"github.com/yylego/tern"
	"github.com/yylego/zaplog"
	"go.uber.org/zap"
	"gorm.io/gorm/schema"
)

// columnsSuffix goes behind the struct name to give the name of the columns struct, e.g. StudentColumns
// columnsSuffix 接在模型名后面，组成列结构体的名字，如 StudentColumns
const columnsSuffix = "Columns"

// SchemaConfig holds configuration used in generating column methods and structures from GORM models
// Contains parsed schema information along with generation options and naming preferences
// Manages the complete lifecycle from schema analysis to code output generation
//
// SchemaConfig 保存从 GORM 模型生成列方法和结构体的配置
// 包含已解析的 schema 信息以及生成选项和命名偏好
// 管理从 schema 分析到代码输出生成的完整生命周期
type SchemaConfig struct {
	sch                    *schema.Schema // Parsed GORM schema from struct // 从模型结构体解析的 GORM schema
	structName             string         // Generated column struct name // 生成的列结构体名称
	methodName             string         // Generated Columns() method name // 生成的 Columns() 方法名称
	methodNameTableColumns string         // Generated TableColumns() method name // 生成的 TableColumns() 方法名称
	options                *Options       // Generation configuration options // 生成行为配置选项
}

// NewSchemaConfig parses a GORM struct and prepares to generate its columns struct and methods with the options
// The fields go to the debug log while generating, see ShowSchemaEnglish and the like to print them on demand
//
// NewSchemaConfig 解析一个 GORM 模型，按选项准备生成它的列结构体和方法
// 生成时字段信息写进 debug 日志，需要打印时调用 ShowSchemaEnglish 等函数
func NewSchemaConfig(object any, options *Options) *SchemaConfig {
	sch := rese.P1(schema.Parse(object, &sync.Map{}, &schema.NamingStrategy{
		SingularTable: false, //这是gorm默认的
		NoLowerCase:   false, //这是gorm默认的
	}))

	structName := tern.BFF(options.exportedColumns, func() string {
		return sch.Name + columnsSuffix // 通常定义的结构体名称是导出的
	}, func() string {
		return utils.ConvertToUnexportable(sch.Name) + columnsSuffix
	})

	return &SchemaConfig{
		sch:                    sch,
		structName:             structName,
		methodName:             "Columns",
		methodNameTableColumns: "TableColumns",
		options:                options,
	}
}

// GenOutput holds the generated Columns() code, TableColumns() code and columns struct code, with the imports it needs
// GenOutput 保存生成的 Columns() 代码、TableColumns() 代码和列结构体代码，以及它们需要的导入声明
type GenOutput struct {
	methodCode       string            // Generated Columns() method code // 生成的 Columns() 方法代码
	tableColumnsCode string            // Generated TableColumns() method code // 生成的 TableColumns() 方法代码
	structCode       string            // Generated structure code // 生成的结构体代码
	pkgNames         map[string]string // Import paths needed, each with its package name // 生成的代码需要的导入路径，以及各自的包名
	nestedTypes      []nestedType      // Shared types that the columns struct uses // 列结构体用到的共用类型
}

// MethodCode returns the generated Columns() code
// MethodCode 返回生成的 Columns() 代码
func (x *GenOutput) MethodCode() string {
	return x.methodCode
}

// TableColumnsCode returns the generated TableColumns() code
// TableColumnsCode 返回生成的 TableColumns() 代码
func (x *GenOutput) TableColumnsCode() string {
	return x.tableColumnsCode
}

// StructCode returns the generated columns struct code
// StructCode 返回生成的列结构体代码
func (x *GenOutput) StructCode() string {
	return x.structCode
}

// PkgImports returns the import paths that the generated code needs
// PkgImports 返回生成的代码需要的导入路径
func (x *GenOutput) PkgImports() map[string]bool {
	pkgImports := make(map[string]bool, len(x.pkgNames))
	for pkgPath := range x.pkgNames {
		pkgImports[pkgPath] = true
	}
	return pkgImports
}

// Generate works the same as Gen
// Generate 与 Gen 相同
func (c *SchemaConfig) Generate() *GenOutput {
	return c.Gen()
}

// Gen generates the Columns() code, TableColumns() code and columns struct code of the struct
// Gen 生成该模型的 Columns() 代码、TableColumns() 代码和列结构体代码
func (c *SchemaConfig) Gen() *GenOutput {
	return c.gen(map[reflect.Type]string{})
}

// gen works as Gen, with the shared type names that the batch registers through WithNestedTypeNames
// gen 与 Gen 相同，另外带上整批通过 WithNestedTypeNames 登记的共用类型名
func (c *SchemaConfig) gen(names map[reflect.Type]string) *GenOutput {
	// The type check and TableColumns() read each field through the recv, check it once up front
	// 类型检查和 TableColumns() 要经由接收者读每个字段，生成前先统一检查一次
	if (c.options.typeCheck || c.options.tableColumns) && c.options.recvName == "" {
		panic(erero.Errorf("WithTypeCheck(true) and WithTableColumns(true) need WithRecvName(name), got a blank recv name, type-check=%v table-columns=%v", c.options.typeCheck, c.options.tableColumns))
	}
	// The tag options take effect through WithUseTagName(true), without it both would be skipped with no notice
	// 这两个标签选项要靠 WithUseTagName(true) 才生效，没开时不提示就等于白设
	if !c.options.useTagName && (c.options.tagKeyName != "" || c.options.excludeUntaggedFields) {
		panic(erero.Errorf("WithTagKeyName(name) and WithExcludeUntaggedFields(true) need WithUseTagName(true), got tag-key-name=%q exclude-untagged-fields=%v", c.options.tagKeyName, c.options.excludeUntaggedFields))
	}

	structPtx := printgo.NewPTX()
	structPtx.Println(fmt.Sprintf("type %s struct{", c.structName))

	methodPtx := printgo.NewPTX()
	methodPtx.Println(fmt.Sprintf("func (%s*%s) %s() *%s {", c.options.recvName, c.sch.Name, c.methodName, c.structName))

	decorationName := "decoration"
	if c.options.recvName == decorationName {
		decorationName = "columnDecoration"
	}
	tableColumnsPtx := printgo.NewPTX()
	tableColumnsPtx.Println(fmt.Sprintf(
		"func (%s*%s) %s(%s gormcnm.ColumnNameDecoration) *%s {",
		c.options.recvName,
		c.sch.Name,
		c.methodNameTableColumns,
		decorationName,
		c.structName,
	))

	operationClass := reflect.TypeFor[gormcnm.ColumnOperationClass]()
	pkgNameGormCnm := filepath.Base(operationClass.PkgPath())

	var pkgNames = map[string]string{
		operationClass.PkgPath(): pkgNameGormCnm,
	}

	if c.options.embedColumnOperations {
		structPtx.Println("\t", "// Auto-generated: embedding operation functions to make it simple to use. DO NOT EDIT. // 自动生成：嵌入操作函数便于使用。请勿编辑。")
		structPtx.Println("\t", fmt.Sprintf("%s.%s", pkgNameGormCnm, operationClass.Name()))
	}
	structPtx.Println("\t", "// Auto-generated: column names and types in database table. DO NOT EDIT. // 自动生成：数据库表的列名和类型。请勿编辑。")

	initPtx := methodPtx
	initComment := "// Auto-generated: column names and types mapping. DO NOT EDIT. // 自动生成：列名和类型映射。请勿编辑。"
	if c.options.tableColumns {
		methodPtx.Println(fmt.Sprintf("	return %s.%s(gormcnm.NewPlainDecoration())", c.options.recvName, c.methodNameTableColumns))
		initPtx = tableColumnsPtx
		initComment = tableColumnsComment + " // 自动生成：表操作的列映射。请勿编辑。"
	} else {
		tableColumnsPtx.Println(fmt.Sprintf("	panic(\"METHOD %s.%s IS NOT IMPLEMENTED\")", c.structName, c.methodNameTableColumns))
	}
	var fields columnFields
	for _, field := range c.sch.Fields {
		zaplog.LOG.Debug(
			"processing field column mapping",
			zap.String("name", field.Name),
			zap.String("type", field.FieldType.String()),
			zap.String("dbName", field.DBName),
			zap.String("tag", string(field.Tag)),
		)

		// Skip fields that don't have corresponding database columns (e.g., association fields)
		// 跳过没有对应数据库列的字段（如关联字段等）
		if field.DBName == "" {
			zaplog.LOG.Debug("skipping field without db-name", zap.String("name", field.Name))
			continue
		}
		// Use the field GORM chose for this column, including when the struct shadows an embedded field.
		// 外层字段覆盖嵌入字段时，沿用 GORM 为该列选定的字段。
		if c.sch.FieldsByDBName[field.DBName] != field {
			zaplog.LOG.Debug("skipping shadowed field", zap.String("name", strings.Join(field.BindNames, ".")), zap.String("dbName", field.DBName))
			continue
		}

		// Write the field type as Go source seen from the struct's own package, recording the imports it needs
		// 以模型所在包的视角写出字段类型，并记下需要导入的包
		columnGoTypeName := c.resolveTypeName(field.FieldType, pkgNames)
		structFieldName, ok := c.resolveNewFieldName(field)
		if !ok {
			continue // 某些场景下不需要获得列名
		}
		path := []string{structFieldName}
		if c.options.nestedColumns {
			path = slices.Concat(field.BindNames[:len(field.BindNames)-1], path)
		}
		fieldPath := strings.Join(field.BindNames, ".")
		if c.options.embedColumnOperations && path[0] == operationClass.Name() {
			panic(erero.Errorf("columns struct %s has a name conflict between %s and %s", c.structName, operationClass.Name(), fieldPath))
		}
		// Fields of a named embedded struct are reached through it, e.g. c.Contact.Name
		// 具名嵌入结构体里的字段要经由它访问，如 c.Contact.Name
		fieldAccess, viaIndirect := c.resolveFieldAccess(field)
		var valueColumnName string
		if c.options.tableColumns {
			valueColumnName = tern.BFF(!c.options.typeCheck || viaIndirect, func() string {
				return fmt.Sprintf(`%s.New[%s](%s.DecorateColumnName(%q))`, pkgNameGormCnm, columnGoTypeName, decorationName, field.DBName)
			}, func() string {
				return fmt.Sprintf(
					`%s.Cmn(%s.%s, %q, %s)`,
					pkgNameGormCnm,
					c.options.recvName,
					fieldAccess,
					field.DBName,
					decorationName,
				)
			})
		} else {
			valueColumnName = tern.BFF(c.options.recvName != "" && c.options.typeCheck && !viaIndirect, func() string {
				return fmt.Sprintf(`%s.Cnm(%s.%s, %q)`, pkgNameGormCnm, c.options.recvName, fieldAccess, field.DBName)
			}, func() string {
				return strconv.Quote(field.DBName)
			})
		}
		if previous, ok := fields.add(path, columnField{
			goType:    fmt.Sprintf("%s.ColumnName[%s]", pkgNameGormCnm, columnGoTypeName),
			value:     valueColumnName,
			fieldPath: fieldPath,
		}); !ok {
			panic(erero.Errorf("columns struct %s gets the field name %s twice, from %s and %s, rename one through the cnm tag with WithUseTagName(true)", c.structName, strings.Join(path, "."), previous, fieldPath))
		}
	}
	var nestedTypes []nestedType
	if c.options.nestedColumns && len(names) != 0 {
		var reserved string
		if c.options.embedColumnOperations {
			reserved = operationClass.Name()
		}
		fields.assignSharedNames(c.sch.ModelType, c.sch.Name, names, &nestedTypes, reserved)
	}
	fields.writeDeclarations(structPtx, "\t")
	structPtx.Println("}")
	hasGroups := slices.ContainsFunc(fields, func(field columnField) bool {
		return len(field.fields) != 0
	})
	if hasGroups {
		colsName := "cols"
		if c.options.recvName == colsName {
			colsName = "columns"
		}
		initPtx.Println("\t" + initComment)
		initPtx.Println("\t" + colsName + " := &" + c.structName + "{}")
		fields.writeAssignments(initPtx, colsName)
		initPtx.Println("\treturn " + colsName)
	} else {
		initPtx.Println("\treturn &" + c.structName + "{")
		initPtx.Println("\t" + initComment)
		for _, field := range fields {
			initPtx.Println("\t\t", field.name+":"+field.value+",")
		}
		initPtx.Println("\t}")
	}
	methodPtx.Println("}")
	tableColumnsPtx.Println("}")

	return &GenOutput{
		methodCode:       strings.TrimSpace(methodPtx.String()),
		tableColumnsCode: strings.TrimSpace(tableColumnsPtx.String()),
		structCode:       strings.TrimSpace(structPtx.String()),
		pkgNames:         pkgNames,
		nestedTypes:      nestedTypes,
	}
}

// tableColumnsComment opens the comment inside each generated TableColumns(), so Configs.Gen can recognize it and remove just the generated one
// tableColumnsComment 是生成的 TableColumns() 里那行注释的开头，Configs.Gen 靠它认出生成的方法，移除时不碰手写的
const tableColumnsComment = "// Auto-generated: column mapping in table operations. DO NOT EDIT."

// resolveNewFieldName resolves the new field name based on tags and options.
// resolveNewFieldName 根据标签和选项解析新字段名称。
func (c *SchemaConfig) resolveNewFieldName(field *schema.Field) (string, bool) {
	if c.options.useTagName {
		var tagKeyName = cmp.Or(c.options.tagKeyName, "cnm")

		name, ok := field.Tag.Lookup(tagKeyName)
		if ok {
			if !token.IsExported(name) { // 确保字段名是导出的
				panic(erero.Errorf("name=%v is not exportable", name))
			}
			return name, true
		}
		if c.options.excludeUntaggedFields {
			return "", false
		}
	}
	if c.options.nestedColumns {
		return field.Name, true
	}
	// A named embedded struct adds its field name in front, e.g. ContactName; an anonymous one adds nothing
	// 具名嵌入结构体会在前面加上它的字段名，如 ContactName；匿名嵌入不加
	return strings.Join(field.EmbeddedBindNames, ""), true
}

// resolveFieldAccess gives the dotted path that generated code uses to reach a field, e.g. "Contact.Name" in a named embedded struct.
// It also reports a path through a *T hop, since reading such a field panics when that hop holds no value.
//
// resolveFieldAccess 给出生成代码访问字段的路径，如具名嵌入结构体里的 "Contact.Name"。
// 同时报告路径是否经过指针，因为指针为空时读取这样的字段会 panic。
func (c *SchemaConfig) resolveFieldAccess(field *schema.Field) (string, bool) {
	typ := c.sch.ModelType
	fullPath := strings.Join(field.BindNames, ".")
	for _, name := range field.BindNames[:len(field.BindNames)-1] {
		structField, ok := typ.FieldByName(name)
		must.True(ok)
		typ = structField.Type
		if typ.Kind() == reflect.Pointer {
			return fullPath, true
		}
	}
	if len(field.BindNames) == len(field.EmbeddedBindNames) {
		return fullPath, false
	}

	// Use the short selector when Go resolves it to the same field as GORM.
	// 简写指向同一个字段时才使用简写。
	typ = c.sch.ModelType
	var index []int
	for _, name := range field.EmbeddedBindNames {
		structField, ok := typ.FieldByName(name)
		if !ok {
			return fullPath, false
		}
		index = append(index, structField.Index...)
		typ = structField.Type
		if typ.Kind() == reflect.Pointer {
			typ = typ.Elem()
		}
	}
	if slices.Equal(index, field.StructField.Index) {
		return strings.Join(field.EmbeddedBindNames, "."), false
	}
	return fullPath, false
}

// resolveTypeName writes a field type as Go source seen from the struct's own package.
// Types from that package keep bare names; types from elsewhere get the package name, and pkgNames records the import path with that name.
// Pointers, slices, arrays, maps, unnamed structs and generic type args are handled at each nesting step.
//
// resolveTypeName 以模型所在包的视角，把字段类型写成 Go 源码。
// 模型包内的类型不加包名；其他包的类型加上包名，并在 pkgNames 中记录导入路径和包名。
// 指针、切片、数组、map、匿名结构体和泛型类型参数都逐层处理。
func (c *SchemaConfig) resolveTypeName(typ reflect.Type, pkgNames map[string]string) string {
	if typ.Name() == "" {
		switch typ.Kind() {
		case reflect.Pointer:
			return "*" + c.resolveTypeName(typ.Elem(), pkgNames)
		case reflect.Slice:
			return "[]" + c.resolveTypeName(typ.Elem(), pkgNames)
		case reflect.Array:
			return fmt.Sprintf("[%d]%s", typ.Len(), c.resolveTypeName(typ.Elem(), pkgNames))
		case reflect.Map:
			return "map[" + c.resolveTypeName(typ.Key(), pkgNames) + "]" + c.resolveTypeName(typ.Elem(), pkgNames)
		case reflect.Struct:
			members := make([]string, 0, typ.NumField())
			for field := range typ.Fields() {
				member := c.resolveTypeName(field.Type, pkgNames)
				if !field.Anonymous {
					member = field.Name + " " + member
				}
				if field.Tag != "" { // Tags are a part of the type identity // 标签是类型的一部分，少了就不是同一个类型
					member += " " + strconv.Quote(string(field.Tag))
				}
				members = append(members, member)
			}
			return "struct{" + strings.Join(members, "; ") + "}"
		default:
			return typ.String()
		}
	}
	name := typ.Name()
	if idx := strings.IndexByte(name, '['); idx >= 0 {
		name = name[:idx] + c.resolveTypeArgs(name[idx:], pkgNames)
	}
	pkgPath := typ.PkgPath()
	if pkgPath == "" || pkgPath == c.sch.ModelType.PkgPath() { // Predeclared types and types of the struct's own package // 预声明类型和模型包内的类型
		return name
	}
	pkgName, _, _ := strings.Cut(typ.String(), ".") // reflect puts the package name first // reflect 在开头写的是真实包名
	pkgNames[pkgPath] = pkgName
	return pkgName + "." + name
}

// resolveTypeArgs rewrites the import paths inside generic type args into package names, following resolveTypeName.
// Here reflect gives just the import path, so the package name comes from its last element (minus a ".vN" / "/vN" version suffix).
//
// resolveTypeArgs 把泛型类型参数里的导入路径改写成包名，规则同 resolveTypeName。
// 这里 reflect 只给出导入路径，因此包名取路径最后一段（去掉 ".vN" 或 "/vN" 版本后缀）。
func (c *SchemaConfig) resolveTypeArgs(args string, pkgNames map[string]string) string {
	return utils.ReplaceTypeArgs(args, func(pkgPath string, name string) string {
		if pkgPath == c.sch.ModelType.PkgPath() {
			return name
		}
		if pkgNames[pkgPath] == "" { // A name that reflect gave to a different field goes first // 别的字段已由 reflect 给出包名时，沿用那个名字
			pkgNames[pkgPath] = utils.PackageNameOfPath(pkgPath)
		}
		return pkgNames[pkgPath] + "." + name
	})
}

// ShowSchemaEnglish Displays schema information including struct name, table name, and fields.
// ShowSchemaEnglish 显示模式结构信息，包括结构体名称、表名和字段信息。
func ShowSchemaEnglish(sch *schema.Schema) {
	fmt.Println("---")
	fmt.Printf("schema_message Struct name: %s Table name: %s Fields: {\n", sch.Name, sch.Table)
	for _, field := range sch.Fields {
		fmt.Printf(
			"    Go Field Name: %s  |  Go Type: %s  |  DB Field Name: %s  |  DB Type: %s  |  Go Tag: %s\n",
			field.Name,
			field.FieldType,
			field.DBName,
			field.DataType,
			field.Tag,
		)
	}
	fmt.Println("}")
	fmt.Println("---")
}

// ShowSchemaChinese Displays schema information including struct name, table name, and fields.
// ShowSchemaChinese 显示模式结构信息，包括结构体名称、表名和字段信息。
func ShowSchemaChinese(sch *schema.Schema) {
	fmt.Println("---")
	fmt.Printf("schema_message 结构体名称: %s 表名: %s 字段信息: {\n", sch.Name, sch.Table)
	for _, field := range sch.Fields {
		fmt.Printf(
			"    Go字段名: %s  |  Go类型: %s  |  DB字段名: %s  |  DB类型: %s  |  Go标签: %s\n",
			field.Name,      // Go结构体成员名称
			field.FieldType, // Go的数据类型
			field.DBName,    // 数据表中的列名
			field.DataType,  // 数据库中的数据类型
			field.Tag,
		)
	}
	fmt.Println("}")
	fmt.Println("---")
}

// foreignKeyColumns lists the foreign key columns of a relationship, e.g. "[student_id,course_id]"
// foreignKeyColumns 列出关联关系的外键列名，如 "[student_id,course_id]"
func foreignKeyColumns(relation *schema.Relationship) string {
	columns := make([]string, 0, len(relation.References))
	for _, ref := range relation.References {
		columns = append(columns, ref.ForeignKey.DBName)
	}
	return "[" + strings.Join(columns, ",") + "]"
}

// ShowSchemaRelationshipsEnglish displays relationship information to demonstrate schema structure and assist debugging
// ShowSchemaRelationshipsEnglish 显示关系信息，用于教学和调试目的
func ShowSchemaRelationshipsEnglish(sch *schema.Schema) {
	if len(sch.Relationships.Relations) == 0 {
		return
	}

	fmt.Println("---")
	fmt.Printf("relationships_message Struct name: %s Table name: %s Relationships: {\n", sch.Name, sch.Table)
	for _, name := range slices.Sorted(maps.Keys(sch.Relationships.Relations)) {
		relation := sch.Relationships.Relations[name]
		fmt.Printf(
			"    Association: %s  |  Type: %s  |  Target: %s  |  FK Columns: %s\n",
			relation.Name,
			relation.Type,
			relation.FieldSchema.Name,
			foreignKeyColumns(relation),
		)
	}
	fmt.Println("}")
	fmt.Println("---")
}

// ShowSchemaRelationshipsChinese displays relationship information in Chinese to demonstrate schema structure and assist debugging
// ShowSchemaRelationshipsChinese 用中文显示关系信息，用于教学和调试目的
func ShowSchemaRelationshipsChinese(sch *schema.Schema) {
	if len(sch.Relationships.Relations) == 0 {
		return
	}

	fmt.Println("---")
	fmt.Printf("relationships_message 结构体名称: %s 表名: %s 关联关系: {\n", sch.Name, sch.Table)
	for _, name := range slices.Sorted(maps.Keys(sch.Relationships.Relations)) {
		relation := sch.Relationships.Relations[name]
		fmt.Printf(
			"    关联字段: %s  |  关系类型: %s  |  目标模型: %s  |  外键列名: %s\n",
			relation.Name,
			relation.Type,
			relation.FieldSchema.Name,
			foreignKeyColumns(relation),
		)
	}
	fmt.Println("}")
	fmt.Println("---")
}

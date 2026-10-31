// Package gormcngen_test validates CodeGenerationConfig with multiple GORM models
// Auto tests intelligent code injection and smart updates
// Demonstrates type-safe column struct and Columns() method generation
//
// gormcngen_test 验证 CodeGenerationConfig 的多模型代码生成
// 自动测试智能代码注入和增量更新
// 演示类型安全的列结构体和 Columns() 方法生成
package gormcngen_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/yylego/gormcngen"
	"github.com/yylego/gormcnm"
	"github.com/yylego/runpath"
	"gorm.io/gorm"
)

type Example struct {
	Name string `gorm:"primary_key;type:varchar(100);"`
	Type string `gorm:"column:type;"`
	Rank int    `gorm:"column:rank;"`
}

type Demo struct {
	gorm.Model
	Name string `gorm:"type:varchar(100);" cnm:"V名称"`
	Type string `gorm:"type:varchar(100);" cnm:"V类型"`
}

// TestConfigs_Generate tests code generation with multiple GORM models
// Validates that Columns() methods and column structs come out as expected
//
// TestConfigs_Generate 测试多个 GORM 模型的代码生成
// 验证 Columns() 方法和列结构体能正确生成
//
//go:generate go test -run ^TestConfigs_Generate$ -tags=gormcngen_generate
func TestConfigs_Generate(t *testing.T) {
	path := runpath.Path()
	t.Log(path)

	options := gormcngen.NewOptions().
		WithUseTagName(true)

	cfg := gormcngen.NewConfigs([]any{
		&Example{},
		&Demo{},
	}, options, path)
	cfg.WithDoNotEdit(false)
	cfg.Generate()
}

// TestConfigs_GeneratedColumns uses the columns that TestConfigs_Generate writes into this file
// TestConfigs_GeneratedColumns 使用 TestConfigs_Generate 写进本文件的列定义
func TestConfigs_GeneratedColumns(t *testing.T) {
	exampleColumns := (&Example{}).Columns()
	require.Equal(t, "rank", exampleColumns.Rank.Name())
	stmt, value := exampleColumns.Rank.Gt(100)
	require.Equal(t, "rank>?", stmt)
	require.Equal(t, 100, value)

	// The cnm tag names the fields, the column names come from GORM
	// cnm 标签给字段命名，列名来自 GORM
	demoColumns := (&Demo{}).Columns()
	require.Equal(t, "name", demoColumns.V名称.Name())
	require.Equal(t, "deleted_at", demoColumns.DeletedAt.Name())
}

// createTargetFile creates a target file holding just the package clause, since gormcngen writes into an existing file
// createTargetFile 创建只有包声明的目标文件，因为生成器要往已有的文件里写
func createTargetFile(t *testing.T, name string, content string) string {
	path := filepath.Join(t.TempDir(), name)
	require.NoError(t, os.WriteFile(path, []byte(content), 0644))
	return path
}

// readTargetFile reads back what gormcngen wrote
// readTargetFile 读回生成器写入的内容
func readTargetFile(t *testing.T, path string) string {
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	return string(data)
}

// TestCodeGenerationConfig_Heading checks the heading of the generated file, and that a second run updates the code instead of adding it again
// TestCodeGenerationConfig_Heading 检查生成文件的文件头，以及第二次生成是更新代码而不是重复添加
func TestCodeGenerationConfig_Heading(t *testing.T) {
	path := createTargetFile(t, "models.gen.go", "package models\n")

	schemas := []*gormcngen.SchemaConfig{gormcngen.NewSchemaConfig(&Example{}, gormcngen.NewOptions())}
	cfg := gormcngen.NewCodeGenerationConfig(schemas).
		WithMethodOutputPath(path).
		WithStructOutputPath(path).
		WithGeneratedFromPos("models.gen_test.go:20")
	cfg.Gen()

	content := readTargetFile(t, path)
	require.Contains(t, content, "// Code generated using gormcngen. DO NOT EDIT.")
	require.Contains(t, content, "//go:build !gormcngen_generate")
	require.Contains(t, content, "// Generated from: models.gen_test.go:20")
	require.Contains(t, content, "type ExampleColumns struct {")

	// Turning the heading and the build directive off, the second run replaces the code in place
	// 关掉文件头和构建指令再生成一次，代码原地替换
	cfg.WithDoNotEdit(false).WithNoBuildDirective().Gen()

	content = readTargetFile(t, path)
	require.NotContains(t, content, "// Code generated using gormcngen")
	require.NotContains(t, content, "//go:build")
	require.Equal(t, 1, strings.Count(content, "func (c *Example) Columns() *ExampleColumns {"))
	require.Equal(t, 1, strings.Count(content, "type ExampleColumns struct {"))
}

// TestCodeGenerationConfig_OutputPaths writes the methods and the columns struct into two files
// TestCodeGenerationConfig_OutputPaths 把方法和列结构体分别写进两个文件
func TestCodeGenerationConfig_OutputPaths(t *testing.T) {
	methodPath := createTargetFile(t, "methods.gen.go", "package models\n")
	structPath := createTargetFile(t, "columns.gen.go", "package models\n")

	schemas := []*gormcngen.SchemaConfig{gormcngen.NewSchemaConfig(&Example{}, gormcngen.NewOptions())}
	gormcngen.NewCodeGenerationConfig(schemas).
		WithMethodOutputPath(methodPath).
		WithStructOutputPath(structPath).
		Gen()

	require.Contains(t, readTargetFile(t, methodPath), "func (c *Example) Columns() *ExampleColumns {")
	require.NotContains(t, readTargetFile(t, methodPath), "type ExampleColumns struct")
	require.Contains(t, readTargetFile(t, structPath), "type ExampleColumns struct {")
	require.NotContains(t, readTargetFile(t, structPath), "func (c *Example) Columns()")
}

// TestCodeGenerationConfig_ColumnsMethod checks that WithColumnsMethod(false) keeps a missing Columns() out
// TestCodeGenerationConfig_ColumnsMethod 检查 WithColumnsMethod(false) 时不新增缺失的 Columns()
func TestCodeGenerationConfig_ColumnsMethod(t *testing.T) {
	path := createTargetFile(t, "models.gen.go", "package models\n")

	gormcngen.NewConfigs([]any{&Example{}}, gormcngen.NewOptions().WithColumnsMethod(false), path).Gen()

	content := readTargetFile(t, path)
	require.NotContains(t, content, "func (c *Example) Columns()")
	require.Contains(t, content, "func (c *Example) TableColumns(decoration gormcnm.ColumnNameDecoration) *ExampleColumns {")
}

// TestCodeGenerationConfig_MatchIgnoreExportable checks that an existing columns struct gets found regardless of the case of its first rune
// TestCodeGenerationConfig_MatchIgnoreExportable 检查已有的列结构体不论首字母大小写都能被找到
func TestCodeGenerationConfig_MatchIgnoreExportable(t *testing.T) {
	const content = "package models\n\ntype exampleColumns struct{}\n"

	// With the match, the exported struct takes the place of the unexported one
	// 打开匹配时，不导出的结构体被替换成导出的
	path := createTargetFile(t, "models.gen.go", content)
	gormcngen.NewConfigs([]any{&Example{}}, gormcngen.NewOptions(), path).Gen()
	require.NotContains(t, readTargetFile(t, path), "type exampleColumns struct")
	require.Contains(t, readTargetFile(t, path), "type ExampleColumns struct {")

	// Without it, the unexported struct stays and the exported one gets added
	// 关掉匹配时，不导出的结构体保留，另外新增导出的
	path = createTargetFile(t, "models.gen.go", content)
	gormcngen.NewConfigs([]any{&Example{}}, gormcngen.NewOptions().WithMatchIgnoreExportable(false), path).Gen()
	require.Contains(t, readTargetFile(t, path), "type exampleColumns struct")
	require.Contains(t, readTargetFile(t, path), "type ExampleColumns struct {")
}

func (c *Example) Columns() *ExampleColumns {
	return c.TableColumns(gormcnm.NewPlainDecoration())
}

type ExampleColumns struct {
	// Auto-generated: embedding operation functions to make it simple to use. DO NOT EDIT. // 自动生成：嵌入操作函数便于使用。请勿编辑。
	gormcnm.ColumnOperationClass
	// Auto-generated: column names and types in database table. DO NOT EDIT. // 自动生成：数据库表的列名和类型。请勿编辑。
	Name gormcnm.ColumnName[string]
	Type gormcnm.ColumnName[string]
	Rank gormcnm.ColumnName[int]
}

func (c *Demo) Columns() *DemoColumns {
	return c.TableColumns(gormcnm.NewPlainDecoration())
}

type DemoColumns struct {
	// Auto-generated: embedding operation functions to make it simple to use. DO NOT EDIT. // 自动生成：嵌入操作函数便于使用。请勿编辑。
	gormcnm.ColumnOperationClass
	// Auto-generated: column names and types in database table. DO NOT EDIT. // 自动生成：数据库表的列名和类型。请勿编辑。
	ID        gormcnm.ColumnName[uint]
	CreatedAt gormcnm.ColumnName[time.Time]
	UpdatedAt gormcnm.ColumnName[time.Time]
	DeletedAt gormcnm.ColumnName[gorm.DeletedAt]
	V名称       gormcnm.ColumnName[string]
	V类型       gormcnm.ColumnName[string]
}

func (c *Example) TableColumns(decoration gormcnm.ColumnNameDecoration) *ExampleColumns {
	return &ExampleColumns{
		// Auto-generated: column mapping in table operations. DO NOT EDIT. // 自动生成：表操作的列映射。请勿编辑。
		Name: gormcnm.Cmn(c.Name, "name", decoration),
		Type: gormcnm.Cmn(c.Type, "type", decoration),
		Rank: gormcnm.Cmn(c.Rank, "rank", decoration),
	}
}

func (c *Demo) TableColumns(decoration gormcnm.ColumnNameDecoration) *DemoColumns {
	return &DemoColumns{
		// Auto-generated: column mapping in table operations. DO NOT EDIT. // 自动生成：表操作的列映射。请勿编辑。
		ID:        gormcnm.Cmn(c.ID, "id", decoration),
		CreatedAt: gormcnm.Cmn(c.CreatedAt, "created_at", decoration),
		UpdatedAt: gormcnm.Cmn(c.UpdatedAt, "updated_at", decoration),
		DeletedAt: gormcnm.Cmn(c.DeletedAt, "deleted_at", decoration),
		V名称:       gormcnm.Cmn(c.Name, "name", decoration),
		V类型:       gormcnm.Cmn(c.Type, "type", decoration),
	}
}

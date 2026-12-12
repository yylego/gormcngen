// Package gormcngen_test validates CodeGenerationConfig with multiple GORM models
// Auto tests intelligent code injection and smart updates
// Demonstrates type-safe column struct and Columns() method generation
//
// gormcngen_test 验证 CodeGenerationConfig 的多模型代码生成
// 自动测试智能代码注入和增量更新
// 演示类型安全的列结构体和 Columns() 方法生成
package gormcngen_test

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/yylego/gormcngen"
	"github.com/yylego/gormcnm"
	"github.com/yylego/rese"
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

// The code that gormcngen generates from Example with the default options, the tests below compare whole files against it
// 默认选项下为 Example 写出的代码，下面的测试拿它比对整个文件
const (
	exampleHeading = `// Code generated using gormcngen. DO NOT EDIT.
// This file was auto generated via github.com/yylego/gormcngen

//go:build !gormcngen_generate

// Generated from: models.gen_test.go:20
// ========== GORMCNGEN:DO-NOT-EDIT-MARKER:END ==========

`
	exampleColumnsMethod = `
func (c *Example) Columns() *ExampleColumns {
	return c.TableColumns(gormcnm.NewPlainDecoration())
}
`
	exampleTableColumnsMethod = `
func (c *Example) TableColumns(decoration gormcnm.ColumnNameDecoration) *ExampleColumns {
	return &ExampleColumns{
		// Auto-generated: column mapping in table operations. DO NOT EDIT. // 自动生成：表操作的列映射。请勿编辑。
		Name: gormcnm.Cmn(c.Name, "name", decoration),
		Type: gormcnm.Cmn(c.Type, "type", decoration),
		Rank: gormcnm.Cmn(c.Rank, "rank", decoration),
	}
}
`
	exampleColumnsStruct = `
type ExampleColumns struct {
	// Auto-generated: embedding operation functions to make it simple to use. DO NOT EDIT. // 自动生成：嵌入操作函数便于使用。请勿编辑。
	gormcnm.ColumnOperationClass
	// Auto-generated: column names and types in database table. DO NOT EDIT. // 自动生成：数据库表的列名和类型。请勿编辑。
	Name gormcnm.ColumnName[string]
	Type gormcnm.ColumnName[string]
	Rank gormcnm.ColumnName[int]
}
`
)

// TestCodeGenerationConfig_Heading checks the heading of the generated file, and that a second run updates the code instead of adding it again
// TestCodeGenerationConfig_Heading 检查生成文件的文件头，以及第二次生成是更新代码而不是重复添加
func TestCodeGenerationConfig_Heading(t *testing.T) {
	path := filepath.Join(t.TempDir(), "models.gen.go")
	require.NoError(t, os.WriteFile(path, []byte("package models\n"), 0644))

	schemas := []*gormcngen.SchemaConfig{gormcngen.NewSchemaConfig(&Example{}, gormcngen.NewOptions())}
	cfg := gormcngen.NewCodeGenerationConfig(schemas).
		WithMethodOutputPath(path).
		WithStructOutputPath(path).
		WithGeneratedFromPos("models.gen_test.go:20")

	const body = "package models\n\nimport \"github.com/yylego/gormcnm\"\n" + exampleColumnsMethod + exampleTableColumnsMethod + exampleColumnsStruct

	cfg.Gen()
	require.Equal(t, exampleHeading+body, string(rese.A1(os.ReadFile(path))))

	cfg.Gen()
	require.Equal(t, exampleHeading+body, string(rese.A1(os.ReadFile(path))))

	// Turning the heading off, the next run takes it out of the file
	// 关掉文件头再生成一次，文件头随之移除
	cfg.WithDoNotEdit(false).Gen()
	require.Equal(t, body, string(rese.A1(os.ReadFile(path))))
}

// TestCodeGenerationConfig_BuildConstraint checks a file with a handwritten build constraint: gormcngen leaves the file as it is and panics
// with the option to set, and with that option the handwritten constraint stays
//
// TestCodeGenerationConfig_BuildConstraint 检查文件里已有手写构建约束的情况：生成器不动文件，panic 里写明要设的选项；
// 设好之后手写的约束原样保留
func TestCodeGenerationConfig_BuildConstraint(t *testing.T) {
	const source = "//go:build !snapshot\n\npackage models\n"
	path := filepath.Join(t.TempDir(), "models.gen.go")
	require.NoError(t, os.WriteFile(path, []byte(source), 0644))

	cfg := gormcngen.NewConfigs([]any{&Example{}}, gormcngen.NewOptions(), path).
		WithGeneratedFromPos("")
	require.PanicsWithError(t, "generated build constraint conflicts with an existing //go:build line, use WithNoBuildDirective() to keep the existing one", cfg.Gen)
	require.Equal(t, source, string(rese.A1(os.ReadFile(path))))

	const want = `// Code generated using gormcngen. DO NOT EDIT.
// This file was auto generated via github.com/yylego/gormcngen
// ========== GORMCNGEN:DO-NOT-EDIT-MARKER:END ==========

//go:build !snapshot

package models

import "github.com/yylego/gormcnm"
` + exampleColumnsMethod + exampleTableColumnsMethod + exampleColumnsStruct

	cfg.WithNoBuildDirective().Gen()
	require.Equal(t, want, string(rese.A1(os.ReadFile(path))))

	cfg.Gen()
	require.Equal(t, want, string(rese.A1(os.ReadFile(path))))
}

// TestCodeGenerationConfig_OutputPaths writes the methods and the columns struct into two files
// TestCodeGenerationConfig_OutputPaths 把方法和列结构体分别写进两个文件
func TestCodeGenerationConfig_OutputPaths(t *testing.T) {
	root := t.TempDir()
	methodPath := filepath.Join(root, "methods.gen.go")
	require.NoError(t, os.WriteFile(methodPath, []byte("package models\n"), 0644))
	structPath := filepath.Join(root, "columns.gen.go")
	require.NoError(t, os.WriteFile(structPath, []byte("package models\n"), 0644))

	schemas := []*gormcngen.SchemaConfig{gormcngen.NewSchemaConfig(&Example{}, gormcngen.NewOptions())}
	gormcngen.NewCodeGenerationConfig(schemas).
		WithMethodOutputPath(methodPath).
		WithStructOutputPath(structPath).
		WithGeneratedFromPos("models.gen_test.go:20").
		Gen()

	const clause = "package models\n\nimport \"github.com/yylego/gormcnm\"\n"
	require.Equal(t, exampleHeading+clause+exampleColumnsMethod+exampleTableColumnsMethod, string(rese.A1(os.ReadFile(methodPath))))
	require.Equal(t, exampleHeading+clause+exampleColumnsStruct, string(rese.A1(os.ReadFile(structPath))))
}

// TestCodeGenerationConfig_SameOutputFile checks that one file written in two ways gets both the methods and the columns struct
// TestCodeGenerationConfig_SameOutputFile 检查同一个文件用两种写法传入时，方法和列结构体都写进去
func TestCodeGenerationConfig_SameOutputFile(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "models.gen.go")
	require.NoError(t, os.WriteFile(path, []byte("package models\n"), 0644))

	schemas := []*gormcngen.SchemaConfig{gormcngen.NewSchemaConfig(&Example{}, gormcngen.NewOptions())}
	gormcngen.NewCodeGenerationConfig(schemas).
		WithMethodOutputPath(path).
		WithStructOutputPath(root + "/./models.gen.go").
		WithGeneratedFromPos("models.gen_test.go:20").
		Gen()

	const body = "package models\n\nimport \"github.com/yylego/gormcnm\"\n" + exampleColumnsMethod + exampleTableColumnsMethod + exampleColumnsStruct
	require.Equal(t, exampleHeading+body, string(rese.A1(os.ReadFile(path))))
}

// TestConfigs_MissingFile checks that a file that does not exist yet gets created, with the package name of the struct
// TestConfigs_MissingFile 检查文件不存在时自动创建，包名取自模型所在的包
func TestConfigs_MissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "models.gen.go")

	gormcngen.NewConfigs([]any{&Example{}}, gormcngen.NewOptions(), path).
		WithGeneratedFromPos("models.gen_test.go:20").
		Gen()

	const body = "package gormcngen_test\n\nimport \"github.com/yylego/gormcnm\"\n" + exampleColumnsMethod + exampleTableColumnsMethod + exampleColumnsStruct
	require.Equal(t, exampleHeading+body, string(rese.A1(os.ReadFile(path))))
}

// TestConfigs_GeneratedFromPos checks the position in the file heading: both NewConfigs and NewCodeGenerationConfig record the place that invokes them
// TestConfigs_GeneratedFromPos 检查文件头里的位置：NewConfigs 和 NewCodeGenerationConfig 记下的都是调用它们的地方
func TestConfigs_GeneratedFromPos(t *testing.T) {
	const heading = `// Code generated using gormcngen. DO NOT EDIT.
// This file was auto generated via github.com/yylego/gormcngen

//go:build !gormcngen_generate

// Generated from: gorm_cls_gen_test.go:%d -> gormcngen_test.TestConfigs_GeneratedFromPos.%s
// ========== GORMCNGEN:DO-NOT-EDIT-MARKER:END ==========

package gormcngen_test

import "github.com/yylego/gormcnm"
` + exampleColumnsMethod + exampleTableColumnsMethod + exampleColumnsStruct

	t.Run("case-1", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "models.gen.go")
		_, _, line, ok := runtime.Caller(0)
		require.True(t, ok)
		cfg := gormcngen.NewConfigs([]any{&Example{}}, gormcngen.NewOptions(), path)
		cfg.Gen()
		require.Equal(t, fmt.Sprintf(heading, line+2, "func1"), string(rese.A1(os.ReadFile(path))))
	})

	t.Run("case-2", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "models.gen.go")
		schemas := []*gormcngen.SchemaConfig{gormcngen.NewSchemaConfig(&Example{}, gormcngen.NewOptions())}
		_, _, line, ok := runtime.Caller(0)
		require.True(t, ok)
		cfg := gormcngen.NewCodeGenerationConfig(schemas)
		cfg.WithMethodOutputPath(path).WithStructOutputPath(path).Gen()
		require.Equal(t, fmt.Sprintf(heading, line+2, "func2"), string(rese.A1(os.ReadFile(path))))
	})
}

// TestConfigs_RepeatedStruct checks that a struct that occurs twice in the batch panics and leaves the file as it is
// TestConfigs_RepeatedStruct 检查同一批里模型重复时 panic，文件保持原样
func TestConfigs_RepeatedStruct(t *testing.T) {
	path := filepath.Join(t.TempDir(), "models.gen.go")
	options := gormcngen.NewOptions()
	gormcngen.NewConfigs([]any{&Example{}}, options, path).Gen()
	before := string(rese.A1(os.ReadFile(path)))

	cfg := gormcngen.NewConfigs([]any{&Example{}, Example{}}, options, path)
	require.PanicsWithError(t, "struct name Example occurs twice in the generation batch", cfg.Gen)
	require.Equal(t, before, string(rese.A1(os.ReadFile(path))))
}

// TestCodeGenerationConfig_GroupedTypes checks that updating a columns struct inside a type group leaves the remaining types of the group in place
// TestCodeGenerationConfig_GroupedTypes 检查更新类型分组里的列结构体时，同组的其他类型保持原样
func TestCodeGenerationConfig_GroupedTypes(t *testing.T) {
	path := filepath.Join(t.TempDir(), "models.gen.go")
	require.NoError(t, os.WriteFile(path, []byte(`package models

type (
	// Note stores a message.
	Note struct {
		Text string
	}
	ExampleColumns struct{}
)
`), 0644))

	const want = exampleHeading + `package models

import "github.com/yylego/gormcnm"

type (
	// Note stores a message.
	Note struct {
		Text string
	}
	ExampleColumns struct {
		// Auto-generated: embedding operation functions to make it simple to use. DO NOT EDIT. // 自动生成：嵌入操作函数便于使用。请勿编辑。
		gormcnm.ColumnOperationClass
		// Auto-generated: column names and types in database table. DO NOT EDIT. // 自动生成：数据库表的列名和类型。请勿编辑。
		Name gormcnm.ColumnName[string]
		Type gormcnm.ColumnName[string]
		Rank gormcnm.ColumnName[int]
	}
)
` + exampleColumnsMethod + exampleTableColumnsMethod

	cfg := gormcngen.NewConfigs([]any{&Example{}}, gormcngen.NewOptions(), path).
		WithGeneratedFromPos("models.gen_test.go:20")
	cfg.Gen()
	require.Equal(t, want, string(rese.A1(os.ReadFile(path))))

	cfg.Gen()
	require.Equal(t, want, string(rese.A1(os.ReadFile(path))))
}

// TestCodeGenerationConfig_NestedColumns switches a generated file from flat columns to nested ones and back
// TestCodeGenerationConfig_NestedColumns 把生成文件从平铺的列切换成嵌套的列，再切换回来
func TestCodeGenerationConfig_NestedColumns(t *testing.T) {
	type Contact struct {
		Phone string
	}
	type Coach struct {
		Name    string
		Contact Contact `gorm:"embedded;embeddedPrefix:contact_"`
	}

	path := filepath.Join(t.TempDir(), "models.gen.go")
	require.NoError(t, os.WriteFile(path, []byte("package models\n"), 0644))

	const clause = `package models

import "github.com/yylego/gormcnm"

func (c *Coach) Columns() *CoachColumns {
	return c.TableColumns(gormcnm.NewPlainDecoration())
}
`
	const flat = exampleHeading + clause + `
func (c *Coach) TableColumns(decoration gormcnm.ColumnNameDecoration) *CoachColumns {
	return &CoachColumns{
		// Auto-generated: column mapping in table operations. DO NOT EDIT. // 自动生成：表操作的列映射。请勿编辑。
		Name:         gormcnm.Cmn(c.Name, "name", decoration),
		ContactPhone: gormcnm.Cmn(c.Contact.Phone, "contact_phone", decoration),
	}
}

type CoachColumns struct {
	// Auto-generated: embedding operation functions to make it simple to use. DO NOT EDIT. // 自动生成：嵌入操作函数便于使用。请勿编辑。
	gormcnm.ColumnOperationClass
	// Auto-generated: column names and types in database table. DO NOT EDIT. // 自动生成：数据库表的列名和类型。请勿编辑。
	Name         gormcnm.ColumnName[string]
	ContactPhone gormcnm.ColumnName[string]
}
`
	const nested = exampleHeading + clause + `
func (c *Coach) TableColumns(decoration gormcnm.ColumnNameDecoration) *CoachColumns {
	// Auto-generated: column mapping in table operations. DO NOT EDIT. // 自动生成：表操作的列映射。请勿编辑。
	cols := &CoachColumns{}
	cols.Name = gormcnm.Cmn(c.Name, "name", decoration)
	cols.Contact.Phone = gormcnm.Cmn(c.Contact.Phone, "contact_phone", decoration)
	return cols
}

type CoachColumns struct {
	// Auto-generated: embedding operation functions to make it simple to use. DO NOT EDIT. // 自动生成：嵌入操作函数便于使用。请勿编辑。
	gormcnm.ColumnOperationClass
	// Auto-generated: column names and types in database table. DO NOT EDIT. // 自动生成：数据库表的列名和类型。请勿编辑。
	Name    gormcnm.ColumnName[string]
	Contact struct {
		Phone gormcnm.ColumnName[string]
	}
}
`

	options := gormcngen.NewOptions()
	cfg := gormcngen.NewConfigs([]any{&Coach{}}, options, path).
		WithGeneratedFromPos("models.gen_test.go:20")
	cfg.Gen()
	require.Equal(t, flat, string(rese.A1(os.ReadFile(path))))

	options.WithNestedColumns(true)
	cfg.Gen()
	require.Equal(t, nested, string(rese.A1(os.ReadFile(path))))

	cfg.Gen()
	require.Equal(t, nested, string(rese.A1(os.ReadFile(path))))

	options.WithNestedColumns(false)
	cfg.Gen()
	require.Equal(t, flat, string(rese.A1(os.ReadFile(path))))
}

// TestConfigs_NestedTypeNames checks the shared type in a batch: an anonymous field embeds it, a named field uses it as its type,
// and the *Contact field stays inline since it counts as a different Go type. Then it checks what stays in the file once the shared type is out of use.
//
// TestConfigs_NestedTypeNames 检查同一批里的共用类型：匿名字段直接嵌入它，具名字段以它为类型，
// *Contact 是另一种 Go 类型，所以保持内联。接着检查不再使用共用类型时，文件里留下的内容。
func TestConfigs_NestedTypeNames(t *testing.T) {
	type Contact struct {
		Phone string
	}
	type Coach struct {
		Contact
		Backup *Contact `gorm:"embedded;embeddedPrefix:backup_"`
	}
	type Assistant struct {
		Record Contact `gorm:"embedded;embeddedPrefix:record_"`
	}

	const coachHeading = exampleHeading + `package models

import "github.com/yylego/gormcnm"

func (c *Coach) Columns() *CoachColumns {
	return c.TableColumns(gormcnm.NewPlainDecoration())
}

func (c *Coach) TableColumns(decoration gormcnm.ColumnNameDecoration) *CoachColumns {
	// Auto-generated: column mapping in table operations. DO NOT EDIT. // 自动生成：表操作的列映射。请勿编辑。
	cols := &CoachColumns{}
`
	const coachShared = coachHeading + `	cols.ContactColumns.Phone = gormcnm.Cmn(c.Phone, "phone", decoration)
	cols.Backup.Phone = gormcnm.New[string](decoration.DecorateColumnName("backup_phone"))
	return cols
}

type CoachColumns struct {
	// Auto-generated: embedding operation functions to make it simple to use. DO NOT EDIT. // 自动生成：嵌入操作函数便于使用。请勿编辑。
	gormcnm.ColumnOperationClass
	// Auto-generated: column names and types in database table. DO NOT EDIT. // 自动生成：数据库表的列名和类型。请勿编辑。
	ContactColumns
	Backup struct {
		Phone gormcnm.ColumnName[string]
	}
}
`
	const coachInline = coachHeading + `	cols.Contact.Phone = gormcnm.Cmn(c.Phone, "phone", decoration)
	cols.Backup.Phone = gormcnm.New[string](decoration.DecorateColumnName("backup_phone"))
	return cols
}

type CoachColumns struct {
	// Auto-generated: embedding operation functions to make it simple to use. DO NOT EDIT. // 自动生成：嵌入操作函数便于使用。请勿编辑。
	gormcnm.ColumnOperationClass
	// Auto-generated: column names and types in database table. DO NOT EDIT. // 自动生成：数据库表的列名和类型。请勿编辑。
	Contact struct {
		Phone gormcnm.ColumnName[string]
	}
	Backup struct {
		Phone gormcnm.ColumnName[string]
	}
}
`
	const assistantHeading = `
func (c *Assistant) Columns() *AssistantColumns {
	return c.TableColumns(gormcnm.NewPlainDecoration())
}

func (c *Assistant) TableColumns(decoration gormcnm.ColumnNameDecoration) *AssistantColumns {
	// Auto-generated: column mapping in table operations. DO NOT EDIT. // 自动生成：表操作的列映射。请勿编辑。
	cols := &AssistantColumns{}
	cols.Record.Phone = gormcnm.Cmn(c.Record.Phone, "record_phone", decoration)
	return cols
}

type AssistantColumns struct {
	// Auto-generated: embedding operation functions to make it simple to use. DO NOT EDIT. // 自动生成：嵌入操作函数便于使用。请勿编辑。
	gormcnm.ColumnOperationClass
	// Auto-generated: column names and types in database table. DO NOT EDIT. // 自动生成：数据库表的列名和类型。请勿编辑。
`
	const assistantShared = assistantHeading + `	Record ContactColumns
}
`
	const assistantInline = assistantHeading + `	Record struct {
		Phone gormcnm.ColumnName[string]
	}
}
`
	const contactColumns = `
// GORMCNGEN: nested columns. DO NOT EDIT.
type ContactColumns struct {
	Phone gormcnm.ColumnName[string]
}
`

	path := filepath.Join(t.TempDir(), "models.gen.go")
	require.NoError(t, os.WriteFile(path, []byte("package models\n"), 0644))
	options := gormcngen.NewOptions().WithNestedColumns(true)
	cfg := gormcngen.NewConfigs([]any{&Coach{}, &Assistant{}}, options, path).
		WithGeneratedFromPos("models.gen_test.go:20").
		WithNestedTypeNames(map[reflect.Type]string{
			reflect.TypeFor[Contact](): "ContactColumns",
		})
	cfg.Gen()
	require.Equal(t, coachShared+assistantShared+contactColumns, string(rese.A1(os.ReadFile(path))))

	cfg.Gen()
	require.Equal(t, coachShared+assistantShared+contactColumns, string(rese.A1(os.ReadFile(path))))

	// Just Coach goes back to inline groups, AssistantColumns still uses the shared type, so the type stays
	// 只有 Coach 改回内联，AssistantColumns 仍在使用共用类型，所以类型保留
	gormcngen.NewConfigs([]any{&Coach{}}, options, path).
		WithGeneratedFromPos("models.gen_test.go:20").
		Gen()
	require.Equal(t, coachInline+assistantShared+contactColumns, string(rese.A1(os.ReadFile(path))))

	// The whole batch goes back, nothing uses the shared type, so it gets removed
	// 整批都改回内联，共用类型没有用处，随之移除
	cfg.WithNestedTypeNames(nil).Gen()
	require.Equal(t, coachInline+assistantInline, string(rese.A1(os.ReadFile(path))))
}

// TestConfigs_NestedTypeNames_Handwritten checks that handwritten code can use a shared type: a new field in the embedded struct
// still goes into the type, and the type stays in the file when the batch stops using it
//
// TestConfigs_NestedTypeNames_Handwritten 检查手写代码可以使用共用类型：嵌入结构体新增字段时类型照样更新，
// 整批都不再使用这个类型时，它仍留在文件里
func TestConfigs_NestedTypeNames_Handwritten(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "models.gen.go")
	require.NoError(t, os.WriteFile(path, []byte("package models\n"), 0644))
	options := gormcngen.NewOptions().WithNestedColumns(true)

	{
		type Contact struct {
			Phone string
		}
		type Coach struct {
			Contact Contact `gorm:"embedded;embeddedPrefix:contact_"`
		}
		gormcngen.NewConfigs([]any{&Coach{}}, options, path).
			WithNestedTypeNames(map[reflect.Type]string{
				reflect.TypeFor[Contact](): "ContactColumns",
			}).
			Gen()
	}

	require.NoError(t, os.WriteFile(filepath.Join(root, "search.go"), []byte(`package models

func phoneColumn(cols ContactColumns) string {
	return cols.Phone.Name()
}
`), 0644))

	// Contact gains the Mailbox field
	// Contact 新增 Mailbox 字段
	type Contact struct {
		Phone   string
		Mailbox string
	}
	type Coach struct {
		Contact Contact `gorm:"embedded;embeddedPrefix:contact_"`
	}

	const coachHeading = exampleHeading + `package models

import "github.com/yylego/gormcnm"

func (c *Coach) Columns() *CoachColumns {
	return c.TableColumns(gormcnm.NewPlainDecoration())
}

func (c *Coach) TableColumns(decoration gormcnm.ColumnNameDecoration) *CoachColumns {
	// Auto-generated: column mapping in table operations. DO NOT EDIT. // 自动生成：表操作的列映射。请勿编辑。
	cols := &CoachColumns{}
	cols.Contact.Phone = gormcnm.Cmn(c.Contact.Phone, "contact_phone", decoration)
	cols.Contact.Mailbox = gormcnm.Cmn(c.Contact.Mailbox, "contact_mailbox", decoration)
	return cols
}

type CoachColumns struct {
	// Auto-generated: embedding operation functions to make it simple to use. DO NOT EDIT. // 自动生成：嵌入操作函数便于使用。请勿编辑。
	gormcnm.ColumnOperationClass
	// Auto-generated: column names and types in database table. DO NOT EDIT. // 自动生成：数据库表的列名和类型。请勿编辑。
`
	const contactColumns = `
// GORMCNGEN: nested columns. DO NOT EDIT.
type ContactColumns struct {
	Phone   gormcnm.ColumnName[string]
	Mailbox gormcnm.ColumnName[string]
}
`

	cfg := gormcngen.NewConfigs([]any{&Coach{}}, options, path).
		WithGeneratedFromPos("models.gen_test.go:20").
		WithNestedTypeNames(map[reflect.Type]string{
			reflect.TypeFor[Contact](): "ContactColumns",
		})
	cfg.Gen()
	require.Equal(t, coachHeading+`	Contact ContactColumns
}
`+contactColumns, string(rese.A1(os.ReadFile(path))))

	cfg.WithNestedTypeNames(nil).Gen()
	require.Equal(t, coachHeading+`	Contact struct {
		Phone   gormcnm.ColumnName[string]
		Mailbox gormcnm.ColumnName[string]
	}
}
`+contactColumns, string(rese.A1(os.ReadFile(path))))
}

// TestConfigs_NestedTypeNames_OutsideBatch checks a shared type that a columns struct outside the batch uses too: changing its columns
// would leave that struct with a blank column name, so gormcngen panics and leaves the file as it is
//
// TestConfigs_NestedTypeNames_OutsideBatch 检查批次以外的列结构体也在用的共用类型：改动它的列，
// 会让那个结构体里出现空的列名，所以生成器 panic，文件保持原样
func TestConfigs_NestedTypeNames_OutsideBatch(t *testing.T) {
	path := filepath.Join(t.TempDir(), "models.gen.go")
	options := gormcngen.NewOptions().WithNestedColumns(true)

	{
		type Contact struct {
			Phone string
		}
		type Coach struct {
			Contact Contact `gorm:"embedded;embeddedPrefix:contact_"`
		}
		type Assistant struct {
			Record Contact `gorm:"embedded;embeddedPrefix:record_"`
		}
		gormcngen.NewConfigs([]any{&Coach{}, &Assistant{}}, options, path).
			WithNestedTypeNames(map[reflect.Type]string{
				reflect.TypeFor[Contact](): "ContactColumns",
			}).
			Gen()
	}
	before := string(rese.A1(os.ReadFile(path)))

	type Contact struct {
		Phone   string
		Mailbox string
	}
	type Coach struct {
		Contact Contact `gorm:"embedded;embeddedPrefix:contact_"`
	}
	cfg := gormcngen.NewConfigs([]any{&Coach{}}, options, path).
		WithNestedTypeNames(map[reflect.Type]string{
			reflect.TypeFor[Contact](): "ContactColumns",
		})
	require.PanicsWithError(t, "nested columns type ContactColumns at Coach.Contact changes while a columns struct outside the batch uses it, put those models into one batch", cfg.Gen)
	require.Equal(t, before, string(rese.A1(os.ReadFile(path))))
}

// TestConfigs_NestedTypeNames_Flat checks that shared type names without nested columns panic with the option to set
// TestConfigs_NestedTypeNames_Flat 检查没开嵌套列却登记了共用类型名时，panic 里写明要设的选项
func TestConfigs_NestedTypeNames_Flat(t *testing.T) {
	path := filepath.Join(t.TempDir(), "models.gen.go")
	cfg := gormcngen.NewConfigs([]any{&Demo{}}, gormcngen.NewOptions(), path).
		WithNestedTypeNames(map[reflect.Type]string{
			reflect.TypeFor[gorm.Model](): "ModelColumns",
		})
	require.PanicsWithError(t, "WithNestedTypeNames(names) needs WithNestedColumns(true) in the options", cfg.Gen)
	require.NoFileExists(t, path)
}

// TestConfigs_NestedTypeShape checks that a shared type name with a conflict panics and leaves the file as it is
// TestConfigs_NestedTypeShape 检查共用类型名有冲突时 panic，文件保持原样
func TestConfigs_NestedTypeShape(t *testing.T) {
	type Plain struct {
		gorm.Model
	}
	type Shadow struct {
		gorm.Model
		ID string
	}

	path := filepath.Join(t.TempDir(), "models.gen.go")
	const source = "package models\n"
	require.NoError(t, os.WriteFile(path, []byte(source), 0644))
	options := gormcngen.NewOptions().WithNestedColumns(true)
	cfg := gormcngen.NewConfigs([]any{&Plain{}, &Shadow{}}, options, path).
		WithNestedTypeNames(map[reflect.Type]string{
			reflect.TypeFor[gorm.Model](): "ModelColumns",
		})
	require.PanicsWithError(t, "nested columns type ModelColumns conflicts between Plain.Model and Shadow.Model", cfg.Gen)
	require.Equal(t, source, string(rese.A1(os.ReadFile(path))))

	// The name is taken in a different file of the package
	// 包里别的文件已经用了这个名字
	takenPath := filepath.Join(filepath.Dir(path), "columns.go")
	const takenCode = "package models\n\ntype ModelColumns struct{}\n"
	require.NoError(t, os.WriteFile(takenPath, []byte(takenCode), 0644))
	plainConfig := gormcngen.NewConfigs([]any{&Plain{}}, options, path).
		WithNestedTypeNames(map[reflect.Type]string{
			reflect.TypeFor[gorm.Model](): "ModelColumns",
		})
	require.PanicsWithError(t, "nested columns type ModelColumns at Plain.Model conflicts with a declaration in "+takenPath, plainConfig.Gen)
	require.Equal(t, source, string(rese.A1(os.ReadFile(path))))
	require.Equal(t, takenCode, string(rese.A1(os.ReadFile(takenPath))))

	// The name is the package name of a column type
	// 名字跟列类型用到的包名相同
	plainConfig.WithNestedTypeNames(map[reflect.Type]string{
		reflect.TypeFor[gorm.Model](): "time",
	})
	require.PanicsWithError(t, "nested columns type time at Plain.Model conflicts with a package name in the generated columns", plainConfig.Gen)
	require.Equal(t, source, string(rese.A1(os.ReadFile(path))))
}

// TestCodeGenerationConfig_DisableTableColumns checks that turning TableColumns() off takes the generated one out of the file,
// while a handwritten one on a different type stays
//
// TestCodeGenerationConfig_DisableTableColumns 检查关掉 TableColumns() 后，文件里之前生成的那个被移除，其他类型上手写的保留
func TestCodeGenerationConfig_DisableTableColumns(t *testing.T) {
	path := filepath.Join(t.TempDir(), "models.gen.go")
	require.NoError(t, os.WriteFile(path, []byte(`package models

func (*Other) TableColumns() int {
	return 42
}
`), 0644))

	const clause = `package models

import "github.com/yylego/gormcnm"

func (*Other) TableColumns() int {
	return 42
}
`
	options := gormcngen.NewOptions()
	cfg := gormcngen.NewConfigs([]any{&Example{}}, options, path).
		WithGeneratedFromPos("models.gen_test.go:20")
	cfg.Gen()
	require.Equal(t, exampleHeading+clause+exampleColumnsMethod+exampleTableColumnsMethod+exampleColumnsStruct, string(rese.A1(os.ReadFile(path))))

	options.WithTableColumns(false)
	cfg.Gen()
	require.Equal(t, exampleHeading+clause+`
func (c *Example) Columns() *ExampleColumns {
	return &ExampleColumns{
		// Auto-generated: column names and types mapping. DO NOT EDIT. // 自动生成：列名和类型映射。请勿编辑。
		Name: gormcnm.Cnm(c.Name, "name"),
		Type: gormcnm.Cnm(c.Type, "type"),
		Rank: gormcnm.Cnm(c.Rank, "rank"),
	}
}
`+exampleColumnsStruct, string(rese.A1(os.ReadFile(path))))
}

// TestCodeGenerationConfig_ColumnsMethod checks that WithColumnsMethod(false) keeps a missing Columns() out
// TestCodeGenerationConfig_ColumnsMethod 检查 WithColumnsMethod(false) 时不新增缺失的 Columns()
func TestCodeGenerationConfig_ColumnsMethod(t *testing.T) {
	path := filepath.Join(t.TempDir(), "models.gen.go")
	require.NoError(t, os.WriteFile(path, []byte("package models\n"), 0644))

	options := gormcngen.NewOptions().
		WithColumnsMethod(false)
	gormcngen.NewConfigs([]any{&Example{}}, options, path).
		WithGeneratedFromPos("models.gen_test.go:20").
		Gen()

	const body = "package models\n\nimport \"github.com/yylego/gormcnm\"\n" + exampleTableColumnsMethod + exampleColumnsStruct
	require.Equal(t, exampleHeading+body, string(rese.A1(os.ReadFile(path))))
}

// TestCodeGenerationConfig_MatchIgnoreExportable checks that an existing columns struct gets found regardless of the case of its first rune
// TestCodeGenerationConfig_MatchIgnoreExportable 检查已有的列结构体不论首字母大小写都能被找到
func TestCodeGenerationConfig_MatchIgnoreExportable(t *testing.T) {
	t.Run("case-1", func(t *testing.T) {
		// With the match, the exported struct takes the place of the unexported one
		// 打开匹配时，不导出的结构体被替换成导出的
		path := filepath.Join(t.TempDir(), "models.gen.go")
		require.NoError(t, os.WriteFile(path, []byte("package models\n\ntype exampleColumns struct{}\n"), 0644))

		gormcngen.NewConfigs([]any{&Example{}}, gormcngen.NewOptions(), path).
			WithGeneratedFromPos("models.gen_test.go:20").
			Gen()

		const body = "package models\n\nimport \"github.com/yylego/gormcnm\"\n" + exampleColumnsStruct + exampleColumnsMethod + exampleTableColumnsMethod
		require.Equal(t, exampleHeading+body, string(rese.A1(os.ReadFile(path))))
	})

	t.Run("case-2", func(t *testing.T) {
		// Without it, the unexported struct stays and the exported one gets added
		// 关掉匹配时，不导出的结构体保留，另外新增导出的
		path := filepath.Join(t.TempDir(), "models.gen.go")
		require.NoError(t, os.WriteFile(path, []byte("package models\n\ntype exampleColumns struct{}\n"), 0644))

		options := gormcngen.NewOptions().
			WithMatchIgnoreExportable(false)
		gormcngen.NewConfigs([]any{&Example{}}, options, path).
			WithGeneratedFromPos("models.gen_test.go:20").
			Gen()

		const body = "package models\n\nimport \"github.com/yylego/gormcnm\"\n\ntype exampleColumns struct{}\n" + exampleColumnsMethod + exampleTableColumnsMethod + exampleColumnsStruct
		require.Equal(t, exampleHeading+body, string(rese.A1(os.ReadFile(path))))
	})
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

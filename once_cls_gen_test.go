// Package gormcngen_test validates SchemaConfig with one GORM struct code generation
// Auto tests schema parsing, options configuration, and output generation
// Demonstrates various generation modes including tag handling and field output
//
// gormcngen_test 验证 SchemaConfig 的单模型代码生成
// 自动测试 schema 解析、选项配置和输出生成
// 演示包括标签处理和字段过滤在内的各种生成模式
package gormcngen_test

import (
	"database/sql"
	"io"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/yylego/gormcngen"
	"github.com/yylego/rese"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

func TestGen(t *testing.T) {
	type Example struct {
		ID        int32     `gorm:"column:id;primaryKey;autoIncrement:true" json:"id"`
		Name      string    `gorm:"not null,type:text"`
		CreatedAt time.Time `gorm:"autoCreateTime"`
		UpdatedAt time.Time `gorm:"autoUpdateTime"`
	}

	output := gormcngen.NewSchemaConfig(&Example{}, gormcngen.NewOptions()).Gen()
	t.Log(output.MethodCode())
	t.Log(output.TableColumnsCode())
	t.Log(output.StructCode())

	// With the default options, Columns() goes through TableColumns() with the plain decoration,
	// and each column takes its type from its field, so a type mismatch fails at compile time
	// 默认选项下 Columns() 经由 TableColumns() 并传入不加修饰的装饰器，
	// 每一列的类型都来自它的字段，类型对不上编译就报错
	require.Contains(t, output.MethodCode(), "func (c*Example) Columns() *ExampleColumns {")
	require.Contains(t, output.MethodCode(), "return c.TableColumns(gormcnm.NewPlainDecoration())")
	require.Contains(t, output.TableColumnsCode(), "func (c*Example) TableColumns(decoration gormcnm.ColumnNameDecoration) *ExampleColumns {")
	require.Contains(t, output.TableColumnsCode(), `ID:gormcnm.Cmn(c.ID, "id", decoration),`)
	require.Contains(t, output.TableColumnsCode(), `CreatedAt:gormcnm.Cmn(c.CreatedAt, "created_at", decoration),`)
	require.Contains(t, output.StructCode(), "type ExampleColumns struct{")
	require.Contains(t, output.StructCode(), "gormcnm.ColumnOperationClass")
	require.Contains(t, output.StructCode(), "ID gormcnm.ColumnName[int32]")
	require.Contains(t, output.StructCode(), "CreatedAt gormcnm.ColumnName[time.Time]")
	require.Equal(t, map[string]bool{"github.com/yylego/gormcnm": true, "time": true}, output.PkgImports())
}

func TestGen_TypeCheck(t *testing.T) {
	type Example struct {
		ID   int32
		Name string
	}

	options := gormcngen.NewOptions().
		WithTableColumns(false)

	output := gormcngen.NewSchemaConfig(&Example{}, options).Gen()
	t.Log(output.MethodCode())

	// Without TableColumns(), Columns() passes each field to gormcnm.Cnm itself
	// 不生成 TableColumns() 时，Columns() 自己把每个字段传给 gormcnm.Cnm
	require.Contains(t, output.MethodCode(), `ID:gormcnm.Cnm(c.ID, "id"),`)
	require.Contains(t, output.MethodCode(), `Name:gormcnm.Cnm(c.Name, "name"),`)

	// Turning the type check off gives plain names
	// 关掉类型检查得到普通的字符串名
	plainOutput := gormcngen.NewSchemaConfig(&Example{}, options.WithTypeCheck(false)).Gen()
	t.Log(plainOutput.MethodCode())
	require.Contains(t, plainOutput.MethodCode(), `ID:"id",`)
	require.Contains(t, plainOutput.MethodCode(), `Name:"name",`)
}

func TestGen_RecvName(t *testing.T) {
	type Example struct {
		ID int32
	}

	options := gormcngen.NewOptions().
		WithRecvName("example")

	output := gormcngen.NewSchemaConfig(&Example{}, options).Gen()
	t.Log(output.MethodCode())

	require.Contains(t, output.MethodCode(), "func (example*Example) Columns() *ExampleColumns {")
	require.Contains(t, output.TableColumnsCode(), `ID:gormcnm.Cmn(example.ID, "id", decoration),`)
}

// TestGen_RecvName_Blank checks that a blank recv name with the type check on, the same with TableColumns(), panics with the option to set
// TestGen_RecvName_Blank 检查接收者名为空却开着类型检查或 TableColumns() 时，panic 里会写明要设的选项
func TestGen_RecvName_Blank(t *testing.T) {
	type Example struct {
		ID int32
	}

	config := gormcngen.NewSchemaConfig(&Example{}, gormcngen.NewOptions().WithRecvName(""))
	defer func() {
		cause, ok := recover().(error)
		require.True(t, ok)
		require.Contains(t, cause.Error(), "WithRecvName(name)")
	}()
	config.Gen()
}

func TestGen_UseTagName(t *testing.T) {
	type Example struct {
		ID        int32     `gorm:"column:id;primaryKey;autoIncrement:true" json:"id"`
		Name      string    `gorm:"not null,type:text" form:"name" json:"name" validate:"required" cnm:"V名称"`
		CreatedAt time.Time `gorm:"autoCreateTime"`
		UpdatedAt time.Time `gorm:"autoUpdateTime"`
	}

	options := gormcngen.NewOptions().
		WithUseTagName(true)

	output := gormcngen.NewSchemaConfig(&Example{}, options).Gen()
	t.Log(output.StructCode())

	// The cnm tag names the field, the untagged ones keep the Go names
	// cnm 标签给字段命名，没打标签的保留 Go 字段名
	require.Contains(t, output.TableColumnsCode(), `V名称:gormcnm.Cmn(c.Name, "name", decoration),`)
	require.Contains(t, output.TableColumnsCode(), `ID:gormcnm.Cmn(c.ID, "id", decoration),`)
	require.Contains(t, output.StructCode(), "V名称 gormcnm.ColumnName[string]")
	require.NotContains(t, output.StructCode(), "Name gormcnm.ColumnName[string]")
}

func TestGen_ExcludeUntaggedFields(t *testing.T) {
	type Example struct {
		ID        int32     `gorm:"column:id;primaryKey;autoIncrement:true" json:"id"`
		Name      string    `gorm:"not null,type:text" form:"name" json:"name" validate:"required" cnm:"V名称"`
		CreatedAt time.Time `gorm:"autoCreateTime"`
		UpdatedAt time.Time `gorm:"autoUpdateTime"`
	}

	options := gormcngen.NewOptions().
		WithUseTagName(true).
		WithExcludeUntaggedFields(true)

	output := gormcngen.NewSchemaConfig(&Example{}, options).Gen()
	t.Log(output.StructCode())

	// Just the tagged field comes out
	// 只剩打了标签的字段
	require.Contains(t, output.StructCode(), "V名称 gormcnm.ColumnName[string]")
	require.NotContains(t, output.StructCode(), "ID gormcnm.ColumnName")
	require.NotContains(t, output.StructCode(), "CreatedAt gormcnm.ColumnName")
	require.NotContains(t, output.TableColumnsCode(), `"id"`)
}

func TestGen_HasOneAssociation(t *testing.T) {
	type Profile struct {
		ID        uint
		Bio       string
		ExampleID uint // 外键
	}

	type Example struct {
		ID      uint
		Name    string
		Profile Profile `gorm:"foreignKey:ExampleID"`
	}

	output := gormcngen.NewSchemaConfig(&Example{}, gormcngen.NewOptions()).Gen()
	t.Log(output.StructCode())

	// The association has no column in the table, so it gets no column
	// 关联字段在表里没有对应的列，所以不生成列
	require.Contains(t, output.StructCode(), "ID gormcnm.ColumnName[uint]")
	require.Contains(t, output.StructCode(), "Name gormcnm.ColumnName[string]")
	require.NotContains(t, output.StructCode(), "Profile")
	require.NotContains(t, output.TableColumnsCode(), "Profile")
}

// TestGen_DuplicateFieldName checks that two fields with one name panic with both of them named, instead of giving code that fails to compile
// TestGen_DuplicateFieldName 检查两个字段同名时 panic 并写明是哪两个字段，而不是生成编译不过的代码
func TestGen_DuplicateFieldName(t *testing.T) {
	type Example struct {
		ID    int32
		Code  string `cnm:"VCode"`
		Title string `cnm:"VCode"`
	}

	config := gormcngen.NewSchemaConfig(&Example{}, gormcngen.NewOptions().WithUseTagName(true))
	defer func() {
		cause, ok := recover().(error)
		require.True(t, ok)
		require.Contains(t, cause.Error(), "VCode")
		require.Contains(t, cause.Error(), "Code and Title")
	}()
	config.Gen()
}

type compositeTag struct{ Name string }

type compositeBox[T any] struct{ Value T }

type compositeRow struct {
	ID     uint
	Pinned *compositeTag              `gorm:"serializer:json"`
	Tags   []compositeTag             `gorm:"serializer:json"`
	Times  []time.Time                `gorm:"serializer:json"`
	Named  map[string]compositeTag    `gorm:"serializer:json"`
	Grid   [2]compositeTag            `gorm:"serializer:json"`
	Box    compositeBox[compositeTag] `gorm:"serializer:json"`
	Expire sql.Null[time.Time]
	Picked sql.Null[compositeTag]
}

// TestGen_CompositeFieldTypes checks that composite and generic field types come out as valid Go source in the struct's own package.
// Types of that package keep bare names, and each package the types touch lands in the imports.
//
// TestGen_CompositeFieldTypes 验证复合类型和泛型类型的字段，生成的是模型包里合法的 Go 源码。
// 模型包内的类型不加包名，类型用到的每个包都进入导入列表。
func TestGen_CompositeFieldTypes(t *testing.T) {
	output := gormcngen.NewSchemaConfig(&compositeRow{}, gormcngen.NewOptions()).Gen()
	t.Log(output.StructCode())

	for _, want := range []string{
		"Pinned gormcnm.ColumnName[*compositeTag]",
		"Tags gormcnm.ColumnName[[]compositeTag]",
		"Times gormcnm.ColumnName[[]time.Time]",
		"Named gormcnm.ColumnName[map[string]compositeTag]",
		"Grid gormcnm.ColumnName[[2]compositeTag]",
		"Box gormcnm.ColumnName[compositeBox[compositeTag]]",
		"Expire gormcnm.ColumnName[sql.Null[time.Time]]",
		"Picked gormcnm.ColumnName[sql.Null[compositeTag]]",
	} {
		require.Contains(t, output.StructCode(), want)
	}
	require.Equal(t, map[string]bool{
		"github.com/yylego/gormcnm": true,
		"time":                      true,
		"database/sql":              true,
	}, output.PkgImports())
}

type embedContact struct {
	Name  string
	Phone string
}

type embedProfile struct {
	ID     uint
	PostID uint
}

type embedPost struct {
	gorm.Model
	Name    string
	Contact embedContact  `gorm:"embedded;embeddedPrefix:contact_"`
	Backup  *embedContact `gorm:"embedded;embeddedPrefix:backup_"`
	Profile embedProfile  `gorm:"foreignKey:PostID"`
}

// TestGen_EmbeddedFields checks the embedding cases: anonymous embedding keeps bare field names,
// a named embedded struct adds its name in front and reads through it, and a *T one writes the column name as-is.
// Associations map to no column and get skipped.
//
// TestGen_EmbeddedFields 验证嵌入的几种情况：匿名嵌入保持原字段名，
// 具名嵌入结构体在前面加上它的名字并经由它取值，指针嵌入直接写列名。
// 关联关系没有对应的列，不生成。
func TestGen_EmbeddedFields(t *testing.T) {
	options := gormcngen.NewOptions().
		WithTableColumns(false)

	output := gormcngen.NewSchemaConfig(&embedPost{}, options).Gen()
	t.Log(output.MethodCode())

	for _, want := range []string{
		`ID:gormcnm.Cnm(c.ID, "id"),`,
		`Name:gormcnm.Cnm(c.Name, "name"),`,
		`ContactName:gormcnm.Cnm(c.Contact.Name, "contact_name"),`,
		`ContactPhone:gormcnm.Cnm(c.Contact.Phone, "contact_phone"),`,
		`BackupName:"backup_name",`,
		`BackupPhone:"backup_phone",`,
	} {
		require.Contains(t, output.MethodCode(), want)
	}
	require.NotContains(t, output.MethodCode(), "Profile")

	tableOutput := gormcngen.NewSchemaConfig(&embedPost{}, options.WithTableColumns(true)).Gen()
	require.Contains(t, tableOutput.TableColumnsCode(), `ContactName:gormcnm.Cmn(c.Contact.Name, "contact_name", decoration),`)
	require.Contains(t, tableOutput.TableColumnsCode(), `BackupName:gormcnm.New[string](decoration.DecorateColumnName("backup_name")),`)
}

func TestGen_TableColumns(t *testing.T) {
	type Example struct {
		ID   int32
		Name string `cnm:"V名称"`
	}

	// Turning TableColumns() off gives a stub that panics, so a mistaken use of it gets noticed
	// 关掉 TableColumns() 时生成一个会 panic 的占位实现，误调用时能发现
	output := gormcngen.NewSchemaConfig(&Example{}, gormcngen.NewOptions().WithTableColumns(false)).Gen()
	t.Log(output.TableColumnsCode())
	require.Contains(t, output.TableColumnsCode(), `panic("METHOD ExampleColumns.TableColumns IS NOT IMPLEMENTED")`)
	require.NotContains(t, output.MethodCode(), "TableColumns")
}

func TestGen_ExportedColumns(t *testing.T) {
	type Example struct {
		ID int32
	}

	output := gormcngen.NewSchemaConfig(&Example{}, gormcngen.NewOptions().WithExportedColumns(false)).Gen()
	require.Contains(t, output.StructCode(), "type exampleColumns struct{")
	require.Contains(t, output.MethodCode(), "func (c*Example) Columns() *exampleColumns {")
}

func TestGen_EmbedColumnOperations(t *testing.T) {
	type Example struct {
		ID int32
	}

	output := gormcngen.NewSchemaConfig(&Example{}, gormcngen.NewOptions().WithEmbedColumnOperations(false)).Gen()
	require.NotContains(t, output.StructCode(), "gormcnm.ColumnOperationClass")
	require.Contains(t, output.StructCode(), "ID gormcnm.ColumnName[int32]")
}

func TestGen_TagKeyName(t *testing.T) {
	type Example struct {
		ID   int32
		Name string `zh:"V名称"`
	}

	options := gormcngen.NewOptions().
		WithUseTagName(true).
		WithTagKeyName("zh")

	output := gormcngen.NewSchemaConfig(&Example{}, options).Gen()
	require.Contains(t, output.StructCode(), "V名称 gormcnm.ColumnName[string]")
}

// captureStdout runs the function and gives back what it printed
// captureStdout 运行函数并返回它打印的内容
func captureStdout(t *testing.T, run func()) string {
	readEnd, writeEnd, err := os.Pipe()
	require.NoError(t, err)
	stdout := os.Stdout
	os.Stdout = writeEnd
	run()
	os.Stdout = stdout
	require.NoError(t, writeEnd.Close())
	data, err := io.ReadAll(readEnd)
	require.NoError(t, err)
	return string(data)
}

// TestShowSchema prints the fields and the associations of a struct, in English and in Chinese
// TestShowSchema 用英文和中文打印模型的字段和关联
func TestShowSchema(t *testing.T) {
	type Profile struct {
		ID        uint
		ExampleID uint
	}

	type Example struct {
		ID      uint
		Name    string
		Profile Profile `gorm:"foreignKey:ExampleID"`
	}

	sch := rese.P1(schema.Parse(&Example{}, &sync.Map{}, schema.NamingStrategy{}))

	require.Contains(t, captureStdout(t, func() { gormcngen.ShowSchemaEnglish(sch) }), "DB Field Name: name")
	require.Contains(t, captureStdout(t, func() { gormcngen.ShowSchemaChinese(sch) }), "DB字段名: name")
	require.Contains(t, captureStdout(t, func() { gormcngen.ShowSchemaRelationshipsEnglish(sch) }), "Association: Profile")
	require.Contains(t, captureStdout(t, func() { gormcngen.ShowSchemaRelationshipsChinese(sch) }), "关联字段: Profile")
}

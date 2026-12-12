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

	// With the default options, Columns() goes through TableColumns() with the plain decoration,
	// and each column takes its type from its field, so a type mismatch fails at compile time
	// 默认选项下 Columns() 经由 TableColumns() 并传入不加修饰的装饰器，
	// 每一列的类型都来自它的字段，类型对不上编译就报错
	require.Equal(t, `func (c*Example) Columns() *ExampleColumns {
	return c.TableColumns(gormcnm.NewPlainDecoration())
}`, output.MethodCode())

	require.Equal(t, `func (c*Example) TableColumns(decoration gormcnm.ColumnNameDecoration) *ExampleColumns {
	return &ExampleColumns{
	// Auto-generated: column mapping in table operations. DO NOT EDIT. // 自动生成：表操作的列映射。请勿编辑。
		 ID:gormcnm.Cmn(c.ID, "id", decoration),
		 Name:gormcnm.Cmn(c.Name, "name", decoration),
		 CreatedAt:gormcnm.Cmn(c.CreatedAt, "created_at", decoration),
		 UpdatedAt:gormcnm.Cmn(c.UpdatedAt, "updated_at", decoration),
	}
}`, output.TableColumnsCode())

	require.Equal(t, `type ExampleColumns struct{
	 // Auto-generated: embedding operation functions to make it simple to use. DO NOT EDIT. // 自动生成：嵌入操作函数便于使用。请勿编辑。
	 gormcnm.ColumnOperationClass
	 // Auto-generated: column names and types in database table. DO NOT EDIT. // 自动生成：数据库表的列名和类型。请勿编辑。
	 ID gormcnm.ColumnName[int32]
	 Name gormcnm.ColumnName[string]
	 CreatedAt gormcnm.ColumnName[time.Time]
	 UpdatedAt gormcnm.ColumnName[time.Time]
}`, output.StructCode())

	require.Equal(t, map[string]bool{"github.com/yylego/gormcnm": true, "time": true}, output.PkgImports())
}

func TestGen_TypeCheck(t *testing.T) {
	type Example struct {
		ID   int32
		Name string
	}

	t.Run("case-1", func(t *testing.T) {
		// Without TableColumns(), Columns() passes each field to gormcnm.Cnm itself
		// 不生成 TableColumns() 时，Columns() 自己把每个字段传给 gormcnm.Cnm
		options := gormcngen.NewOptions().
			WithTableColumns(false)

		output := gormcngen.NewSchemaConfig(&Example{}, options).Gen()
		require.Equal(t, `func (c*Example) Columns() *ExampleColumns {
	return &ExampleColumns{
	// Auto-generated: column names and types mapping. DO NOT EDIT. // 自动生成：列名和类型映射。请勿编辑。
		 ID:gormcnm.Cnm(c.ID, "id"),
		 Name:gormcnm.Cnm(c.Name, "name"),
	}
}`, output.MethodCode())
	})

	t.Run("case-2", func(t *testing.T) {
		// Turning the type check off gives plain names
		// 关掉类型检查得到普通的字符串名
		options := gormcngen.NewOptions().
			WithTableColumns(false).
			WithTypeCheck(false)

		output := gormcngen.NewSchemaConfig(&Example{}, options).Gen()
		require.Equal(t, `func (c*Example) Columns() *ExampleColumns {
	return &ExampleColumns{
	// Auto-generated: column names and types mapping. DO NOT EDIT. // 自动生成：列名和类型映射。请勿编辑。
		 ID:"id",
		 Name:"name",
	}
}`, output.MethodCode())
	})

	t.Run("case-3", func(t *testing.T) {
		// With TableColumns(), turning the type check off writes the column types out
		// 生成 TableColumns() 时关掉类型检查，列类型直接写在代码里
		options := gormcngen.NewOptions().
			WithTypeCheck(false)

		output := gormcngen.NewSchemaConfig(&Example{}, options).Gen()
		require.Equal(t, `func (c*Example) TableColumns(decoration gormcnm.ColumnNameDecoration) *ExampleColumns {
	return &ExampleColumns{
	// Auto-generated: column mapping in table operations. DO NOT EDIT. // 自动生成：表操作的列映射。请勿编辑。
		 ID:gormcnm.New[int32](decoration.DecorateColumnName("id")),
		 Name:gormcnm.New[string](decoration.DecorateColumnName("name")),
	}
}`, output.TableColumnsCode())
	})
}

func TestGen_RecvName(t *testing.T) {
	type Example struct {
		ID int32
	}

	options := gormcngen.NewOptions().
		WithRecvName("example")

	output := gormcngen.NewSchemaConfig(&Example{}, options).Gen()
	require.Equal(t, `func (example*Example) Columns() *ExampleColumns {
	return example.TableColumns(gormcnm.NewPlainDecoration())
}`, output.MethodCode())
	require.Equal(t, `func (example*Example) TableColumns(decoration gormcnm.ColumnNameDecoration) *ExampleColumns {
	return &ExampleColumns{
	// Auto-generated: column mapping in table operations. DO NOT EDIT. // 自动生成：表操作的列映射。请勿编辑。
		 ID:gormcnm.Cmn(example.ID, "id", decoration),
	}
}`, output.TableColumnsCode())
}

// TestGen_RecvName_Decoration checks that the decoration param and the recv have distinct names.
// TestGen_RecvName_Decoration 检查参数和接收者各用不同的名字。
func TestGen_RecvName_Decoration(t *testing.T) {
	type Example struct {
		ID int32
	}

	options := gormcngen.NewOptions().WithRecvName("decoration")
	output := gormcngen.NewSchemaConfig(&Example{}, options).Gen()
	require.Equal(t, `func (decoration*Example) TableColumns(columnDecoration gormcnm.ColumnNameDecoration) *ExampleColumns {
	return &ExampleColumns{
	// Auto-generated: column mapping in table operations. DO NOT EDIT. // 自动生成：表操作的列映射。请勿编辑。
		 ID:gormcnm.Cmn(decoration.ID, "id", columnDecoration),
	}
}`, output.TableColumnsCode())
}

// TestGen_RecvName_Blank checks that a blank recv name with the type check on, the same with TableColumns(), panics with the option to set
// TestGen_RecvName_Blank 检查接收者名为空却开着类型检查或 TableColumns() 时，panic 里会写明要设的选项
func TestGen_RecvName_Blank(t *testing.T) {
	type Example struct {
		ID int32
	}

	config := gormcngen.NewSchemaConfig(&Example{}, gormcngen.NewOptions().WithRecvName(""))
	require.PanicsWithError(t, "WithTypeCheck(true) and WithTableColumns(true) need WithRecvName(name), got a blank recv name, type-check=true table-columns=true", func() {
		config.Gen()
	})
}

func TestGen_UseTagName(t *testing.T) {
	type Example struct {
		ID   int32
		Name string `cnm:"V名称"`
	}

	options := gormcngen.NewOptions().
		WithUseTagName(true)

	// The cnm tag names the field, the untagged ones keep the Go names
	// cnm 标签给字段命名，没打标签的保留 Go 字段名
	output := gormcngen.NewSchemaConfig(&Example{}, options).Gen()
	require.Equal(t, `func (c*Example) TableColumns(decoration gormcnm.ColumnNameDecoration) *ExampleColumns {
	return &ExampleColumns{
	// Auto-generated: column mapping in table operations. DO NOT EDIT. // 自动生成：表操作的列映射。请勿编辑。
		 ID:gormcnm.Cmn(c.ID, "id", decoration),
		 V名称:gormcnm.Cmn(c.Name, "name", decoration),
	}
}`, output.TableColumnsCode())
	require.Equal(t, `type ExampleColumns struct{
	 // Auto-generated: embedding operation functions to make it simple to use. DO NOT EDIT. // 自动生成：嵌入操作函数便于使用。请勿编辑。
	 gormcnm.ColumnOperationClass
	 // Auto-generated: column names and types in database table. DO NOT EDIT. // 自动生成：数据库表的列名和类型。请勿编辑。
	 ID gormcnm.ColumnName[int32]
	 V名称 gormcnm.ColumnName[string]
}`, output.StructCode())
}

func TestGen_ExcludeUntaggedFields(t *testing.T) {
	type Example struct {
		ID        int32
		Name      string `cnm:"V名称"`
		CreatedAt time.Time
	}

	options := gormcngen.NewOptions().
		WithUseTagName(true).
		WithExcludeUntaggedFields(true)

	// Just the tagged field comes out
	// 只剩打了标签的字段
	output := gormcngen.NewSchemaConfig(&Example{}, options).Gen()
	require.Equal(t, `func (c*Example) TableColumns(decoration gormcnm.ColumnNameDecoration) *ExampleColumns {
	return &ExampleColumns{
	// Auto-generated: column mapping in table operations. DO NOT EDIT. // 自动生成：表操作的列映射。请勿编辑。
		 V名称:gormcnm.Cmn(c.Name, "name", decoration),
	}
}`, output.TableColumnsCode())
	require.Equal(t, `type ExampleColumns struct{
	 // Auto-generated: embedding operation functions to make it simple to use. DO NOT EDIT. // 自动生成：嵌入操作函数便于使用。请勿编辑。
	 gormcnm.ColumnOperationClass
	 // Auto-generated: column names and types in database table. DO NOT EDIT. // 自动生成：数据库表的列名和类型。请勿编辑。
	 V名称 gormcnm.ColumnName[string]
}`, output.StructCode())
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
	require.Equal(t, `type ExampleColumns struct{
	 // Auto-generated: embedding operation functions to make it simple to use. DO NOT EDIT. // 自动生成：嵌入操作函数便于使用。请勿编辑。
	 gormcnm.ColumnOperationClass
	 // Auto-generated: column names and types in database table. DO NOT EDIT. // 自动生成：数据库表的列名和类型。请勿编辑。
	 ID gormcnm.ColumnName[int32]
	 V名称 gormcnm.ColumnName[string]
}`, output.StructCode())
}

// TestGen_TagOptions_Missing checks that the tag options without WithUseTagName(true) panic with the option to set
// TestGen_TagOptions_Missing 检查设了标签选项却没开 WithUseTagName(true) 时，panic 里写明要设的选项
func TestGen_TagOptions_Missing(t *testing.T) {
	type Example struct {
		ID int32
	}

	config := gormcngen.NewSchemaConfig(&Example{}, gormcngen.NewOptions().WithTagKeyName("zh"))
	require.PanicsWithError(t, "WithTagKeyName(name) and WithExcludeUntaggedFields(true) need WithUseTagName(true), got tag-key-name=\"zh\" exclude-untagged-fields=false", func() {
		config.Gen()
	})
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

	// The association has no column in the table, so it gets no column
	// 关联字段在表里没有对应的列，所以不生成列
	output := gormcngen.NewSchemaConfig(&Example{}, gormcngen.NewOptions()).Gen()
	require.Equal(t, `func (c*Example) TableColumns(decoration gormcnm.ColumnNameDecoration) *ExampleColumns {
	return &ExampleColumns{
	// Auto-generated: column mapping in table operations. DO NOT EDIT. // 自动生成：表操作的列映射。请勿编辑。
		 ID:gormcnm.Cmn(c.ID, "id", decoration),
		 Name:gormcnm.Cmn(c.Name, "name", decoration),
	}
}`, output.TableColumnsCode())
	require.Equal(t, `type ExampleColumns struct{
	 // Auto-generated: embedding operation functions to make it simple to use. DO NOT EDIT. // 自动生成：嵌入操作函数便于使用。请勿编辑。
	 gormcnm.ColumnOperationClass
	 // Auto-generated: column names and types in database table. DO NOT EDIT. // 自动生成：数据库表的列名和类型。请勿编辑。
	 ID gormcnm.ColumnName[uint]
	 Name gormcnm.ColumnName[string]
}`, output.StructCode())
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
	require.PanicsWithError(t, "columns struct ExampleColumns gets the field name VCode twice, from Code and Title, rename one through the cnm tag with WithUseTagName(true)", func() {
		config.Gen()
	})
}

type compositeTag struct {
	Name string
}

type compositeBox[T any] struct {
	Value T
}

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
	Review struct {
		Tag  compositeTag `json:"tag"`
		Time time.Time
	} `gorm:"serializer:json"`
}

// TestGen_CompositeFieldTypes checks that composite and generic field types come out as valid Go source in the struct's own package.
// Types of that package keep bare names, and each package the types touch lands in the imports.
//
// TestGen_CompositeFieldTypes 验证复合类型和泛型类型的字段，生成的是模型包里合法的 Go 源码。
// 模型包内的类型不加包名，类型用到的每个包都进入导入列表。
func TestGen_CompositeFieldTypes(t *testing.T) {
	output := gormcngen.NewSchemaConfig(&compositeRow{}, gormcngen.NewOptions()).Gen()

	require.Equal(t, `type compositeRowColumns struct{
	 // Auto-generated: embedding operation functions to make it simple to use. DO NOT EDIT. // 自动生成：嵌入操作函数便于使用。请勿编辑。
	 gormcnm.ColumnOperationClass
	 // Auto-generated: column names and types in database table. DO NOT EDIT. // 自动生成：数据库表的列名和类型。请勿编辑。
	 ID gormcnm.ColumnName[uint]
	 Pinned gormcnm.ColumnName[*compositeTag]
	 Tags gormcnm.ColumnName[[]compositeTag]
	 Times gormcnm.ColumnName[[]time.Time]
	 Named gormcnm.ColumnName[map[string]compositeTag]
	 Grid gormcnm.ColumnName[[2]compositeTag]
	 Box gormcnm.ColumnName[compositeBox[compositeTag]]
	 Expire gormcnm.ColumnName[sql.Null[time.Time]]
	 Picked gormcnm.ColumnName[sql.Null[compositeTag]]
	 Review gormcnm.ColumnName[struct{Tag compositeTag "json:\"tag\""; Time time.Time}]
}`, output.StructCode())

	require.Equal(t, map[string]bool{
		"github.com/yylego/gormcnm": true,
		"time":                      true,
		"database/sql":              true,
	}, output.PkgImports())
}

type V标签 struct {
	Name string
}

// TestGen_GenericTypeArgs checks generic fields whose type args are a Chinese type name, a map, and an unnamed struct whose tag holds a dot
// TestGen_GenericTypeArgs 检查泛型字段的类型参数：中文类型名、map，以及标签里带点的匿名结构体
func TestGen_GenericTypeArgs(t *testing.T) {
	type Example struct {
		Tag    compositeBox[V标签]                     `gorm:"serializer:json"`
		Times  compositeBox[map[string][]*time.Time] `gorm:"serializer:json"`
		Review compositeBox[struct {
			Time time.Time `json:"a.b"`
		}] `gorm:"serializer:json"`
	}

	output := gormcngen.NewSchemaConfig(&Example{}, gormcngen.NewOptions()).Gen()
	require.Equal(t, `type ExampleColumns struct{
	 // Auto-generated: embedding operation functions to make it simple to use. DO NOT EDIT. // 自动生成：嵌入操作函数便于使用。请勿编辑。
	 gormcnm.ColumnOperationClass
	 // Auto-generated: column names and types in database table. DO NOT EDIT. // 自动生成：数据库表的列名和类型。请勿编辑。
	 Tag gormcnm.ColumnName[compositeBox[V标签]]
	 Times gormcnm.ColumnName[compositeBox[map[string][]*time.Time]]
	 Review gormcnm.ColumnName[compositeBox[struct { Time time.Time "json:\"a.b\"" }]]
}`, output.StructCode())

	require.Equal(t, map[string]bool{
		"github.com/yylego/gormcnm": true,
		"time":                      true,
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
	t.Run("case-1", func(t *testing.T) {
		options := gormcngen.NewOptions().
			WithTableColumns(false)

		output := gormcngen.NewSchemaConfig(&embedPost{}, options).Gen()
		require.Equal(t, `func (c*embedPost) Columns() *embedPostColumns {
	return &embedPostColumns{
	// Auto-generated: column names and types mapping. DO NOT EDIT. // 自动生成：列名和类型映射。请勿编辑。
		 ID:gormcnm.Cnm(c.ID, "id"),
		 CreatedAt:gormcnm.Cnm(c.CreatedAt, "created_at"),
		 UpdatedAt:gormcnm.Cnm(c.UpdatedAt, "updated_at"),
		 DeletedAt:gormcnm.Cnm(c.DeletedAt, "deleted_at"),
		 Name:gormcnm.Cnm(c.Name, "name"),
		 ContactName:gormcnm.Cnm(c.Contact.Name, "contact_name"),
		 ContactPhone:gormcnm.Cnm(c.Contact.Phone, "contact_phone"),
		 BackupName:"backup_name",
		 BackupPhone:"backup_phone",
	}
}`, output.MethodCode())
	})

	t.Run("case-2", func(t *testing.T) {
		output := gormcngen.NewSchemaConfig(&embedPost{}, gormcngen.NewOptions()).Gen()
		require.Equal(t, `func (c*embedPost) TableColumns(decoration gormcnm.ColumnNameDecoration) *embedPostColumns {
	return &embedPostColumns{
	// Auto-generated: column mapping in table operations. DO NOT EDIT. // 自动生成：表操作的列映射。请勿编辑。
		 ID:gormcnm.Cmn(c.ID, "id", decoration),
		 CreatedAt:gormcnm.Cmn(c.CreatedAt, "created_at", decoration),
		 UpdatedAt:gormcnm.Cmn(c.UpdatedAt, "updated_at", decoration),
		 DeletedAt:gormcnm.Cmn(c.DeletedAt, "deleted_at", decoration),
		 Name:gormcnm.Cmn(c.Name, "name", decoration),
		 ContactName:gormcnm.Cmn(c.Contact.Name, "contact_name", decoration),
		 ContactPhone:gormcnm.Cmn(c.Contact.Phone, "contact_phone", decoration),
		 BackupName:gormcnm.New[string](decoration.DecorateColumnName("backup_name")),
		 BackupPhone:gormcnm.New[string](decoration.DecorateColumnName("backup_phone")),
	}
}`, output.TableColumnsCode())
	})
}

// TestGen_ShadowedField checks an embedded field that a field of the struct shadows: the generated code reads it through the embedded struct
// TestGen_ShadowedField 检查嵌入字段被外层同名字段遮住的情况：生成的代码经由嵌入结构体读取它
func TestGen_ShadowedField(t *testing.T) {
	type Contact struct {
		Name string
	}
	type Profile struct {
		Contact `gorm:"embeddedPrefix:contact_"`
		Name    int `cnm:"NameCode"`
	}

	options := gormcngen.NewOptions().
		WithUseTagName(true)

	output := gormcngen.NewSchemaConfig(&Profile{}, options).Gen()
	require.Equal(t, `func (c*Profile) TableColumns(decoration gormcnm.ColumnNameDecoration) *ProfileColumns {
	return &ProfileColumns{
	// Auto-generated: column mapping in table operations. DO NOT EDIT. // 自动生成：表操作的列映射。请勿编辑。
		 Name:gormcnm.Cmn(c.Contact.Name, "contact_name", decoration),
		 NameCode:gormcnm.Cmn(c.Name, "name", decoration),
	}
}`, output.TableColumnsCode())
}

// TestGen_ModelID checks a struct that embeds gorm.Model and declares its own ID: the column comes out once, with the type of its own field
// TestGen_ModelID 检查内嵌 gorm.Model 又自己声明 ID 的模型：这一列只生成一次，类型取自己声明的字段
func TestGen_ModelID(t *testing.T) {
	type Document struct {
		gorm.Model
		ID string `gorm:"primaryKey"`
	}

	t.Run("case-1", func(t *testing.T) {
		output := gormcngen.NewSchemaConfig(&Document{}, gormcngen.NewOptions()).Gen()
		require.Equal(t, `type DocumentColumns struct{
	 // Auto-generated: embedding operation functions to make it simple to use. DO NOT EDIT. // 自动生成：嵌入操作函数便于使用。请勿编辑。
	 gormcnm.ColumnOperationClass
	 // Auto-generated: column names and types in database table. DO NOT EDIT. // 自动生成：数据库表的列名和类型。请勿编辑。
	 CreatedAt gormcnm.ColumnName[time.Time]
	 UpdatedAt gormcnm.ColumnName[time.Time]
	 DeletedAt gormcnm.ColumnName[gorm.DeletedAt]
	 ID gormcnm.ColumnName[string]
}`, output.StructCode())
	})

	t.Run("case-2", func(t *testing.T) {
		options := gormcngen.NewOptions().
			WithNestedColumns(true)

		output := gormcngen.NewSchemaConfig(&Document{}, options).Gen()
		require.Equal(t, `type DocumentColumns struct{
	 // Auto-generated: embedding operation functions to make it simple to use. DO NOT EDIT. // 自动生成：嵌入操作函数便于使用。请勿编辑。
	 gormcnm.ColumnOperationClass
	 // Auto-generated: column names and types in database table. DO NOT EDIT. // 自动生成：数据库表的列名和类型。请勿编辑。
	 Model struct {
		 CreatedAt gormcnm.ColumnName[time.Time]
		 UpdatedAt gormcnm.ColumnName[time.Time]
		 DeletedAt gormcnm.ColumnName[gorm.DeletedAt]
	}
	 ID gormcnm.ColumnName[string]
}`, output.StructCode())
	})
}

// TestGen_NestedColumns checks nested columns at two levels, with the cnm tag naming the column inside its group
// and the recv named "cols", the same name that the generated code gives its variable, so the variable takes a different one
//
// TestGen_NestedColumns 检查两层嵌套的列：cnm 标签给分组里的列命名；
// 接收者也叫 "cols" 时，生成代码里的变量换一个名字，避免重名
func TestGen_NestedColumns(t *testing.T) {
	type Contact struct {
		Code string `cnm:"Label"`
	}
	type Details struct {
		Contact *Contact `gorm:"embedded;embeddedPrefix:contact_"`
	}
	type Profile struct {
		Details Details `gorm:"embedded;embeddedPrefix:details_"`
	}
	options := gormcngen.NewOptions().
		WithUseTagName(true).
		WithNestedColumns(true).
		WithRecvName("cols").
		WithTableColumns(false)
	output := gormcngen.NewSchemaConfig(&Profile{}, options).Gen()
	require.Equal(t, `func (cols*Profile) Columns() *ProfileColumns {
	// Auto-generated: column names and types mapping. DO NOT EDIT. // 自动生成：列名和类型映射。请勿编辑。
	columns := &ProfileColumns{}
	columns.Details.Contact.Label = "details_contact_code"
	return columns
}`, output.MethodCode())
}

// TestGen_QuotedColumnName checks that a column name holding a quote comes out escaped, so the generated code compiles and keeps the exact name
// TestGen_QuotedColumnName 检查列名里带引号时生成的代码会转义，既能编译又保持原来的列名
func TestGen_QuotedColumnName(t *testing.T) {
	type Details struct {
		Title string `gorm:"column:display\"name"`
	}
	type Record struct {
		Name    string   `gorm:"column:full\"name"`
		Details *Details `gorm:"embedded"`
	}

	t.Run("case-1", func(t *testing.T) {
		output := gormcngen.NewSchemaConfig(&Record{}, gormcngen.NewOptions()).Gen()
		require.Equal(t, `func (c*Record) TableColumns(decoration gormcnm.ColumnNameDecoration) *RecordColumns {
	return &RecordColumns{
	// Auto-generated: column mapping in table operations. DO NOT EDIT. // 自动生成：表操作的列映射。请勿编辑。
		 Name:gormcnm.Cmn(c.Name, "full\"name", decoration),
		 DetailsTitle:gormcnm.New[string](decoration.DecorateColumnName("display\"name")),
	}
}`, output.TableColumnsCode())
	})

	t.Run("case-2", func(t *testing.T) {
		options := gormcngen.NewOptions().
			WithTableColumns(false)

		output := gormcngen.NewSchemaConfig(&Record{}, options).Gen()
		require.Equal(t, `func (c*Record) Columns() *RecordColumns {
	return &RecordColumns{
	// Auto-generated: column names and types mapping. DO NOT EDIT. // 自动生成：列名和类型映射。请勿编辑。
		 Name:gormcnm.Cnm(c.Name, "full\"name"),
		 DetailsTitle:"display\"name",
	}
}`, output.MethodCode())
	})
}

func TestGen_TableColumns(t *testing.T) {
	type Example struct {
		ID int32
	}

	// Turning TableColumns() off gives a stub that panics, so a mistaken use of it gets noticed
	// 关掉 TableColumns() 时生成一个会 panic 的占位实现，误调用时能发现
	output := gormcngen.NewSchemaConfig(&Example{}, gormcngen.NewOptions().WithTableColumns(false)).Gen()
	require.Equal(t, `func (c*Example) TableColumns(decoration gormcnm.ColumnNameDecoration) *ExampleColumns {
	panic("METHOD ExampleColumns.TableColumns IS NOT IMPLEMENTED")
}`, output.TableColumnsCode())
}

func TestGen_ExportedColumns(t *testing.T) {
	type Example struct {
		ID int32
	}

	output := gormcngen.NewSchemaConfig(&Example{}, gormcngen.NewOptions().WithExportedColumns(false)).Gen()
	require.Equal(t, `func (c*Example) Columns() *exampleColumns {
	return c.TableColumns(gormcnm.NewPlainDecoration())
}`, output.MethodCode())
	require.Equal(t, `type exampleColumns struct{
	 // Auto-generated: embedding operation functions to make it simple to use. DO NOT EDIT. // 自动生成：嵌入操作函数便于使用。请勿编辑。
	 gormcnm.ColumnOperationClass
	 // Auto-generated: column names and types in database table. DO NOT EDIT. // 自动生成：数据库表的列名和类型。请勿编辑。
	 ID gormcnm.ColumnName[int32]
}`, output.StructCode())
}

func TestGen_EmbedColumnOperations(t *testing.T) {
	type Example struct {
		ID int32
	}

	output := gormcngen.NewSchemaConfig(&Example{}, gormcngen.NewOptions().WithEmbedColumnOperations(false)).Gen()
	require.Equal(t, `type ExampleColumns struct{
	 // Auto-generated: column names and types in database table. DO NOT EDIT. // 自动生成：数据库表的列名和类型。请勿编辑。
	 ID gormcnm.ColumnName[int32]
}`, output.StructCode())
}

func ExampleShowSchemaEnglish() {
	type Student struct {
		ID   uint   `gorm:"primaryKey"`
		Name string `gorm:"size:100"`
	}

	sch := rese.P1(schema.Parse(&Student{}, &sync.Map{}, schema.NamingStrategy{}))
	gormcngen.ShowSchemaEnglish(sch)

	// Output:
	// ---
	// schema_message Struct name: Student Table name: students Fields: {
	//     Go Field Name: ID  |  Go Type: uint  |  DB Field Name: id  |  DB Type: uint  |  Go Tag: gorm:"primaryKey"
	//     Go Field Name: Name  |  Go Type: string  |  DB Field Name: name  |  DB Type: string  |  Go Tag: gorm:"size:100"
	// }
	// ---
}

func ExampleShowSchemaChinese() {
	type Student struct {
		ID   uint   `gorm:"primaryKey"`
		Name string `gorm:"size:100"`
	}

	sch := rese.P1(schema.Parse(&Student{}, &sync.Map{}, schema.NamingStrategy{}))
	gormcngen.ShowSchemaChinese(sch)

	// Output:
	// ---
	// schema_message 结构体名称: Student 表名: students 字段信息: {
	//     Go字段名: ID  |  Go类型: uint  |  DB字段名: id  |  DB类型: uint  |  Go标签: gorm:"primaryKey"
	//     Go字段名: Name  |  Go类型: string  |  DB字段名: name  |  DB类型: string  |  Go标签: gorm:"size:100"
	// }
	// ---
}

func ExampleShowSchemaRelationshipsEnglish() {
	type Profile struct {
		ID        uint
		StudentID uint
	}
	type Student struct {
		ID      uint
		Profile Profile
	}

	sch := rese.P1(schema.Parse(&Student{}, &sync.Map{}, schema.NamingStrategy{}))
	gormcngen.ShowSchemaRelationshipsEnglish(sch)

	// Output:
	// ---
	// relationships_message Struct name: Student Table name: students Relationships: {
	//     Association: Profile  |  Type: has_one  |  Target: Profile  |  FK Columns: [student_id]
	// }
	// ---
}

func ExampleShowSchemaRelationshipsChinese() {
	type Profile struct {
		ID        uint
		StudentID uint
	}
	type Student struct {
		ID      uint
		Profile Profile
	}

	sch := rese.P1(schema.Parse(&Student{}, &sync.Map{}, schema.NamingStrategy{}))
	gormcngen.ShowSchemaRelationshipsChinese(sch)

	// Output:
	// ---
	// relationships_message 结构体名称: Student 表名: students 关联关系: {
	//     关联字段: Profile  |  关系类型: has_one  |  目标模型: Profile  |  外键列名: [student_id]
	// }
	// ---
}

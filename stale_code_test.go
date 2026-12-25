package gormcngen_test

import (
	htmltemplate "html/template"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	texttemplate "text/template"

	"github.com/stretchr/testify/require"
	"github.com/yylego/gormcngen"
	"github.com/yylego/rese"
	"gorm.io/gorm"
)

// TestConfigs_RenamedStruct checks the code of a struct outside the batch: once the package does not declare the struct, its methods,
// its columns struct and the shared type that nothing else uses get removed; as long as the struct is there, its code stays
//
// TestConfigs_RenamedStruct 检查批次以外的模型的代码：包里不再声明这个模型时，它的方法、列结构体、没有别处使用的共用类型一并移除；
// 模型还在时，它的代码保留
func TestConfigs_RenamedStruct(t *testing.T) {
	type Trainee struct {
		gorm.Model
	}

	root := t.TempDir()
	path := filepath.Join(root, "models.gen.go")
	modelsPath := filepath.Join(root, "models.go")
	require.NoError(t, os.WriteFile(modelsPath, []byte("package gormcngen_test\n\ntype Trainee struct{}\n"), 0644))
	gormcngen.NewConfigs([]any{&Trainee{}}, gormcngen.NewOptions().WithNestedColumns(true), path).
		WithGeneratedFromPos("models.gen_test.go:20").
		WithNestedTypeNames(map[reflect.Type]string{
			reflect.TypeFor[gorm.Model](): "ModelColumns",
		}).
		Gen()
	traineeCode := rese.A1(os.ReadFile(path))

	cfg := gormcngen.NewConfigs([]any{&Example{}}, gormcngen.NewOptions(), path).
		WithGeneratedFromPos("models.gen_test.go:20")

	// Both structs are in the package
	// 两个模型都在包里
	require.NoError(t, os.WriteFile(modelsPath, []byte("package gormcngen_test\n\ntype Trainee struct{}\n\ntype Example struct{}\n"), 0644))
	cfg.Gen()
	require.Equal(t, string(traineeCode)+exampleColumnsMethod+exampleTableColumnsMethod+exampleColumnsStruct, string(rese.A1(os.ReadFile(path))))

	// Trainee becomes Example
	// Trainee 改名为 Example
	require.NoError(t, os.WriteFile(path, traineeCode, 0644))
	require.NoError(t, os.WriteFile(modelsPath, []byte("package gormcngen_test\n\ntype Example struct{}\n"), 0644))
	cfg.Gen()
	const clause = "package gormcngen_test\n\nimport (\n\t\"github.com/yylego/gormcnm\"\n)\n"
	require.Equal(t, exampleHeading+clause+exampleColumnsMethod+exampleTableColumnsMethod+exampleColumnsStruct, string(rese.A1(os.ReadFile(path))))
}

// TestConfigs_PackageNames checks field types from two packages that share the name template
// TestConfigs_PackageNames 检查字段类型来自两个同名包 template 的情况
func TestConfigs_PackageNames(t *testing.T) {
	t.Run("case-1", func(t *testing.T) {
		// The field type moves from text/template to html/template, the new import takes the place of the old one
		// 字段类型从 text/template 换成 html/template，新的导入声明取代旧的
		path := filepath.Join(t.TempDir(), "models.gen.go")
		{
			type Page struct {
				Layout *texttemplate.Template `gorm:"serializer:json"`
			}
			gormcngen.NewConfigs([]any{&Page{}}, gormcngen.NewOptions(), path).Gen()
		}
		type Page struct {
			Layout *htmltemplate.Template `gorm:"serializer:json"`
		}
		gormcngen.NewConfigs([]any{&Page{}}, gormcngen.NewOptions(), path).
			WithGeneratedFromPos("models.gen_test.go:20").
			Gen()

		const want = exampleHeading + `package gormcngen_test

import (
	"html/template"

	"github.com/yylego/gormcnm"
)

func (c *Page) Columns() *PageColumns {
	return c.TableColumns(gormcnm.NewPlainDecoration())
}

func (c *Page) TableColumns(decoration gormcnm.ColumnNameDecoration) *PageColumns {
	return &PageColumns{
		// Auto-generated: column mapping in table operations. DO NOT EDIT. // 自动生成：表操作的列映射。请勿编辑。
		Layout: gormcnm.Cmn(c.Layout, "layout", decoration),
	}
}

type PageColumns struct {
	// Auto-generated: embedding operation functions to make it simple to use. DO NOT EDIT. // 自动生成：嵌入操作函数便于使用。请勿编辑。
	gormcnm.ColumnOperationClass
	// Auto-generated: column names and types in database table. DO NOT EDIT. // 自动生成：数据库表的列名和类型。请勿编辑。
	Layout gormcnm.ColumnName[*template.Template]
}
`
		require.Equal(t, want, string(rese.A1(os.ReadFile(path))))
	})

	t.Run("case-2", func(t *testing.T) {
		// One batch needs both, which one file can not import with the same name, so nothing gets written
		// 同一批里两个都要用，一个文件无法用同一个名字导入它们，所以不写文件
		type Page struct {
			Layout *htmltemplate.Template `gorm:"serializer:json"`
			Notice *texttemplate.Template `gorm:"serializer:json"`
		}
		path := filepath.Join(t.TempDir(), "models.gen.go")
		require.Panics(t, gormcngen.NewConfigs([]any{&Page{}}, gormcngen.NewOptions(), path).Gen)
		require.NoFileExists(t, path)
	})
}

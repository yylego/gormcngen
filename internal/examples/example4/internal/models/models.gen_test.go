//go:build gormcngen_generate || generate

package models

import (
	"reflect"
	"testing"

	"github.com/yylego/gormcngen"
	"github.com/yylego/runpath/runtestpath"
	"gorm.io/gorm"
)

// TestGenerateModels generates the columns of the table models into models.gen.go
// TestGenerateModels 把数据表模型的列定义生成到 models.gen.go
//
//go:generate go test -run ^TestGenerateModels$ -tags=gormcngen_generate
func TestGenerateModels(t *testing.T) {
	absPath := runtestpath.SrcPath(t)
	t.Log(absPath)

	// Group the columns of each embedded struct, e.g. cls.Contact.Phone in place of cls.ContactPhone
	// 内嵌结构体的列各自成组，写作 cls.Contact.Phone，不再是 cls.ContactPhone
	options := gormcngen.NewOptions().WithNestedColumns(true)

	// Coach and Assistant both embed gorm.Model, so the two share the ModelColumns type; Contact is not in the map and stays inline
	// Coach 和 Assistant 都内嵌 gorm.Model，共用 ModelColumns 这个类型；Contact 没有登记，保持内联
	cfg := gormcngen.NewConfigs([]any{&Coach{}, &Course{}, &Assistant{}}, options, absPath).
		WithNestedTypeNames(map[reflect.Type]string{
			reflect.TypeFor[gorm.Model](): "ModelColumns",
		})
	cfg.WithGoBuildDirective(gormcngen.DirectiveSkipGenerate) // Skip the generated file while regenerating // 重新生成时跳过生成文件
	cfg.Gen()
}

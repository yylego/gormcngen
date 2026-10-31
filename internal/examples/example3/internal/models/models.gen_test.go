package models

import (
	"testing"

	"github.com/yylego/gormcngen"
	"github.com/yylego/osexistpath/osmustexist"
	"github.com/yylego/runpath/runtestpath"
)

// TestGenerateModels generates the columns of the table models into models.gen.go
// TestGenerateModels 把数据表模型的列定义生成到 models.gen.go
//
//go:generate go test -run ^TestGenerateModels$ -tags=gormcngen_generate
func TestGenerateModels(t *testing.T) {
	absPath := osmustexist.FILE(runtestpath.SrcPath(t))
	t.Log(absPath)

	options := gormcngen.NewOptions().
		WithUseTagName(true). // Name the fields through the cnm tag // 用 cnm 标签给字段命名
		WithRecvName("T")     // Custom recv name // 自定义接收者名称

	cfg := gormcngen.NewConfigs([]any{&Class{}, &Student{}}, options, absPath)
	cfg.WithGoBuildDirective(gormcngen.DirectiveSkipGenerate) // Skip the generated file while regenerating // 重新生成时跳过生成文件
	cfg.Gen()
}

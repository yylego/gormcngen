//go:build gormcngen_generate || generate

package models

import (
	"testing"

	"github.com/yylego/gormcngen"
	"github.com/yylego/runpath/runtestpath"
)

// TestGenerateModels generates the columns of the table models into models.gen.go
// TestGenerateModels 把数据表模型的列定义生成到 models.gen.go
//
//go:generate go test -run ^TestGenerateModels$ -tags=gormcngen_generate
func TestGenerateModels(t *testing.T) {
	absPath := runtestpath.SrcPath(t) // models.gen.go, the file next to this one // 同目录下的 models.gen.go
	t.Log(absPath)

	// The default options: exported StudentColumns, the recv "c", type check and TableColumns()
	// 默认选项：导出的 StudentColumns、接收者 "c"、类型检查和 TableColumns()
	options := gormcngen.NewOptions()

	cfg := gormcngen.NewConfigs([]any{&Student{}}, options, absPath)
	cfg.WithGoBuildDirective(gormcngen.DirectiveSkipGenerate) // Skip the generated file while regenerating // 重新生成时跳过生成文件
	cfg.Gen()
}

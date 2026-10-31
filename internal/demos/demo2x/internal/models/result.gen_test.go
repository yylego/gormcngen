package models

import (
	"testing"

	"github.com/yylego/gormcngen"
	"github.com/yylego/osexistpath/osmustexist"
	"github.com/yylego/runpath/runtestpath"
)

// TestGenerateResult generates the columns of the result rows into result.gen.go
// TestGenerateResult 把结果行的列定义生成到 result.gen.go
//
//go:generate go test -run ^TestGenerateResult$ -tags=gormcngen_generate
func TestGenerateResult(t *testing.T) {
	absPath := osmustexist.FILE(runtestpath.SrcPath(t))
	t.Log(absPath)

	// The result rows have no table, so TableColumns() is not needed
	// 结果行没有对应的表，所以不需要 TableColumns()
	options := gormcngen.NewOptions().
		WithTableColumns(false)

	cfg := gormcngen.NewConfigs([]any{&StudentScore{}}, options, absPath)
	cfg.WithGoBuildDirective(gormcngen.DirectiveSkipGenerate) // Skip the generated file while regenerating // 重新生成时跳过生成文件
	cfg.Gen()
}

// Package gormcngen provides constants used in GORM code generation
//
// gormcngen 提供 GORM 代码生成中使用的常量
package gormcngen

// DirectiveSkipGenerate is the default build directive of generated files, see WithGoBuildDirective() and WithNoBuildDirective()
// With it, a generated file that breaks the build once a struct changes does not block the regeneration, which runs as:
//
//	go test -tags=gormcngen_generate
//
// DirectiveSkipGenerate 是生成文件默认的构建指令，见 WithGoBuildDirective() 和 WithNoBuildDirective()
// 有了它，模型改动后编译不过的生成文件不会挡住重新生成，重新生成时运行：
//
//	go test -tags=gormcngen_generate
const DirectiveSkipGenerate = "!gormcngen_generate"

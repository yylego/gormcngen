package gormcngen_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/yylego/gormcngen"
)

func TestDirectiveSkipGenerate(t *testing.T) {
	// The tag in the directive is the one that "go test -tags=gormcngen_generate" turns on
	// 指令里的标签就是 "go test -tags=gormcngen_generate" 打开的那个
	require.Equal(t, "!gormcngen_generate", gormcngen.DirectiveSkipGenerate)
}

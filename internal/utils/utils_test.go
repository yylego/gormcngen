package utils

import (
	"fmt"
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestConvertToUnexportable(t *testing.T) {
	require.Equal(t, "student", ConvertToUnexportable("Student"))
	require.Equal(t, "student", ConvertToUnexportable("student"))
}

func TestToggleExportable(t *testing.T) {
	require.Equal(t, "studentColumns", ToggleExportable("StudentColumns"))
	require.Equal(t, "StudentColumns", ToggleExportable("studentColumns"))
}

func TestGetGenPosFuncMark(t *testing.T) {
	_, _, line, ok := runtime.Caller(0)
	require.True(t, ok)
	require.Equal(t, fmt.Sprintf("utils_test.go:%d -> utils.TestGetGenPosFuncMark", line+2), GetGenPosFuncMark(0))
}

func TestReplaceTypeArgs(t *testing.T) {
	resolve := func(pkgPath string, name string) string {
		return "<" + pkgPath + ">" + name
	}

	require.Equal(t, "[<gorm.io/datatypes>JSONMap]", ReplaceTypeArgs("[gorm.io/datatypes.JSONMap]", resolve))
	require.Equal(t, "[map[string][]*<time>Time,int]", ReplaceTypeArgs("[map[string][]*time.Time,int]", resolve))

	// reflect writes the import path URL-encoded
	// reflect 给出的导入路径经过 URL 编码
	require.Equal(t, "[<gopkg.in/yaml.v3>Node]", ReplaceTypeArgs("[gopkg.in/yaml%2ev3.Node]", resolve))
	require.Equal(t, "[<example.com/标签>V标签]", ReplaceTypeArgs("[example.com/%e6%a0%87%e7%ad%be.V标签]", resolve))

	// The dot inside a struct tag is not a part of a type name
	// 结构体标签里的点不是类型名的一部分
	require.Equal(t, `[struct { At <time>Time "json:\"a.b\"" }]`, ReplaceTypeArgs(`[struct { At time.Time "json:\"a.b\"" }]`, resolve))
}

func TestPackageNameOfPath(t *testing.T) {
	require.Equal(t, "time", PackageNameOfPath("time"))
	require.Equal(t, "sql", PackageNameOfPath("database/sql"))
	require.Equal(t, "datatypes", PackageNameOfPath("gorm.io/datatypes"))
	require.Equal(t, "gormcnm", PackageNameOfPath("github.com/yylego/gormcnm"))

	// The module version is not a part of the package name
	// 模块版本不算包名的一部分
	require.Equal(t, "yaml", PackageNameOfPath("gopkg.in/yaml.v3"))
	require.Equal(t, "b", PackageNameOfPath("github.com/a/b/v2"))
	require.Equal(t, "version.vnext", PackageNameOfPath("github.com/a/version.vnext"))
}

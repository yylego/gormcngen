// Package gormcngen tests validate Options configuration and default values
// Auto verifies option initialization and JSON serialization
//
// gormcngen 测试包验证 Options 配置和默认值
// 自动验证选项初始化和 JSON 序列化
package gormcngen

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNewOptions(t *testing.T) {
	options := NewOptions()

	// The defaults give what gormrepo needs: exported columns struct, the recv "c", type check and TableColumns()
	// 默认值就是 gormrepo 需要的那一套：导出的列结构体、接收者 "c"、类型检查和 TableColumns()
	require.True(t, options.exportedColumns)
	require.Equal(t, "c", options.recvName)
	require.True(t, options.typeCheck)
	require.True(t, options.tableColumns)
	require.True(t, options.columnsMethod)
	require.True(t, options.embedColumnOperations)
	require.True(t, options.matchIgnoreExportable)

	require.False(t, options.useTagName)
	require.Empty(t, options.tagKeyName)
	require.False(t, options.excludeUntaggedFields)
}

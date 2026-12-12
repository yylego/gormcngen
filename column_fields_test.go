// Code generated using gormcngen. DO NOT EDIT.
// This file was auto generated via github.com/yylego/gormcngen
// Generated from: gorm_cls_gen_test.go:51 -> gormcngen_test.TestConfigs_Generate
// ========== GORMCNGEN:DO-NOT-EDIT-MARKER:END ==========

package gormcngen_test

import (
	"time"

	"github.com/yylego/gormcnm"
	"gorm.io/gorm"
)

func (c *Example) Columns() *ExampleColumns {
	return c.TableColumns(gormcnm.NewPlainDecoration())
}

func (c *Example) TableColumns(decoration gormcnm.ColumnNameDecoration) *ExampleColumns {
	return &ExampleColumns{
		// Auto-generated: column mapping in table operations. DO NOT EDIT. // 自动生成：表操作的列映射。请勿编辑。
		Name: gormcnm.Cmn(c.Name, "name", decoration),
		Type: gormcnm.Cmn(c.Type, "type", decoration),
		Rank: gormcnm.Cmn(c.Rank, "rank", decoration),
	}
}

type ExampleColumns struct {
	// Auto-generated: embedding operation functions to make it simple to use. DO NOT EDIT. // 自动生成：嵌入操作函数便于使用。请勿编辑。
	gormcnm.ColumnOperationClass
	// Auto-generated: column names and types in database table. DO NOT EDIT. // 自动生成：数据库表的列名和类型。请勿编辑。
	Name gormcnm.ColumnName[string]
	Type gormcnm.ColumnName[string]
	Rank gormcnm.ColumnName[int]
}

func (c *Demo) Columns() *DemoColumns {
	return c.TableColumns(gormcnm.NewPlainDecoration())
}

func (c *Demo) TableColumns(decoration gormcnm.ColumnNameDecoration) *DemoColumns {
	return &DemoColumns{
		// Auto-generated: column mapping in table operations. DO NOT EDIT. // 自动生成：表操作的列映射。请勿编辑。
		ID:        gormcnm.Cmn(c.ID, "id", decoration),
		CreatedAt: gormcnm.Cmn(c.CreatedAt, "created_at", decoration),
		UpdatedAt: gormcnm.Cmn(c.UpdatedAt, "updated_at", decoration),
		DeletedAt: gormcnm.Cmn(c.DeletedAt, "deleted_at", decoration),
		V名称:       gormcnm.Cmn(c.Name, "name", decoration),
		V类型:       gormcnm.Cmn(c.Type, "type", decoration),
	}
}

type DemoColumns struct {
	// Auto-generated: embedding operation functions to make it simple to use. DO NOT EDIT. // 自动生成：嵌入操作函数便于使用。请勿编辑。
	gormcnm.ColumnOperationClass
	// Auto-generated: column names and types in database table. DO NOT EDIT. // 自动生成：数据库表的列名和类型。请勿编辑。
	ID        gormcnm.ColumnName[uint]
	CreatedAt gormcnm.ColumnName[time.Time]
	UpdatedAt gormcnm.ColumnName[time.Time]
	DeletedAt gormcnm.ColumnName[gorm.DeletedAt]
	V名称       gormcnm.ColumnName[string]
	V类型       gormcnm.ColumnName[string]
}

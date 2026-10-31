// Code generated using gormcngen. DO NOT EDIT.
// This file was auto generated via github.com/yylego/gormcngen

//go:build !gormcngen_generate

// Generated from: models.gen_test.go:23 -> models.TestGenerateModels
// ========== GORMCNGEN:DO-NOT-EDIT-MARKER:END ==========

package models

import "github.com/yylego/gormcnm"

func (T *Class) Columns() *ClassColumns {
	return T.TableColumns(gormcnm.NewPlainDecoration())
}

func (T *Class) TableColumns(decoration gormcnm.ColumnNameDecoration) *ClassColumns {
	return &ClassColumns{
		// Auto-generated: column mapping in table operations. DO NOT EDIT. // 自动生成：表操作的列映射。请勿编辑。
		V班级编码: gormcnm.Cmn(T.V班级编码, "class_code", decoration),
		V班级名称: gormcnm.Cmn(T.V班级名称, "class_name", decoration),
	}
}

type ClassColumns struct {
	// Auto-generated: embedding operation functions to make it simple to use. DO NOT EDIT. // 自动生成：嵌入操作函数便于使用。请勿编辑。
	gormcnm.ColumnOperationClass
	// Auto-generated: column names and types in database table. DO NOT EDIT. // 自动生成：数据库表的列名和类型。请勿编辑。
	V班级编码 gormcnm.ColumnName[string]
	V班级名称 gormcnm.ColumnName[string]
}

func (T *Student) Columns() *StudentColumns {
	return T.TableColumns(gormcnm.NewPlainDecoration())
}

func (T *Student) TableColumns(decoration gormcnm.ColumnNameDecoration) *StudentColumns {
	return &StudentColumns{
		// Auto-generated: column mapping in table operations. DO NOT EDIT. // 自动生成：表操作的列映射。请勿编辑。
		V学号:   gormcnm.Cmn(T.ID, "id", decoration),
		V姓名:   gormcnm.Cmn(T.Name, "name", decoration),
		V班级编码: gormcnm.Cmn(T.ClassCode, "class_code", decoration),
	}
}

type StudentColumns struct {
	// Auto-generated: embedding operation functions to make it simple to use. DO NOT EDIT. // 自动生成：嵌入操作函数便于使用。请勿编辑。
	gormcnm.ColumnOperationClass
	// Auto-generated: column names and types in database table. DO NOT EDIT. // 自动生成：数据库表的列名和类型。请勿编辑。
	V学号   gormcnm.ColumnName[uint]
	V姓名   gormcnm.ColumnName[string]
	V班级编码 gormcnm.ColumnName[string]
}

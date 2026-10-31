// Code generated using gormcngen. DO NOT EDIT.
// This file was auto generated via github.com/yylego/gormcngen

//go:build !gormcngen_generate

// Generated from: models.gen_test.go:19 -> models.TestGenerateModels
// ========== GORMCNGEN:DO-NOT-EDIT-MARKER:END ==========

package models

import (
	"time"

	"github.com/yylego/gormcnm"
	"gorm.io/gorm"
)

func (c *Coach) Columns() *CoachColumns {
	return c.TableColumns(gormcnm.NewPlainDecoration())
}

func (c *Coach) TableColumns(decoration gormcnm.ColumnNameDecoration) *CoachColumns {
	return &CoachColumns{
		// Auto-generated: column mapping in table operations. DO NOT EDIT. // 自动生成：表操作的列映射。请勿编辑。
		ID:             gormcnm.Cmn(c.ID, "id", decoration),
		CreatedAt:      gormcnm.Cmn(c.CreatedAt, "created_at", decoration),
		UpdatedAt:      gormcnm.Cmn(c.UpdatedAt, "updated_at", decoration),
		DeletedAt:      gormcnm.Cmn(c.DeletedAt, "deleted_at", decoration),
		Name:           gormcnm.Cmn(c.Name, "name", decoration),
		ContactPhone:   gormcnm.Cmn(c.Contact.Phone, "contact_phone", decoration),
		ContactMailbox: gormcnm.Cmn(c.Contact.Mailbox, "contact_mailbox", decoration),
	}
}

type CoachColumns struct {
	// Auto-generated: embedding operation functions to make it simple to use. DO NOT EDIT. // 自动生成：嵌入操作函数便于使用。请勿编辑。
	gormcnm.ColumnOperationClass
	// Auto-generated: column names and types in database table. DO NOT EDIT. // 自动生成：数据库表的列名和类型。请勿编辑。
	ID             gormcnm.ColumnName[uint]
	CreatedAt      gormcnm.ColumnName[time.Time]
	UpdatedAt      gormcnm.ColumnName[time.Time]
	DeletedAt      gormcnm.ColumnName[gorm.DeletedAt]
	Name           gormcnm.ColumnName[string]
	ContactPhone   gormcnm.ColumnName[string]
	ContactMailbox gormcnm.ColumnName[string]
}

func (c *Course) Columns() *CourseColumns {
	return c.TableColumns(gormcnm.NewPlainDecoration())
}

func (c *Course) TableColumns(decoration gormcnm.ColumnNameDecoration) *CourseColumns {
	return &CourseColumns{
		// Auto-generated: column mapping in table operations. DO NOT EDIT. // 自动生成：表操作的列映射。请勿编辑。
		ID:      gormcnm.Cmn(c.ID, "id", decoration),
		Title:   gormcnm.Cmn(c.Title, "title", decoration),
		CoachID: gormcnm.Cmn(c.CoachID, "coach_id", decoration),
	}
}

type CourseColumns struct {
	// Auto-generated: embedding operation functions to make it simple to use. DO NOT EDIT. // 自动生成：嵌入操作函数便于使用。请勿编辑。
	gormcnm.ColumnOperationClass
	// Auto-generated: column names and types in database table. DO NOT EDIT. // 自动生成：数据库表的列名和类型。请勿编辑。
	ID      gormcnm.ColumnName[uint]
	Title   gormcnm.ColumnName[string]
	CoachID gormcnm.ColumnName[uint]
}

// Code generated using gormcngen. DO NOT EDIT.
// This file was auto generated via github.com/yylego/gormcngen

//go:build !gormcngen_generate

// Generated from: models.gen_test.go:28 -> models.TestGenerateModels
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
	// Auto-generated: column mapping in table operations. DO NOT EDIT. // 自动生成：表操作的列映射。请勿编辑。
	cols := &CoachColumns{}
	cols.ModelColumns.ID = gormcnm.Cmn(c.ID, "id", decoration)
	cols.ModelColumns.CreatedAt = gormcnm.Cmn(c.CreatedAt, "created_at", decoration)
	cols.ModelColumns.UpdatedAt = gormcnm.Cmn(c.UpdatedAt, "updated_at", decoration)
	cols.ModelColumns.DeletedAt = gormcnm.Cmn(c.DeletedAt, "deleted_at", decoration)
	cols.Name = gormcnm.Cmn(c.Name, "name", decoration)
	cols.Contact.Phone = gormcnm.Cmn(c.Contact.Phone, "contact_phone", decoration)
	cols.Contact.Mailbox = gormcnm.Cmn(c.Contact.Mailbox, "contact_mailbox", decoration)
	cols.Backup.Phone = gormcnm.New[string](decoration.DecorateColumnName("backup_phone"))
	cols.Backup.Mailbox = gormcnm.New[string](decoration.DecorateColumnName("backup_mailbox"))
	return cols
}

type CoachColumns struct {
	// Auto-generated: embedding operation functions to make it simple to use. DO NOT EDIT. // 自动生成：嵌入操作函数便于使用。请勿编辑。
	gormcnm.ColumnOperationClass
	// Auto-generated: column names and types in database table. DO NOT EDIT. // 自动生成：数据库表的列名和类型。请勿编辑。
	ModelColumns
	Name    gormcnm.ColumnName[string]
	Contact struct {
		Phone   gormcnm.ColumnName[string]
		Mailbox gormcnm.ColumnName[string]
	}
	Backup struct {
		Phone   gormcnm.ColumnName[string]
		Mailbox gormcnm.ColumnName[string]
	}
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

func (c *Assistant) Columns() *AssistantColumns {
	return c.TableColumns(gormcnm.NewPlainDecoration())
}

func (c *Assistant) TableColumns(decoration gormcnm.ColumnNameDecoration) *AssistantColumns {
	// Auto-generated: column mapping in table operations. DO NOT EDIT. // 自动生成：表操作的列映射。请勿编辑。
	cols := &AssistantColumns{}
	cols.Record.ID = gormcnm.Cmn(c.Record.ID, "record_id", decoration)
	cols.Record.CreatedAt = gormcnm.Cmn(c.Record.CreatedAt, "record_created_at", decoration)
	cols.Record.UpdatedAt = gormcnm.Cmn(c.Record.UpdatedAt, "record_updated_at", decoration)
	cols.Record.DeletedAt = gormcnm.Cmn(c.Record.DeletedAt, "record_deleted_at", decoration)
	cols.Name = gormcnm.Cmn(c.Name, "name", decoration)
	return cols
}

type AssistantColumns struct {
	// Auto-generated: embedding operation functions to make it simple to use. DO NOT EDIT. // 自动生成：嵌入操作函数便于使用。请勿编辑。
	gormcnm.ColumnOperationClass
	// Auto-generated: column names and types in database table. DO NOT EDIT. // 自动生成：数据库表的列名和类型。请勿编辑。
	Record ModelColumns
	Name   gormcnm.ColumnName[string]
}

// GORMCNGEN: nested columns. DO NOT EDIT.
type ModelColumns struct {
	ID        gormcnm.ColumnName[uint]
	CreatedAt gormcnm.ColumnName[time.Time]
	UpdatedAt gormcnm.ColumnName[time.Time]
	DeletedAt gormcnm.ColumnName[gorm.DeletedAt]
}

// Package models holds the table structs of example4, with the columns generated into models.gen.go
//
// models 包存放 example4 的数据表模型，它们的列定义生成到 models.gen.go
package models

import "gorm.io/gorm"

// Contact is a plain struct, embedded into Coach with a column prefix
// Contact 是普通结构体，带列名前缀嵌入到 Coach 里
type Contact struct {
	Phone   string
	Mailbox string
}

// Coach shows the three kinds of fields that are not plain columns
// Coach 展示三种不是普通列的字段
type Coach struct {
	gorm.Model // Anonymous embedding: ID, CreatedAt, UpdatedAt and DeletedAt keep the same names // 匿名嵌入：ID、CreatedAt、UpdatedAt、DeletedAt 保持原名
	Name       string
	Contact    Contact   `gorm:"embedded;embeddedPrefix:contact_"` // Named embedding: ContactPhone and ContactMailbox // 具名嵌入：生成 ContactPhone 和 ContactMailbox
	Courses    []*Course `gorm:"foreignKey:CoachID"`               // Association: no column in the table, gets skipped // 关联字段：表里没有对应的列，不生成
}

// Course belongs to a coach
// Course 属于一位教练
type Course struct {
	ID      uint
	Title   string
	CoachID uint
}

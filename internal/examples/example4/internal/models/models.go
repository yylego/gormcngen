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
	gorm.Model // Anonymous embedding gives Model.ID and the related columns // 匿名嵌入字段对应 Model.ID 等列
	Name       string
	Contact    Contact   `gorm:"embedded;embeddedPrefix:contact_"` // Named embedding: Contact.Phone and Contact.Mailbox // 具名嵌入字段：生成 Contact.Phone 和 Contact.Mailbox
	Backup     *Contact  `gorm:"embedded;embeddedPrefix:backup_"`  // Embedding through *Contact: Backup.Phone and Backup.Mailbox, with a blank Backup too // 指针为空时照样有 Backup.Phone 和 Backup.Mailbox
	Courses    []*Course `gorm:"foreignKey:CoachID"`               // Associations have no columns in this table // 关联字段在教练表里没有对应的列
}

// Course belongs to a coach
// Course 属于一位教练
type Course struct {
	ID      uint
	Title   string
	CoachID uint
}

// Assistant uses the same embedded type through a named field with a distinct column prefix
// Assistant 通过具名字段内嵌相同的类型，并为列加上独立的前缀
type Assistant struct {
	Record gorm.Model `gorm:"embedded;embeddedPrefix:record_"`
	Name   string
}

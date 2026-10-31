// Package models holds the table structs of example2, with the columns generated into models.gen.go
//
// models 包存放 example2 的数据表模型，它们的列定义生成到 models.gen.go
package models

// Student is a handwritten table struct
// Student 是手写的数据表模型
type Student struct {
	ID       uint
	Name     string
	Grade    int
	Points   int
	Enrolled bool
}

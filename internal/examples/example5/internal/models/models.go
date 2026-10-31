// Package models holds the table structs and the result rows of example5, with the columns generated into models.gen.go and result.gen.go
//
// models 包存放 example5 的数据表模型和结果行，它们的列定义分别生成到 models.gen.go 和 result.gen.go
package models

// Student is a handwritten table struct
// Student 是手写的数据表模型
type Student struct {
	ID   uint
	Name string
}

// TableName gives the table name, TableColumns() puts it in front of each column in joins
// TableName 给出表名，连表时 TableColumns() 把它加在每一列前面
func (*Student) TableName() string {
	return "students"
}

// Score is a handwritten table struct
// Score 是手写的数据表模型
type Score struct {
	ID        uint
	StudentID uint
	Subject   string
	Points    int
}

// TableName gives the table name, TableColumns() puts it in front of each column in joins
// TableName 给出表名，连表时 TableColumns() 把它加在每一列前面
func (*Score) TableName() string {
	return "scores"
}

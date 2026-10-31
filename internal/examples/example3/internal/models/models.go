// Package models holds the table structs of example3, with the columns generated into models.gen.go
//
// models 包存放 example3 的数据表模型，它们的列定义生成到 models.gen.go
package models

// Class uses Chinese field names in the struct itself, the columns struct takes the same names
// Class 在模型里直接用中文字段名，列结构体原样沿用
type Class struct {
	V班级编码 string `gorm:"column:class_code;primaryKey"`
	V班级名称 string `gorm:"column:class_name"`
}

// Student keeps English field names in the struct, the cnm tag gives the columns struct the Chinese names
// Student 在模型里保留英文字段名，cnm 标签给列结构体起中文名
type Student struct {
	ID        uint   `cnm:"V学号"`
	Name      string `cnm:"V姓名"`
	ClassCode string `cnm:"V班级编码"`
}

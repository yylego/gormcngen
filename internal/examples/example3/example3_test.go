// Package example3 shows Chinese field names in the columns struct, through the cnm tag, and through the struct itself
//
// example3 演示列结构体里的中文字段名，可以来自 cnm 标签，也可以直接来自模型
package example3

import (
	"fmt"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"github.com/yylego/done"
	"github.com/yylego/gormcngen/internal/examples/example3/internal/models"
	"github.com/yylego/rese"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var caseDB *gorm.DB

func TestMain(m *testing.M) {
	dsn := fmt.Sprintf("file:db-%s?mode=memory&cache=shared", uuid.New().String())
	db := rese.P1(gorm.Open(sqlite.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	}))
	defer rese.F0(rese.P1(db.DB()).Close)

	done.Done(db.AutoMigrate(&models.Class{}, &models.Student{}))
	done.Done(db.Create([]*models.Class{
		{
			V班级编码: "C1",
			V班级名称: "一班",
		},
		{
			V班级编码: "C2",
			V班级名称: "二班",
		},
	}).Error)
	done.Done(db.Create([]*models.Student{
		{
			Name:      "张三",
			ClassCode: "C1",
		},
		{
			Name:      "李四",
			ClassCode: "C1",
		},
		{
			Name:      "王五",
			ClassCode: "C2",
		},
	}).Error)

	caseDB = db
	m.Run()
}

// TestChineseNames finds the class through its name, then its students through the class code, using Chinese column fields alone
// TestChineseNames 按班级名称找到班级，再按班级编码找到学生，全程只用中文列字段
func TestChineseNames(t *testing.T) {
	var class models.Class
	classColumns := class.Columns()
	require.NoError(t, caseDB.Where(classColumns.V班级名称.Eq("一班")).First(&class).Error)
	require.Equal(t, "C1", class.V班级编码)

	var students []*models.Student
	studentColumns := (&models.Student{}).Columns()
	require.NoError(t, caseDB.Where(studentColumns.V班级编码.Eq(class.V班级编码)).Order(studentColumns.V学号.Asc()).Find(&students).Error)
	require.Len(t, students, 2)
	require.Equal(t, "张三", students[0].Name)
	require.Equal(t, "李四", students[1].Name)

	// The Chinese names are just field names, the column names remain as in the database
	// 中文名只是字段名，列名仍是数据库里的名字
	require.Equal(t, "class_code", studentColumns.V班级编码.Name())
	require.Equal(t, "class_name", classColumns.V班级名称.Name())
}

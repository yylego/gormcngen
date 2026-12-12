// Package example1 shows the basics: generate the columns of a table struct and use them in GORM
//
// example1 演示基础用法：生成数据表模型的列定义，并在 GORM 里使用
package example1

import (
	"fmt"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"github.com/yylego/done"
	"github.com/yylego/gormcngen/internal/examples/example1/internal/models"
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

	done.Done(db.AutoMigrate(&models.Student{}))
	done.Done(db.Create([]*models.Student{
		{
			Name:     "Alice",
			Grade:    3,
			Enrolled: true,
		},
		{
			Name:     "Bob",
			Grade:    2,
			Enrolled: true,
		},
		{
			Name:     "Carmen",
			Grade:    3,
			Enrolled: false,
		},
	}).Error)

	caseDB = db
	m.Run()
}

// TestColumns shows what the generated columns hold: the column name, with the field type as the type param
// TestColumns 展示生成的列定义里的内容：列名，以字段类型作为类型参数
func TestColumns(t *testing.T) {
	cls := (&models.Student{}).Columns()

	require.Equal(t, "name", cls.Name.Name())
	require.Equal(t, "created_at", cls.CreatedAt.Name())

	stmt, value := cls.Grade.Gte(3) // Grade is ColumnName[int], so Gte takes an int // Grade 是 ColumnName[int]，所以 Gte 只收 int
	require.Equal(t, "grade>=?", stmt)
	require.Equal(t, 3, value)
}

// TestSelect puts a GORM lookup with column strings next to the same lookup with the generated columns
// TestSelect 把用字符串写列名的 GORM 查询，和用生成的列写的同一个查询放在一起对比
func TestSelect(t *testing.T) {
	// GORM with column strings: a typo in "grade" and a wrong value type both show up just at run time
	// 用字符串写列名：把 "grade" 拼错或传错值的类型，要到运行时才发现
	var studentsWithStrings []*models.Student
	require.NoError(t, caseDB.Where("grade = ?", 3).Where("enrolled = ?", true).Find(&studentsWithStrings).Error)

	// The generated columns: the names come from the struct and the values are type-checked, so mistakes break the build
	// 用生成的列：列名来自模型，值有类型检查，写错了编译就报错
	var students []*models.Student
	cls := (&models.Student{}).Columns()
	require.NoError(t, caseDB.Where(cls.Grade.Eq(3)).Where(cls.Enrolled.Eq(true)).Find(&students).Error)

	require.Len(t, students, 1)
	require.Equal(t, "Alice", students[0].Name)
	require.Equal(t, studentsWithStrings, students)
}

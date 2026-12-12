// Package example2 shows conditions with AND / OR, ordering and updates through the generated columns
//
// example2 演示用生成的列写 AND / OR 条件、排序和更新
package example2

import (
	"fmt"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"github.com/yylego/done"
	"github.com/yylego/gormcngen/internal/examples/example2/internal/models"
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
			Points:   90,
			Enrolled: true,
		},
		{
			Name:     "Bob",
			Grade:    2,
			Points:   75,
			Enrolled: true,
		},
		{
			Name:     "Carmen",
			Grade:    3,
			Points:   60,
			Enrolled: false,
		},
		{
			Name:     "Dana",
			Grade:    1,
			Points:   85,
			Enrolled: true,
		},
	}).Error)

	caseDB = db
	m.Run()
}

// TestConditions combines conditions with OR and AND, each one wrapped in parentheses so the logic stays as written
// TestConditions 用 OR 和 AND 组合条件，每个条件都加括号，逻辑跟写出来的一致
func TestConditions(t *testing.T) {
	cls := (&models.Student{}).Columns()

	// (grade=3 OR grade=2) AND enrolled=true
	qx := cls.Qx(cls.Grade.Eq(3)).
		OR(cls.Qx(cls.Grade.Eq(2))).
		AND(cls.Qx(cls.Enrolled.Eq(true)))

	var students []*models.Student
	require.NoError(t, caseDB.Where(qx.Qx3()).Order(cls.Name.Asc()).Find(&students).Error)

	require.Len(t, students, 2)
	require.Equal(t, "Alice", students[0].Name)
	require.Equal(t, "Bob", students[1].Name)
}

// TestSorting sorts with the generated columns, Desc() and Asc() give GORM sorting clauses
// TestSorting 用生成的列排序，Desc() 和 Asc() 给出 GORM 的排序子句
func TestSorting(t *testing.T) {
	cls := (&models.Student{}).Columns()

	var students []*models.Student
	require.NoError(t, caseDB.Where(cls.Enrolled.Eq(true)).Order(cls.Points.Desc()).Find(&students).Error)

	require.Len(t, students, 3)
	require.Equal(t, "Alice", students[0].Name)
	require.Equal(t, "Dana", students[1].Name)
	require.Equal(t, "Bob", students[2].Name)
}

// TestUpdate updates one column, two columns, and a column based on its own value, each without column strings
// TestUpdate 更新一列、更新多列、在列自身的值上做加减，都不用写列名字符串
func TestUpdate(t *testing.T) {
	tx := caseDB.Begin()
	require.NoError(t, tx.Error)
	t.Cleanup(func() {
		require.NoError(t, tx.Rollback().Error)
	})

	cls := (&models.Student{}).Columns()

	// One column: Kv gives the column name and the value
	// 一列：Kv 给出列名和值
	require.NoError(t, tx.Model(&models.Student{}).Where(cls.Name.Eq("Carmen")).Update(cls.Grade.Kv(4)).Error)

	// Two columns: Kw collects them into one map
	// 多列：Kw 把它们收进同一个 map
	require.NoError(t, tx.Model(&models.Student{}).Where(cls.Name.Eq("Carmen")).Updates(cls.Kw(cls.Enrolled.Kv(true)).Kw(cls.Points.Kv(70)).AsMap()).Error)

	// Based on its own value: KeAdd gives points = points + 5
	// 在自身的值上做加法：KeAdd 生成 points = points + 5
	require.NoError(t, tx.Model(&models.Student{}).Where(cls.Name.Eq("Carmen")).UpdateColumn(cls.Points.KeAdd(5)).Error)

	var carmen models.Student
	require.NoError(t, tx.Where(cls.Name.Eq("Carmen")).First(&carmen).Error)
	require.Equal(t, 4, carmen.Grade)
	require.True(t, carmen.Enrolled)
	require.Equal(t, 75, carmen.Points)
}

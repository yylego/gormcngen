// Package example5 shows a join: TableColumns() puts the table name in front of each column, and the result row has generated columns too
//
// example5 演示连表查询：TableColumns() 给每一列加上表名，结果行同样有生成的列定义
package example5

import (
	"fmt"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"github.com/yylego/done"
	"github.com/yylego/gormcngen/internal/examples/example5/internal/models"
	"github.com/yylego/gormcnm"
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

	done.Done(db.AutoMigrate(&models.Student{}, &models.Score{}))
	alice := &models.Student{
		Name: "Alice",
	}
	bob := &models.Student{
		Name: "Bob",
	}
	done.Done(db.Create([]*models.Student{alice, bob}).Error)
	done.Done(db.Create([]*models.Score{
		{
			StudentID: alice.ID,
			Subject:   "Math",
			Points:    95,
		},
		{
			StudentID: alice.ID,
			Subject:   "Art",
			Points:    55,
		},
		{
			StudentID: bob.ID,
			Subject:   "Math",
			Points:    80,
		},
	}).Error)

	caseDB = db
	m.Run()
}

// TestJoin puts a join written with SQL strings next to the same join with the generated columns
// TestJoin 把用 SQL 字符串写的连表查询，和用生成的列写的同一个查询放在一起对比
func TestJoin(t *testing.T) {
	// GORM with SQL strings: the table names, column names and aliases are each a string
	// 用 SQL 字符串：表名、列名、别名全是字符串
	var rowsWithStrings []*models.StudentScore
	require.NoError(t, caseDB.Table("students").
		Select("students.name as student_name, scores.subject as subject, scores.points as points").
		Joins("LEFT JOIN scores ON scores.student_id=students.id").
		Where("scores.points >= ?", 60).
		Order("scores.points DESC").
		Scan(&rowsWithStrings).Error)

	// The generated columns: TableColumns() gives "students.name" and the like, and each alias points at a result column,
	// so a typo and a type mismatch between the two sides both break the build
	// 用生成的列：TableColumns() 给出 "students.name" 这样带表名的列，每个别名都指向结果行的列，
	// 两边写错名字或类型对不上，编译就报错
	student := &models.Student{}
	studentColumns := student.TableColumns(gormcnm.NewTableDecoration(student.TableName()))
	score := &models.Score{}
	scoreColumns := score.TableColumns(gormcnm.NewTableDecoration(score.TableName()))
	res := (&models.StudentScore{}).Columns()

	var rows []*models.StudentScore
	require.NoError(t, caseDB.Table(student.TableName()).
		Select(studentColumns.Merge(
			studentColumns.Name.AsName(res.StudentName),
			scoreColumns.Subject.AsName(res.Subject),
			scoreColumns.Points.AsName(res.Points),
		)).
		Joins(studentColumns.LEFTJOIN(score.TableName()).On(scoreColumns.StudentID.OnEq(studentColumns.ID))).
		Where(scoreColumns.Points.Gte(60)).
		Order(scoreColumns.Points.Desc()).
		Scan(&rows).Error)

	require.Equal(t, []*models.StudentScore{
		{
			StudentName: "Alice",
			Subject:     "Math",
			Points:      95,
		},
		{
			StudentName: "Bob",
			Subject:     "Math",
			Points:      80,
		},
	}, rows)
	require.Equal(t, rowsWithStrings, rows)
}

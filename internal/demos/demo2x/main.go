// Package main shows a join with gormcngen as a program: table-prefixed columns and a result row with generated columns
//
// main 以程序的形式演示 gormcngen 的连表查询：带表名的列，以及有生成列定义的结果行
package main

import (
	"fmt"

	"github.com/google/uuid"
	"github.com/yylego/gormcngen/internal/demos/demo2x/internal/models"
	"github.com/yylego/gormcnm"
	"github.com/yylego/must"
	"github.com/yylego/neatjson/neatjsons"
	"github.com/yylego/rese"
	"github.com/yylego/zaplog"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func main() {
	dsn := fmt.Sprintf("file:db-%s?mode=memory&cache=shared", uuid.New().String())
	db := rese.P1(gorm.Open(sqlite.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	}))
	defer rese.F0(rese.P1(db.DB()).Close)

	must.Done(db.AutoMigrate(&models.Student{}, &models.Score{}))
	alice := &models.Student{
		Name: "Alice",
	}
	bob := &models.Student{
		Name: "Bob",
	}
	must.Done(db.Create([]*models.Student{alice, bob}).Error)
	must.Done(db.Create([]*models.Score{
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

	// TableColumns() gives "students.name" and the like, and each alias points at a result column
	// TableColumns() 给出 "students.name" 这样带表名的列，每个别名都指向结果行的列
	student := &models.Student{}
	studentColumns := student.TableColumns(gormcnm.NewTableDecoration(student.TableName()))
	score := &models.Score{}
	scoreColumns := score.TableColumns(gormcnm.NewTableDecoration(score.TableName()))
	res := (&models.StudentScore{}).Columns()

	var rows []*models.StudentScore
	must.Done(db.Table(student.TableName()).
		Select(studentColumns.Merge(
			studentColumns.Name.AsName(res.StudentName),
			scoreColumns.Subject.AsName(res.Subject),
			scoreColumns.Points.AsName(res.Points),
		)).
		Joins(studentColumns.LEFTJOIN(score.TableName()).On(scoreColumns.StudentID.OnEq(studentColumns.ID))).
		Where(scoreColumns.Points.Gte(60)).
		Order(scoreColumns.Points.Desc()).
		Scan(&rows).Error)
	// SELECT students.name as student_name, scores.subject as subject, scores.points as points FROM `students`
	// LEFT JOIN scores ON scores.student_id=students.id WHERE scores.points>=60 ORDER BY scores.points DESC
	zaplog.SUG.Debug(neatjsons.S(rows))
}

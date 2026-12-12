// Package main shows the basics of gormcngen as a program: look up and update with the generated columns
//
// main 以程序的形式演示 gormcngen 的基础用法：用生成的列查询和更新
package main

import (
	"fmt"

	"github.com/google/uuid"
	"github.com/yylego/gormcngen/internal/demos/demo1x/internal/models"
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

	must.Done(db.AutoMigrate(&models.Student{}))
	must.Done(db.Create([]*models.Student{
		{
			Name:  "Alice",
			Grade: 3,
		},
		{
			Name:  "Bob",
			Grade: 2,
		},
	}).Error)

	// The column names come from the struct and the values are type-checked
	// 列名来自模型，值有类型检查
	cls := (&models.Student{}).Columns()

	var student models.Student
	must.Done(db.Where(cls.Name.Eq("Bob")).Where(cls.Grade.Gte(2)).First(&student).Error)
	// SELECT * FROM `students` WHERE name="Bob" AND grade>=2 ORDER BY `students`.`id` LIMIT 1
	zaplog.SUG.Debug(neatjsons.S(student))

	must.Done(db.Model(&student).Update(cls.Grade.Kv(3)).Error)
	// UPDATE `students` SET `grade`=3 WHERE `id` = 2
	zaplog.SUG.Debug(neatjsons.S(student))
}

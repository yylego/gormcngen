// Package example4 shows embedded structs and associations: the embedded fields get columns, the associations get skipped
//
// example4 演示嵌入结构体和关联字段：嵌入的字段生成列，关联字段不生成
package example4

import (
	"fmt"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"github.com/yylego/done"
	"github.com/yylego/gormcngen/internal/examples/example4/internal/models"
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

	done.Done(db.AutoMigrate(&models.Coach{}, &models.Course{}))
	done.Done(db.Create([]*models.Coach{
		{Name: "Wang", Contact: models.Contact{Phone: "1001", Mailbox: "wang@campus.edu"}, Courses: []*models.Course{{Title: "Running"}, {Title: "Swimming"}}},
		{Name: "Zhao", Contact: models.Contact{Phone: "1002", Mailbox: "zhao@campus.edu"}, Courses: []*models.Course{{Title: "Chess"}}},
	}).Error)

	caseDB = db
	m.Run()
}

// TestEmbeddedFields finds a coach through a column of the named embedded struct, with soft delete working as in GORM
// TestEmbeddedFields 用具名嵌入结构体里的列找教练，软删除照 GORM 的方式生效
func TestEmbeddedFields(t *testing.T) {
	cls := (&models.Coach{}).Columns()
	require.Equal(t, "contact_phone", cls.ContactPhone.Name())
	require.Equal(t, "deleted_at", cls.DeletedAt.Name())

	var coach models.Coach
	require.NoError(t, caseDB.Where(cls.ContactPhone.Eq("1002")).First(&coach).Error)
	require.Equal(t, "Zhao", coach.Name)

	// gorm.Model brings soft delete, a deleted coach drops out of the default scope
	// gorm.Model 带来软删除，删掉的教练不再出现在默认查询里
	require.NoError(t, caseDB.Delete(&coach).Error)
	require.ErrorIs(t, caseDB.Where(cls.ContactPhone.Eq("1002")).First(&models.Coach{}).Error, gorm.ErrRecordNotFound)
	require.NoError(t, caseDB.Unscoped().Where(cls.ContactPhone.Eq("1002")).First(&models.Coach{}).Error)
}

// TestAssociations loads the courses through the GORM association, which has no column in the coaches table
// TestAssociations 经由 GORM 的关联加载课程，这个关联字段在教练表里没有对应的列
func TestAssociations(t *testing.T) {
	coachColumns := (&models.Coach{}).Columns()
	courseColumns := (&models.Course{}).Columns()

	var coach models.Coach
	require.NoError(t, caseDB.Preload("Courses", func(db *gorm.DB) *gorm.DB {
		return db.Order(courseColumns.Title.Asc())
	}).Where(coachColumns.Name.Eq("Wang")).First(&coach).Error)

	require.Len(t, coach.Courses, 2)
	require.Equal(t, "Running", coach.Courses[0].Title)
	require.Equal(t, "Swimming", coach.Courses[1].Title)
}

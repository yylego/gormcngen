// Package example4 shows nested columns and associations: the embedded structs get column groups such as cls.Contact.Phone, the associations get skipped
//
// example4 演示嵌套列结构和关联字段：内嵌结构体的列各自成组，如 cls.Contact.Phone，关联字段不生成
package example4

import (
	"fmt"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"github.com/yylego/done"
	"github.com/yylego/gormcngen/internal/examples/example4/internal/models"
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

	done.Done(db.AutoMigrate(&models.Coach{}, &models.Course{}, &models.Assistant{}))
	done.Done(db.Create([]*models.Coach{
		{
			Name: "Wang",
			Contact: models.Contact{
				Phone:   "1001",
				Mailbox: "wang@campus.edu",
			},
			Courses: []*models.Course{
				{
					Title: "Running",
				},
				{
					Title: "Swimming",
				},
			},
		},
		{
			Name: "Zhao",
			Contact: models.Contact{
				Phone:   "1002",
				Mailbox: "zhao@campus.edu",
			},
			Backup: &models.Contact{
				Phone: "2002",
			},
			Courses: []*models.Course{
				{
					Title: "Chess",
				},
			},
		},
	}).Error)

	caseDB = db
	m.Run()
}

// TestEmbeddedFields finds a coach through a column of the named embedded struct, with soft delete working as in GORM
// TestEmbeddedFields 用具名嵌入结构体里的列找教练，软删除照 GORM 的方式生效
func TestEmbeddedFields(t *testing.T) {
	tx := caseDB.Begin()
	require.NoError(t, tx.Error)
	t.Cleanup(func() {
		require.NoError(t, tx.Rollback().Error)
	})

	model := &models.Coach{}
	cls := model.Columns()
	require.Equal(t, "id", cls.ID.Name())
	require.Equal(t, "contact_phone", cls.Contact.Phone.Name())
	require.Equal(t, "backup_phone", cls.Backup.Phone.Name())
	require.Equal(t, "deleted_at", cls.DeletedAt.Name())

	qualified := model.TableColumns(gormcnm.NewTableDecoration("coaches"))
	require.Equal(t, "coaches.id", qualified.ID.Name())
	var coach models.Coach
	require.NoError(t, tx.Where(qualified.Contact.Phone.Eq("1002")).Where(qualified.Backup.Phone.Eq("2002")).First(&coach).Error)
	require.Equal(t, "Zhao", coach.Name)

	// gorm.Model brings soft delete, a deleted coach drops out of the default scope
	// gorm.Model 带来软删除，删掉的教练不再出现在默认查询里
	require.NoError(t, tx.Delete(&coach).Error)
	require.ErrorIs(t, tx.Where(cls.Contact.Phone.Eq("1002")).First(&models.Coach{}).Error, gorm.ErrRecordNotFound)
	require.NoError(t, tx.Unscoped().Where(cls.Contact.Phone.Eq("1002")).First(&models.Coach{}).Error)
}

// TestNamedModelColumns uses the same columns type with two distinct sets of database names.
// TestNamedModelColumns 验证同一个列类型可以用两套不同的数据库列名。
func TestNamedModelColumns(t *testing.T) {
	tx := caseDB.Begin()
	require.NoError(t, tx.Error)
	t.Cleanup(func() {
		require.NoError(t, tx.Rollback().Error)
	})

	coachCols := (&models.Coach{}).Columns().ModelColumns
	require.Equal(t, "id", coachCols.ID.Name())

	assistant := models.Assistant{
		Record: gorm.Model{
			ID: 7,
		},
		Name: "Lin",
	}
	require.NoError(t, tx.Create(&assistant).Error)
	recordCols := assistant.TableColumns(gormcnm.NewTableDecoration("assistants")).Record
	require.IsType(t, coachCols, recordCols)
	require.Equal(t, "assistants.record_id", recordCols.ID.Name())
	require.Equal(t, "assistants.record_deleted_at", recordCols.DeletedAt.Name())

	var found models.Assistant
	require.NoError(t, tx.Where(recordCols.ID.Eq(7)).First(&found).Error)
	require.Equal(t, "Lin", found.Name)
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

// Package migration stores all database migrations
package migration

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"

	"bk.tencent.com/golang-demo/pkg/infras/database"
	"bk.tencent.com/golang-demo/pkg/model"
)

func init() {
	// Do Not Edit Migration ID!
	migrationID := "20241022_105518"

	database.RegisterMigration(&gormigrate.Migration{
		ID: migrationID,
		Migrate: func(tx *gorm.DB) error {
			logApplying(migrationID)

			return tx.AutoMigrate(&model.Category{}, &model.Entry{})
		},
		Rollback: func(tx *gorm.DB) error {
			logRollingBack(migrationID)

			return tx.Migrator().DropTable(&model.Category{}, &model.Entry{})
		},
	})
}

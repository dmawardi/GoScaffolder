package testutil

import (
	"fmt"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func SetupTestDB(models ...interface{}) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		panic("Failed to connect to test database: " + err.Error())
	}

	if len(models) > 0 {
		fmt.Printf("Migrating %d models\n", len(models))
		err = db.AutoMigrate(models...)
		if err != nil {
			panic("Failed to migrate test database: " + err.Error())
		}

		// Verify tables were created
		for _, model := range models {
			if !db.Migrator().HasTable(model) {
				panic(fmt.Sprintf("Table for model %T was not created", model))
			}
		}
		fmt.Println("Successfully migrated all models")
	}

	return db
}

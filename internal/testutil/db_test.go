package testutil_test

import (
	"testing"

	"github.com/silly/testProject/internal/testutil"
)

type testModel struct {
	ID   uint `gorm:"primaryKey"`
	Name string
}

func TestSetupTestDB_CreatesInMemoryDB(t *testing.T) {
	db := testutil.SetupTestDB()
	if db == nil {
		t.Fatal("SetupTestDB() returned nil")
	}

	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("failed to get underlying sql.DB: %v", err)
	}

	if err := sqlDB.Ping(); err != nil {
		t.Fatalf("failed to ping database: %v", err)
	}
}

func TestSetupTestDB_MigratesModels(t *testing.T) {
	db := testutil.SetupTestDB(&testModel{})

	if !db.Migrator().HasTable(&testModel{}) {
		t.Fatal("expected testModel table to exist after migration")
	}

	// Verify we can insert and query
	record := testModel{Name: "test"}
	if err := db.Create(&record).Error; err != nil {
		t.Fatalf("failed to create record: %v", err)
	}

	var found testModel
	if err := db.First(&found, record.ID).Error; err != nil {
		t.Fatalf("failed to find record: %v", err)
	}

	if found.Name != "test" {
		t.Errorf("Name = %q; want %q", found.Name, "test")
	}
}

func TestSetupTestDB_MigratesMultipleModels(t *testing.T) {
	type anotherModel struct {
		ID    uint `gorm:"primaryKey"`
		Value int
	}

	db := testutil.SetupTestDB(&testModel{}, &anotherModel{})

	if !db.Migrator().HasTable(&testModel{}) {
		t.Error("expected testModel table to exist")
	}

	if !db.Migrator().HasTable(&anotherModel{}) {
		t.Error("expected anotherModel table to exist")
	}
}

func TestSetupTestDB_NoModels(t *testing.T) {
	db := testutil.SetupTestDB()
	if db == nil {
		t.Fatal("SetupTestDB() with no models returned nil")
	}
}

package testutil_test

import (
	"testing"
	"time"

	"github.com/silly/testProject/internal/testutil"
)

type assertEqualUser struct {
	ID        int
	Name      string
	Email     string
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time
}

type dtoUser struct {
	Name             string
	Email            string
	ID               int
	VerificationCode string
	CreatedAt        time.Time
}

type modelUser struct {
	Name      string
	Email     string
	Role      string
	ID        int
	CreatedAt time.Time
}

func TestAssertEqual(t *testing.T) {
	now := time.Now()
	later := now.Add(1 * time.Hour)

	t.Run("passes for identical structs", func(t *testing.T) {
		got := assertEqualUser{
			ID:    1,
			Name:  "Dina",
			Email: "dina@example.com",
		}
		want := assertEqualUser{
			ID:    1,
			Name:  "Dina",
			Email: "dina@example.com",
		}

		testutil.AssertEqual(t, got, want, "identical structs")
	})

	t.Run("ignores CreatedAt/UpdatedAt/DeletedAt differences", func(t *testing.T) {
		got := assertEqualUser{
			ID:        1,
			Name:      "Dina",
			Email:     "dina@example.com",
			CreatedAt: now,
			UpdatedAt: now,
			DeletedAt: &now,
		}
		want := assertEqualUser{
			ID:        1,
			Name:      "Dina",
			Email:     "dina@example.com",
			CreatedAt: later,
			UpdatedAt: later,
			DeletedAt: &later,
		}

		testutil.AssertEqual(t, got, want, "ignored timestamp fields")
	})

	t.Run("supports pointer inputs", func(t *testing.T) {
		got := &assertEqualUser{ID: 2, Name: "Ana", Email: "ana@example.com"}
		want := &assertEqualUser{ID: 2, Name: "Ana", Email: "ana@example.com"}

		testutil.AssertEqual(t, got, want, "pointer structs")
	})
}

func TestAssertFieldsEqual(t *testing.T) {
	now := time.Now()

	t.Run("passes for different struct types with shared fields", func(t *testing.T) {
		got := modelUser{
			Name:      "Dina",
			Email:     "dina@example.com",
			Role:      "admin", // does not exist in want -> ignored
			ID:        999,     // default skip
			CreatedAt: now,     // default skip
		}
		want := dtoUser{
			Name:             "Dina",
			Email:            "dina@example.com",
			ID:               1,      // default skip
			VerificationCode: "ABCD", // default skip
			CreatedAt:        now,    // default skip
		}

		testutil.AssertFieldsEqual(t, got, want, "shared fields")
	})

	t.Run("supports pointer inputs", func(t *testing.T) {
		got := &modelUser{Name: "Ana", Email: "ana@example.com", Role: "editor"}
		want := &dtoUser{Name: "Ana", Email: "ana@example.com"}

		testutil.AssertFieldsEqual(t, got, want, "pointer shared fields")
	})

	t.Run("supports extraSkipFields", func(t *testing.T) {
		got := modelUser{Name: "Ana", Email: "one@example.com", Role: "editor"}
		want := dtoUser{Name: "Ana", Email: "two@example.com"} // Email differs but skipped

		testutil.AssertFieldsEqual(t, got, want, "extra skip", "Email")
	})
}

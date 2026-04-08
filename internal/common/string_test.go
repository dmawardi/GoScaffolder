package common_test

import (
	"strings"
	"testing"

	"github.com/silly/testProject/internal/common"
)

func TestContainsString(t *testing.T) {
	tests := []struct {
		name       string
		s          string
		searchTerm string
		want       bool
	}{
		{"Found", "Hello World", "world", true},
		{"NotFound", "Hello World", "goodbye", false},
		{"CaseInsensitive", "HELLO WORLD", "hello", true},
		{"EmptySearchTerm", "Hello", "", true},
		{"EmptyString", "", "hello", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := common.ContainsString(tt.s, tt.searchTerm)
			if result != tt.want {
				t.Errorf("ContainsString(%q, %q) = %v; want %v", tt.s, tt.searchTerm, result, tt.want)
			}
		})
	}
}
func TestArrayContainsString(t *testing.T) {
	tests := []struct {
		name   string
		arr    []string
		target string
		want   bool
	}{
		{"Found", []string{"apple", "banana", "cherry"}, "banana", true},
		{"NotFound", []string{"apple", "banana", "cherry"}, "grape", false},
		{"EmptyArray", []string{}, "apple", false},
		{"CaseSensitive", []string{"Apple", "Banana"}, "apple", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := common.ArrayContainsString(tt.arr, tt.target)
			if result != tt.want {
				t.Errorf("ArrayContainsString(%v, %q) = %v; want %v", tt.arr, tt.target, result, tt.want)
			}
		})
	}
}
func TestGenerateRandomString(t *testing.T) {
	t.Run("Length", func(t *testing.T) {
		lengths := []int{5, 10, 20, 50}
		for _, n := range lengths {
			result, err := common.GenerateRandomString(n)
			if err != nil {
				t.Fatalf("GenerateRandomString(%d): unexpected error: %v", n, err)
			}
			if len(result) != n {
				t.Errorf("GenerateRandomString(%d): got length %d, want %d", n, len(result), n)
			}
		}
	})

	t.Run("OnlyAlphanumeric", func(t *testing.T) {
		result, err := common.GenerateRandomString(100)
		if err != nil {
			t.Fatalf("GenerateRandomString: unexpected error: %v", err)
		}

		for _, ch := range result {
			if !((ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || (ch >= '0' && ch <= '9')) {
				t.Errorf("GenerateRandomString: contains invalid character: %c", ch)
			}
		}
	})

	t.Run("Randomness", func(t *testing.T) {
		result1, err1 := common.GenerateRandomString(20)
		result2, err2 := common.GenerateRandomString(20)

		if err1 != nil || err2 != nil {
			t.Fatalf("GenerateRandomString: unexpected error")
		}

		if result1 == result2 {
			t.Error("GenerateRandomString: two calls produced identical strings (unlikely)")
		}
	})

	t.Run("ZeroLength", func(t *testing.T) {
		result, err := common.GenerateRandomString(0)
		if err != nil {
			t.Fatalf("GenerateRandomString(0): unexpected error: %v", err)
		}
		if result != "" {
			t.Error("GenerateRandomString(0): expected empty string")
		}
	})
}

func TestCapitalizeFirstLetter(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"LowercaseFirst", "hello", "Hello"},
		{"UppercaseFirst", "Hello", "Hello"},
		{"SingleChar", "h", "H"},
		{"EmptyString", "", ""},
		{"MultiWord", "hello world", "Hello world"},
		{"UnicodeChar", "ñoño", strings.ToUpper(string('ñ')) + "oño"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := common.CapitalizeFirstLetter(tt.in)
			if got != tt.want {
				t.Errorf("CapitalizeFirstLetter(%q) = %q; want %q", tt.in, got, tt.want)
			}
		})
	}
}

package auth_test

import (
	"reflect"
	"testing"

	"github.com/silly/testProject/internal/auth"
)

func TestActionFromMethod(t *testing.T) {
	tests := []struct {
		name   string
		method string
		want   string
	}{
		{"GET", "GET", "read"},
		{"POST", "POST", "create"},
		{"PUT", "PUT", "update"},
		{"DELETE", "DELETE", "delete"},
		{"Unknown", "PATCH", ""},
		{"LowercaseUnknown", "get", ""},
		{"Empty", "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := auth.ActionFromMethod(tt.method)
			if got != tt.want {
				t.Errorf("ActionFromMethod(%q) = %q; want %q", tt.method, got, tt.want)
			}
		})
	}
}

func TestFilterOnlyRolesToList(t *testing.T) {
	tests := []struct {
		name  string
		input [][]string
		want  []string
	}{
		{
			name: "ReturnsUniqueRolesFromBothColumns",
			input: [][]string{
				{"role:admin", "resource:users"},
				{"user:1", "role:editor"},
				{"role:admin", "role:editor"},
				{"user:2", "resource:orders"},
				{"role:viewer", "role:admin"},
			},
			want: []string{"role:admin", "role:editor", "role:viewer"},
		},
		{
			name: "NoRoles",
			input: [][]string{
				{"user:1", "resource:users"},
				{"group:ops", "permission:read"},
			},
			want: nil,
		},
		{
			name:  "EmptyInput",
			input: [][]string{},
			want:  nil,
		},
		{
			name: "RoleOnlyInSecondColumn",
			input: [][]string{
				{"user:1", "role:member"},
				{"user:2", "role:member"},
			},
			want: []string{"role:member"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := auth.FilterOnlyRolesToList(tt.input)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("FilterOnlyRolesToList(%v) = %v; want %v", tt.input, got, tt.want)
			}
		})
	}
}

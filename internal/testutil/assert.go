package testutil

import (
	"fmt"
	"reflect"
	"testing"
)

// AssertEqual compares two structs field-by-field and reports mismatches,
// ignoring auto-generated fields like timestamps and verification codes.
// It stops at the first mismatch and reports all differing fields.
func AssertEqual(t *testing.T, got, want interface{}, ctx string) {
	t.Helper()

	// Quick check: if values are deeply equal, test passes
	if reflect.DeepEqual(got, want) {
		return
	}

	// Get reflection values for both got and want
	gotVal := reflect.ValueOf(got)
	wantVal := reflect.ValueOf(want)

	// Ensure both values have the same type
	if gotVal.Type() != wantVal.Type() {
		t.Fatalf("%s type mismatch: got %T, want %T", ctx, got, want)
	}

	// Dereference pointers to access the underlying struct
	if gotVal.Kind() == reflect.Ptr {
		gotVal = gotVal.Elem()
		wantVal = wantVal.Elem()
	}

	// Only struct types are supported by this comparison
	if gotVal.Kind() != reflect.Struct {
		t.Fatalf("%s mismatch: got %#v, want %#v", ctx, got, want)
	}

	// Define fields to skip (auto-generated or non-deterministic fields)
	skipFields := map[string]bool{
		"CreatedAt": true,
		"UpdatedAt": true,
		"DeletedAt": true,
	}

	// Iterate through all struct fields and compare values
	var mismatches []string
	for i := 0; i < gotVal.NumField(); i++ {
		field := gotVal.Type().Field(i)

		// Skip fields in the skipFields map
		if skipFields[field.Name] {
			continue
		}

		// Get field values from both got and want
		gotField := gotVal.Field(i).Interface()
		wantField := wantVal.Field(i).Interface()

		// If field values don't match, record the mismatch
		if !reflect.DeepEqual(gotField, wantField) {
			mismatches = append(mismatches, fmt.Sprintf("\n  %s: got %#v, want %#v", field.Name, gotField, wantField))
		}
	}

	// If any mismatches were found, fail the test and report them
	if len(mismatches) > 0 {
		t.Fatalf("%s field mismatches:%s", ctx, fmt.Sprintf("%s", mismatches))
	}
}

// AssertFieldsEqual compares fields between two structs of potentially different types.
// It only compares fields that exist in both structs by name, ignoring type mismatches.
// Useful for comparing data transfer objects with domain models.
// Optional extraSkipFields can be provided to ignore additional fields by name.
func AssertFieldsEqual(t *testing.T, got, want interface{}, testName string, extraSkipFields ...string) {
	t.Helper()

	// Get reflection values for both got and want
	gotVal := reflect.ValueOf(got)
	wantVal := reflect.ValueOf(want)

	// Dereference pointers to access the underlying struct
	if gotVal.Kind() == reflect.Ptr {
		gotVal = gotVal.Elem()
	}
	if wantVal.Kind() == reflect.Ptr {
		wantVal = wantVal.Elem()
	}

	// Only struct types are supported by this comparison
	if gotVal.Kind() != reflect.Struct {
		t.Fatalf("%s: got value is not a struct", testName)
	}
	if wantVal.Kind() != reflect.Struct {
		t.Fatalf("%s: want value is not a struct", testName)
	}

	// Define fields to skip (auto-generated or non-deterministic fields)
	skipFields := map[string]bool{
		"CreatedAt":        true,
		"UpdatedAt":        true,
		"DeletedAt":        true,
		"ID":               true,
		"VerificationCode": true,
	}
	// Add any extra fields to skip
	for _, fieldName := range extraSkipFields {
		skipFields[fieldName] = true
	}

	// Build a map of fields names (excluding skipped fields) to their values for the want struct (for quicker lookup)
	wantFieldMap := make(map[string]reflect.Value)
	// Iterate through want struct fields and populate the map with non-skipped field values
	for i := 0; i < wantVal.NumField(); i++ {
		// Get the struct field definition to check its name
		field := wantVal.Type().Field(i)
		// If this field is not in the skipFields map, add it to the wantFieldMap for comparison
		if !skipFields[field.Name] {
			wantFieldMap[field.Name] = wantVal.Field(i)
		}
	}

	// Iterate through all struct fields in got and compare with want
	var mismatches []string
	// Loop through each field in the got struct
	for i := 0; i < gotVal.NumField(); i++ {
		field := gotVal.Type().Field(i)

		// Skip fields in the skipFields map
		if skipFields[field.Name] {
			continue
		}

		// Check if this field exists in the want struct
		wantField, exists := wantFieldMap[field.Name]
		if !exists {
			// Field doesn't exist in want, skip it
			continue
		}

		// Get field values from both got and want
		gotField := gotVal.Field(i).Interface()
		wantFieldInterface := wantField.Interface()

		// If field values don't match, record the mismatch
		if !reflect.DeepEqual(gotField, wantFieldInterface) {
			mismatches = append(mismatches, fmt.Sprintf("\n  %s: got %#v, want %#v", field.Name, gotField, wantFieldInterface))
		}
	}

	// If any mismatches were found, fail the test and report them
	if len(mismatches) > 0 {
		t.Fatalf("%s field mismatches:%s", testName, fmt.Sprintf("%s", mismatches))
	}
}

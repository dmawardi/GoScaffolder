package common

import (
	"testing"
)

func intPtr(v int) *int {
	return &v
}

func TestNewSchemaMetaData_InitializesFields(t *testing.T) {
	next := intPtr(3)
	prev := intPtr(1)

	meta := NewSchemaMetaData(100, 25, 4, 2, next, prev)
	got := meta.GetMetaData()

	if got.Total_Records != 100 {
		t.Fatalf("Total_Records: got %d, want %d", got.Total_Records, 100)
	}
	if got.Records_Per_Page != 25 {
		t.Fatalf("Records_Per_Page: got %d, want %d", got.Records_Per_Page, 25)
	}
	if got.Total_Pages != 4 {
		t.Fatalf("Total_Pages: got %d, want %d", got.Total_Pages, 4)
	}
	if got.Current_Page != 2 {
		t.Fatalf("Current_Page: got %d, want %d", got.Current_Page, 2)
	}
	if got.Next_Page == nil || *got.Next_Page != 3 {
		t.Fatalf("Next_Page: got %v, want %d", got.Next_Page, 3)
	}
	if got.Prev_Page == nil || *got.Prev_Page != 1 {
		t.Fatalf("Prev_Page: got %v, want %d", got.Prev_Page, 1)
	}
}

func TestCalculateCurrentlyShowingRecords_WithNextPage_ReturnsRecordsPerPage(t *testing.T) {
	next := intPtr(2)
	s := &schemaMetaData{
		Total_Records:    23,
		Records_Per_Page: 10,
		Current_Page:     1,
		Next_Page:        next,
	}

	got := s.CalculateCurrentlyShowingRecords()
	want := 10

	if got != want {
		t.Fatalf("CalculateCurrentlyShowingRecords(): got %d, want %d", got, want)
	}
}

func TestCalculateCurrentlyShowingRecords_LastPageWithRemainder(t *testing.T) {
	s := &schemaMetaData{
		Total_Records:    23,
		Records_Per_Page: 10,
		Current_Page:     3,
		Next_Page:        nil,
	}

	got := s.CalculateCurrentlyShowingRecords()
	want := 3

	if got != want {
		t.Fatalf("CalculateCurrentlyShowingRecords(): got %d, want %d", got, want)
	}
}

func TestCalculateCurrentlyShowingRecords_LastPageNoRemainder(t *testing.T) {
	s := &schemaMetaData{
		Total_Records:    20,
		Records_Per_Page: 10,
		Current_Page:     2,
		Next_Page:        nil,
	}

	got := s.CalculateCurrentlyShowingRecords()
	want := 10

	if got != want {
		t.Fatalf("CalculateCurrentlyShowingRecords(): got %d, want %d", got, want)
	}
}

func TestGetMetaData_ReturnsStructCopyForScalarFields(t *testing.T) {
	// Set up original schemaMetaData with pointer fields
	next := intPtr(3)
	prev := intPtr(1)

	// Create original schemaMetaData
	original := &schemaMetaData{
		Total_Records:    50,
		Records_Per_Page: 10,
		Total_Pages:      5,
		Current_Page:     2,
		Next_Page:        next,
		Prev_Page:        prev,
	}

	// Get a copy of the meta data for
	copied := original.GetMetaData()
	// Mutate the copy's scalar fields to verify that the original is not affected
	copied.Total_Pages = 999
	copied.Current_Page = 888
	copied.Total_Records = 777

	if original.Total_Pages != 5 {
		t.Fatalf("original.Total_Pages mutated: got %d, want %d", original.Total_Pages, 5)
	}
	if original.Current_Page != 2 {
		t.Fatalf("original.Current_Page mutated: got %d, want %d", original.Current_Page, 2)
	}
	if original.Total_Records != 50 {
		t.Fatalf("original.Total_Records mutated: got %d, want %d", original.Total_Records, 50)
	}
	if copied.Total_Pages != 999 {
		t.Fatalf("copied.Total_Pages not updated: got %d, want %d", copied.Total_Pages, 999)
	}
	if copied.Current_Page != 888 {
		t.Fatalf("copied.Current_Page not updated: got %d, want %d", copied.Current_Page, 888)
	}
	if copied.Total_Records != 777 {
		t.Fatalf("copied.Total_Records not updated: got %d, want %d", copied.Total_Records, 777)
	}
}

package common

// Validation Error Response
type ValidationError struct {
	Validation_errors map[string][]string `json:"validation_errors"`
}

// Bulk Delete Response
type BulkDeleteResponse struct {
	Success        bool    `json:"success"`
	DeletedRecords int     `json:"deleted_records"`
	Errors         []error `json:"errors"`
}

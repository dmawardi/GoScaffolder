package auth

type policySet struct {
	Subject string // e.g., "role:admin"
	Object  string // e.g., "/data/*"
	Action  string // e.g., "read"
}

type Policy struct {
	PType   string // e.g., "p" for policy
	Subject string // e.g., "role:admin"
	Object  string // e.g., "/data/*"
	Action  string // e.g., "read"
}

type GroupingPolicy struct {
	PType string // e.g., "g" for grouping policy
	User  string // e.g., "alice"
	Role  string // e.g., "role:admin"
}

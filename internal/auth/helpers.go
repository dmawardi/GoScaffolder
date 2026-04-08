package auth

import (
	"strings"

	"github.com/silly/testProject/internal/common"
)

// Takes the http method and returns a string based on it
// for authorization assessment
func ActionFromMethod(httpMethod string) string {
	switch httpMethod {
	case "GET":
		return "read"
	case "POST":
		return "create"
	case "PUT":
		return "update"
	case "DELETE":
		return "delete"
	default:
		return ""
	}
}

// Finds all the unique roles (based on prefix "role:") from a list of role and assignment pairs
func FilterOnlyRolesToList(rolesAndAssignments [][]string) []string {
	var roles []string
	// Filter out the roles that are not user assigned
	for _, policy := range rolesAndAssignments {
		if strings.HasPrefix(policy[0], "role:") {
			// If not already contained within the slice, add it
			if !common.ArrayContainsString(roles, policy[0]) {
				roles = append(roles, policy[0])
			}
		}
		// If inherits from is a role, add it to the slice
		if strings.HasPrefix(policy[1], "role:") {
			// If not already contained within the slice, add it
			if !common.ArrayContainsString(roles, policy[1]) {
				roles = append(roles, policy[1])
			}
		}
	}
	return roles
}

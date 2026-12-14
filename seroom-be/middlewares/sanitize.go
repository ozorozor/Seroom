package middleware

import (
	"regexp"
	"strings"
)

// validUUID matches standard UUID format (with or without hyphens)
var validUUID = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// SanitizeFilter escapes single quotes in user-provided filter strings.
//
// JANGAN dijadikan pengaman utama: ini tidak cukup mencegah SQL injection.
// Kirim input user lewat placeholder `?` (mis. filterArgs di
// DatatablesStructOrdered, atau database.DB.Raw(query, args...)).
func SanitizeFilter(filter string) string {
	// Escape single quotes by doubling them (standard SQL escaping)
	return strings.ReplaceAll(filter, "'", "''")
}

// BuildSafeInClause generates a safe SQL IN clause with placeholders
// and returns the placeholder string and the values slice.
// Example: BuildSafeInClause(["id1", "id2"]) → ("?,?", ["id1", "id2"])
func BuildSafeInClause(values []string) (string, []interface{}) {
	if len(values) == 0 {
		// Return impossible condition to match nothing
		return "NULL", nil
	}
	placeholders := make([]string, len(values))
	args := make([]interface{}, len(values))
	for i, v := range values {
		placeholders[i] = "?"
		args[i] = v
	}
	return strings.Join(placeholders, ","), args
}

// BuildSafeInClauseString generates a safe SQL IN clause as a raw string
// by validating each value as a UUID. Non-UUID values are silently skipped.
// Use this for Datatables middleware which only accepts raw query strings.
// Example: BuildSafeInClauseString(["uuid1", "uuid2"]) → "'uuid1','uuid2'"
// Returns NULL if no valid values (IN (NULL) matches nothing and is type-safe for uuid columns).
func BuildSafeInClauseString(values []string) string {
	var safe []string
	for _, v := range values {
		if ValidateUUID(v) {
			safe = append(safe, "'"+v+"'")
		}
	}
	if len(safe) == 0 {
		return "NULL"
	}
	return strings.Join(safe, ",")
}

// ValidateUUID checks if a string looks like a valid UUID (RFC 4122 format).
// Use this to validate IDs before using them in queries.
func ValidateUUID(id string) bool {
	return validUUID.MatchString(id)
}

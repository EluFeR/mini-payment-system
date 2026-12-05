package domain

import "regexp"

var uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// ValidateUUID checks that a text looks like a UUID.
// Without this check, a wrong ID in the URL would crash the database query.
func ValidateUUID(s string) error {
	if !uuidPattern.MatchString(s) {
		return NewValidationError("ID is not a valid UUID")
	}
	return nil
}

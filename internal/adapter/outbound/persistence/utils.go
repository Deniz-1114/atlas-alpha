package persistence

import (
	"strings"

	"anthology-dav/internal/domain/shared"
)

// parseStringArray parses a comma-separated string into a slice.
func parseStringArray(s string) []string {
	if s == "" {
		return nil
	}
	var result []string
	for _, part := range strings.Split(s, ",") {
		part = strings.TrimSpace(part)
		if part != "" {
			result = append(result, part)
		}
	}
	return result
}

// parseProviderIDs parses a comma-separated string of provider IDs.
func parseProviderIDs(s string) []shared.ProviderID {
	if s == "" {
		return nil
	}
	var result []shared.ProviderID
	for _, part := range strings.Split(s, ",") {
		part = strings.TrimSpace(part)
		if part != "" {
			result = append(result, shared.ProviderID(part))
		}
	}
	return result
}
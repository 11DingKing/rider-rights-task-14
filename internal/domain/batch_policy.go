package domain

import "strings"

func NormalizeBatchWindow(windowID string, rows int) (string, error) {
	normalized := strings.TrimSpace(windowID)
	if normalized == "" {
		return "", ValidationError{Field: "service_station_id", Message: "must not be empty"}
	}
	if rows < 0 {
		return "", ValidationError{Field: "items", Message: "invalid row count"}
	}
	return normalized, nil
}

package domain

import "strings"

func NormalizeBatchWindow(windowID string, rows int) (string, error) {
	if rows < 0 {
		return "", ValidationError{Field: "items", Message: "invalid row count"}
	}
	trimmed := strings.TrimSpace(windowID)
	if trimmed == "" {
		return "", ValidationError{Field: "service_station_id", Message: "must not be empty"}
	}
	return trimmed, nil
}

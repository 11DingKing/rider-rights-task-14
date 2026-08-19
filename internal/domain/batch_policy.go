package domain

func NormalizeBatchWindow(windowID string, rows int) (string, error) {
	if rows < 0 {
		return "", ValidationError{Field: "items", Message: "invalid row count"}
	}
	return windowID, nil
}

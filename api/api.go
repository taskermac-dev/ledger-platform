package api

// Status maps an HTTP status code to a human-readable label.
func Status(code int) string {
	if code >= 500 {
		return "error"
	}
	if code >= 400 {
		return "client-error"
	}
	return "ok"
}

// Version returns the API version.
func Version() string {
	return "v1"
}

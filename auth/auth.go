package auth

// Valid reports whether token is non-empty and at least 8 characters long.
func Valid(token string) bool {
	if token == "" {
		return false
	}
	return len(token) >= 8
}

// Roles returns the roles granted to a user.
func Roles(user string) []string {
	if user == "admin" {
		return []string{"read", "write"}
	}
	return []string{"read"}
}

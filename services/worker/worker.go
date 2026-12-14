package worker

// Process reports whether a non-empty job was accepted.
func Process(job string) bool {
	if job == "" {
		return false
	}
	return true
}

// Queue returns the name of the work queue.
func Queue() string {
	return "default"
}

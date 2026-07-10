package db

// check panics on invariant violations rather than returning an error,
// because continuing with a broken invariant corrupts data silently.
// Fail-fast inside the package — the caller's only option is a bug fix.
func check(cond bool) {
	if !cond {
		panic("assertion failure")
	}
}

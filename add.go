// Package rehearsal is the smallest Go module a Fugaro release canary can build and test.
package rehearsal

// Add returns a + b.
func Add(a, b int) int {
	return a + b
}

// Sub returns a - b.
func Sub(a, b int) int {
	return a - b
}

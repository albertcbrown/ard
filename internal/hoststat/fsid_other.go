//go:build !unix

package hoststat

// fsidFor has no filesystem id off unix; 0 disables de-duplication.
func fsidFor(string) uint64 { return 0 }

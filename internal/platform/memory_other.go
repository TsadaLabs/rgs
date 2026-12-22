//go:build !linux

package platform

// The native development runner uses the Go heap target and input limits.
func limitMemory() error { return nil }

//go:build !windows

package internal

// The other platforms ignore the exceptions passed with the system proxy.
func systemProxyBypass() []string { return nil }

package internal

import (
	"path"
	"strings"
	"testing"
)

func TestMergeBypassKeepsUserEntries(t *testing.T) {
	got := mergeBypass(" *.corp.example;10.*; <local>;;LOCALHOST", privateBypass())
	joined := strings.Join(got, ";")
	if !strings.HasPrefix(joined, "*.corp.example;10.*;<local>;LOCALHOST;127.*;") {
		t.Fatalf("user entries are not kept first: %q", joined)
	}
	if again := strings.Join(mergeBypass(joined, privateBypass()), ";"); again != joined {
		t.Fatalf("second merge changed the list: %q", again)
	}
}

func TestPrivateBypassRanges(t *testing.T) {
	matches := func(address string) bool {
		for _, pattern := range privateBypass() {
			if ok, _ := path.Match(pattern, address); ok {
				return true
			}
		}
		return false
	}
	for _, address := range []string{"localhost", "127.0.0.1", "10.1.2.3", "172.16.0.1", "172.31.255.1", "192.168.1.1", "169.254.1.1"} {
		if !matches(address) {
			t.Errorf("%s goes through the proxy", address)
		}
	}
	for _, address := range []string{"8.8.8.8", "100.1.1.1", "172.15.0.1", "172.32.0.1", "192.169.0.1", "110.1.1.1", "example.com"} {
		if matches(address) {
			t.Errorf("%s bypasses the proxy", address)
		}
	}
}

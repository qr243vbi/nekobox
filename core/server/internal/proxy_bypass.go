package internal

import (
	"strconv"
	"strings"
)

// privateBypass lists the private IPv4 ranges in the wildcard form Windows
// uses for proxy exceptions. The direct outbound is bound to the default
// interface, so an address behind another VPN cannot be reached through the
// proxy at all; the browser has to connect to it on its own.
func privateBypass() []string {
	list := []string{"localhost", "127.*", "10.*", "192.168.*", "169.254.*"}
	for i := 16; i <= 31; i++ {
		list = append(list, "172."+strconv.Itoa(i)+".*")
	}
	return list
}

// mergeBypass keeps the user's own exceptions and adds the missing ones.
func mergeBypass(current string, extra []string) []string {
	var result []string
	seen := make(map[string]bool)
	add := func(entry string) {
		entry = strings.TrimSpace(entry)
		if key := strings.ToLower(entry); entry != "" && !seen[key] {
			seen[key] = true
			result = append(result, entry)
		}
	}
	for _, entry := range strings.FieldsFunc(current, func(r rune) bool { return r == ';' || r == ' ' }) {
		add(entry)
	}
	for _, entry := range extra {
		add(entry)
	}
	return result
}

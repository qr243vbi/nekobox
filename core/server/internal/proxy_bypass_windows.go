package internal

import (
	"log"

	"golang.org/x/sys/windows/registry"
)

// systemProxyBypass returns the exceptions to set together with the system
// proxy. Setting them replaces the whole list, so the current one is kept.
func systemProxyBypass() []string {
	var current string
	key, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Internet Settings`, registry.QUERY_VALUE)
	if err == nil {
		defer key.Close()
		current, _, err = key.GetStringValue("ProxyOverride")
		if err == registry.ErrNotExist {
			err = nil
		}
	}
	if err != nil {
		// Do not overwrite a list that could not be read.
		log.Printf("Cannot read system proxy exceptions, leaving them unchanged: %v", err)
		return nil
	}
	return mergeBypass(current, privateBypass())
}

// SPDX-License-Identifier:Apache-2.0

package hostnetwork

import (
	"net"
	"path/filepath"
)

// IsPattern returns true if the string contains glob pattern characters.
func IsPattern(s string) bool {
	for _, c := range s {
		if c == '*' || c == '?' || c == '[' {
			return true
		}
	}
	return false
}

// MatchNICs returns a list of interface names that match the given patterns.
// Patterns can be exact interface names or glob patterns (e.g., "eth*", "eth?.4000").
func MatchNICs(patterns []string) ([]string, error) {
	interfaces, err := net.Interfaces()
	if err != nil {
		return nil, err
	}

	var matched []string
	seen := make(map[string]bool)

	for _, pattern := range patterns {
		if IsPattern(pattern) {
			for _, iface := range interfaces {
				if seen[iface.Name] {
					continue
				}
				match, err := filepath.Match(pattern, iface.Name)
				if err != nil {
					return nil, err
				}
				if match {
					matched = append(matched, iface.Name)
					seen[iface.Name] = true
				}
			}
		} else {
			if seen[pattern] {
				continue
			}
			matched = append(matched, pattern)
			seen[pattern] = true
		}
	}

	return matched, nil
}

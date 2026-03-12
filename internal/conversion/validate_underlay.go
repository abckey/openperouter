// SPDX-License-Identifier:Apache-2.0

package conversion

import (
	"fmt"
	"net"
	"regexp"

	"github.com/openperouter/openperouter/api/v1alpha1"
)

func ValidateUnderlays(underlays []v1alpha1.Underlay) error {
	if len(underlays) > 1 {
		return fmt.Errorf("can't have more than one underlay")
	}

	for _, underlay := range underlays {
		if underlay.Spec.ASN == 0 {
			return fmt.Errorf("underlay %s must have a valid ASN", underlay.Name)
		}

		for _, neighbor := range underlay.Spec.Neighbors {
			// For interface-based neighbors, ASN check is not applicable
			if neighbor.Interface == "" && underlay.Spec.ASN == neighbor.ASN {
				return fmt.Errorf("underlay %s local ASN %d must be different from remote ASN %d", underlay.Name, underlay.Spec.ASN, neighbor.ASN)
			}
		}

		if underlay.Spec.EVPN != nil {
			if _, _, err := net.ParseCIDR(underlay.Spec.EVPN.VTEPCIDR); err != nil {
				return fmt.Errorf("invalid vtep CIDR format for underlay %s: %s - %w", underlay.Name, underlay.Spec.EVPN.VTEPCIDR, err)
			}
		}

		for _, n := range underlay.Spec.Nics {
			if err := isValidNicPattern(n); err != nil {
				return fmt.Errorf("invalid nic pattern for underlay %s: %s - %w", underlay.Name, n, err)
			}
		}
	}
	return nil
}

// isValidNicPattern validates a NIC name or glob pattern.
// Allows alphanumeric characters, dots, hyphens, underscores, and glob wildcards (* and ?).
// Pattern must start with an alphanumeric character or glob wildcard.
func isValidNicPattern(pattern string) error {
	if len(pattern) == 0 {
		return fmt.Errorf("nic pattern cannot be empty")
	}
	if len(pattern) > 15 {
		return fmt.Errorf("nic pattern too long (max 15 characters)")
	}
	// Pattern must start with alphanumeric or glob wildcard, then allow dots, hyphens, underscores
	validPattern := regexp.MustCompile(`^[a-zA-Z0-9*?][a-zA-Z0-9._*?-]*$`)
	if !validPattern.MatchString(pattern) {
		return fmt.Errorf("nic pattern contains invalid characters or starts with invalid character")
	}
	return nil
}

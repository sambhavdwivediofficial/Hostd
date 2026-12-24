package domain

import (
	"fmt"
	"net"
)

func VerifyPointsTo(hostname, expectedIP string) (bool, error) {
	ips, err := net.LookupHost(hostname)
	if err != nil {
		return false, fmt.Errorf("failed to resolve %s: %w", hostname, err)
	}

	for _, ip := range ips {
		if ip == expectedIP {
			return true, nil
		}
	}

	return false, nil
}

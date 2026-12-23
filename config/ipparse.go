package config

import "fmt"

// parseIPv4 splits a dotted-quad string into its four octets.
func parseIPv4(s string, a, b, c, d *int) (int, error) {
	return fmt.Sscanf(s, "%d.%d.%d.%d", a, b, c, d)
}

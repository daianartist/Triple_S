package utils

import "regexp"

var bucketRegex = regexp.MustCompile(`^[a-z0-9][a-z0-9.-]{1,61}[a-z0-9]$`)

func ValidBucketName(name string) bool {
	if len(name) < 3 || len(name) > 63 {
		return false
	}
	if bucketRegex.MatchString(name) == false {
		return false
	}
	// Reject IP addresses like 192.168.0.1
	ipPattern := regexp.MustCompile(`^\d+\.\d+\.\d+\.\d+$`)
	return !ipPattern.MatchString(name)
}

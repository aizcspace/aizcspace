// Package common provides common utilities
package utils

import (
	"time"
)

// GetCurrentTime returns the current time
func GetCurrentTime() time.Time {
	return time.Now()
}

// UnixTimestamp returns the current Unix timestamp
func UnixTimestamp() int64 {
	return time.Now().Unix()
}

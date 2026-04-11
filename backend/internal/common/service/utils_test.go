package utils

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestGetCurrentTime(t *testing.T) {
	before := time.Now()
	result := GetCurrentTime()
	after := time.Now()

	assert.True(t, result.After(before) || result.Equal(before))
	assert.True(t, result.Before(after) || result.Equal(after))
}

func TestUnixTimestamp(t *testing.T) {
	before := time.Now().Unix()
	result := UnixTimestamp()
	after := time.Now().Unix()

	assert.True(t, result >= before)
	assert.True(t, result <= after)
}

func TestUnixTimestamp_Consistency(t *testing.T) {
	ts1 := UnixTimestamp()
	ts2 := UnixTimestamp()

	// Should be same or very close since they execute in quick succession
	assert.True(t, ts2 >= ts1)
}

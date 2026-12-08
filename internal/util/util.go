// Package util holds small helpers that replace java.util.UUID / DateUtils.
package util

import (
	"crypto/rand"
	"fmt"
	"strings"
	"time"
)

// NewUUID returns a random (version 4) UUID string,
// equivalent to UUID.randomUUID().toString() in Java.
func NewUUID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(err)
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// FormatUTC formats t as yyyy-MM-dd'T'HH:mm:ss'Z' (DateUtils.formatToUtcString).
func FormatUTC(t time.Time) string {
	return t.UTC().Format("2006-01-02T15:04:05") + "Z"
}

// UnixToUTC converts epoch seconds to a UTC time (DateUtils.convertUnixToLocal).
func UnixToUTC(sec int64) time.Time {
	return time.Unix(sec, 0).UTC()
}

// IsBlank reports whether s is empty after trimming like Java's String.trim()
// (which strips every character <= U+0020).
func IsBlank(s string) bool {
	return strings.TrimFunc(s, func(r rune) bool { return r <= ' ' }) == ""
}

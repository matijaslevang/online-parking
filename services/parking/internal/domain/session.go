package domain

import "time"

func RemainingSeconds(now time.Time, expiresAt time.Time) int64 {
	remaining := int64(expiresAt.Sub(now).Seconds())
	if remaining < 0 {
		return 0
	}
	return remaining
}

func ExtensionsRemaining(extensionAllowed bool, maxExtensionCount int, extensionCount int) int {
	if !extensionAllowed || maxExtensionCount <= 0 || extensionCount >= maxExtensionCount {
		return 0
	}
	return maxExtensionCount - extensionCount
}

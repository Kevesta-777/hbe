package utils

import (
	"fmt"
	"time"
)

const (
	userKey              string        = "user_%d"
	agencyKey            string        = "agency_%d"
	ContextCacheDuration time.Duration = time.Minute * 5
)

func LocalCacheUserKey(userId int) string {
	return fmt.Sprintf(userKey, userId)
}

func LocalCacheAgencyKey(agencyId int) string {
	return fmt.Sprintf(agencyKey, agencyId)
}


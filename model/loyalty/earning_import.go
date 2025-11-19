package loyalty

import "time"

type EarningImport struct {

	AgentId int
	Points float32
	ExpireAt time.Time
}

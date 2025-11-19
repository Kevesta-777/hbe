package directsupplier

import "time"

type CancellationPolicy struct {
	Items []*CancellationPolicyItem
}

type CancellationPolicyItem struct {
	DateFrom     time.Time
	TotalPenalty int
}

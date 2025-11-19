package model

type IProviderInventory interface {
	ProviderId() int
	LowestRate() float32
}

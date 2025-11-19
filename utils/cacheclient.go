package utils

import (
	"fmt"
	"os"
	"time"

	"github.com/bradfitz/gomemcache/memcache"
)

type CacheItem struct {
	Key   string
	Value []byte

	Expiration int // in secs
}

type ICacheProvider interface {
	Set(cacheItem *CacheItem) error
	Get(key string) (*CacheItem, error)
}

type MemcachedProvider struct {
	Client  *memcache.Client
	EnvCode string
}

func NewMemcachedProvider(endpoint, envCode string) *MemcachedProvider {

	client := &MemcachedProvider{Client: memcache.New(endpoint), EnvCode: envCode}
	client.Client.Timeout = 1000 * time.Millisecond

	return client
}

func (m *MemcachedProvider) PrepareKey(originalKey string) string {
	return fmt.Sprintf("%s_%s", originalKey, m.EnvCode)
}

func (m *MemcachedProvider) Set(cacheItem *CacheItem) error {

	err := m.Client.Set(&memcache.Item{Key: m.PrepareKey(cacheItem.Key), Value: cacheItem.Value, Expiration: int32(cacheItem.Expiration)})

	if err != nil {
		fmt.Println("func (m *MemcachedProvider) Set(cacheItem *CacheItem)", os.Getenv("CACHE_HBE_ENDPOINT"), err)
	}

	return err
}

func (m *MemcachedProvider) Get(key string) (*CacheItem, error) {

	item, err := m.Client.Get(m.PrepareKey(key))

	if err == nil && item != nil {
		return &CacheItem{Key: key /*item.Key*/, Value: item.Value, Expiration: int(item.Expiration)}, err
	}

	return nil, err
}

type CacheFactory struct {
	Endpoint string
	EnvCode  string
}

func NewCacheFactoryWithDefaults() *CacheFactory {
	return &CacheFactory{Endpoint: os.Getenv("CACHE_HBE_ENDPOINT"), EnvCode: os.Getenv("CACHE_HBE_ENVCODE")}
}

func (m *CacheFactory) CreateCacheProvider() ICacheProvider {
	return ICacheProvider(NewMemcachedProvider(m.Endpoint, m.EnvCode))
}

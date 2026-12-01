package caching

import (
	"sync"
	"time"
	"uuid"

	"ecomps.boobles.cloud/mango/global"
)

type CacheManager[T any] struct {
	entry map[string]*CacheEntry[T]
	lock  sync.Mutex
}

type CacheEntry[T any] struct {
	TenantId  uuid.UUID
	Item      T
	expiresAt time.Time
}

func CreateNewCacheManager[T any]() *CacheManager[T] {
	return &CacheManager[T]{
		entry: make(map[string]*CacheEntry[T]),
		lock:  sync.Mutex{},
	}
}

func CreateNewCacheEntry[T any](tenantId uuid.UUID, item T) *CacheEntry[T] {
	return &CacheEntry[T]{
		TenantId:  tenantId,
		Item:      item,
		expiresAt: time.Now().Add(2 * time.Hour),
	}
}

// ================= Cache entry stuff =================
// Checks if an entry is expired
func (c *CacheEntry[T]) IsEntryExpired() bool {
	return time.Now().After(c.expiresAt)
}

// ================= Cache management stuff =================

func (c *CacheManager[T]) GetItemByKey(k string, tenantId uuid.UUID) (T, error) {
	c.lock.Lock()
	defer c.lock.Unlock()

	entry, ok := c.entry[k]

	if !ok {
		return entry.Item, global.ERR_KEY_NOT_FOUND
	}

	if entry.IsEntryExpired() {
		c.RemoveEntry(k)
		return entry.Item, global.ERR_ENTRY_EXPIRED
	}

	// Security check, so every tenant gets the right stuff
	if entry.TenantId.Compare(tenantId) != 0 {
		return entry.Item, global.ERR_KEY_NOT_FOUND
	}

	return entry.Item, nil
}

func (c *CacheManager[T]) GetItemsForTenant(tenantId uuid.UUID) ([]T, error) {

	c.lock.Lock()
	defer c.lock.Unlock()

	tmp := make([]T, 0, 20)

	for k := range c.entry {
		if tenantId.Compare(c.entry[k].TenantId) == 0 {
			tmp = append(tmp, c.entry[k].Item)
		}
	}

	if len(tmp) == 0 {
		return tmp, global.ERR_NO_DATA_FOUND
	}
	return tmp, nil
}

func (c *CacheManager[T]) SetOrUpdateItem(item T, tenantId uuid.UUID, key string) error {

	c.lock.Lock()
	defer c.lock.Unlock()

	if tenantId.Compare(uuid.Max()) == 0 || tenantId.Compare(uuid.Nil()) == 0 {
		return global.ERR_TENANT_ID_INVALID
	}

	c.entry[key] = CreateNewCacheEntry(tenantId, item)

	return nil
}

func (c *CacheManager[T]) RemoveEntry(k string) {

	c.lock.Lock()
	defer c.lock.Unlock()
	delete(c.entry, k)
}

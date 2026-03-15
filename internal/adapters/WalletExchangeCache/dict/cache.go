package dict

import (
	"sync"
	"time"
)

type walletExchangeCache struct {
	ttl       time.Duration
	cleanup   time.Duration
	cache     map[string]*cacheData
	mu        sync.RWMutex
	stopCh    chan struct{}
	stopOnce  sync.Once
	startOnce sync.Once
}

type cacheData struct {
	fromCurrency string
	toCurrency   string
	rate         float32
	expiresAt    time.Time
}

func NewWalletExchangeCache(ttl, cleanupInterval time.Duration) *walletExchangeCache {
	if ttl <= 0 {
		ttl = 15 * time.Second
	}
	if cleanupInterval <= 0 {
		cleanupInterval = ttl
	}

	c := &walletExchangeCache{
		ttl:     ttl,
		cleanup: cleanupInterval,
		cache:   make(map[string]*cacheData),
		stopCh:  make(chan struct{}),
	}
	c.start()
	return c
}

func (c *walletExchangeCache) start() {
	c.startOnce.Do(func() {
		go c.dispatcher()
	})
}

func (c *walletExchangeCache) dispatcher() {
	ticker := time.NewTicker(c.cleanup)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			c.cleanupExpired()
		case <-c.stopCh:
			return
		}
	}
}

func (c *walletExchangeCache) cleanupExpired() {
	now := time.Now()
	c.mu.Lock()
	defer c.mu.Unlock()
	for k, v := range c.cache {
		if now.After(v.expiresAt) {
			delete(c.cache, k)
		}
	}
}

func (c *walletExchangeCache) Stop() {
	c.stopOnce.Do(func() {
		close(c.stopCh)
	})
}

func (c *walletExchangeCache) Get(key string, fromCurrency string, toCurrency string) (float32, bool) {
	c.mu.RLock()
	v, ok := c.cache[key]
	c.mu.RUnlock()
	if !ok {
		return 0, false
	}
	if v.fromCurrency != fromCurrency || v.toCurrency != toCurrency {
		return 0, false
	}
	if time.Now().After(v.expiresAt) {
		c.mu.Lock()
		delete(c.cache, key)
		c.mu.Unlock()
		return 0, false
	}
	return v.rate, true
}

func (c *walletExchangeCache) Set(key string, fromCurrency string, toCurrency string, rate float32) {
	c.mu.Lock()
	c.cache[key] = &cacheData{
		fromCurrency: fromCurrency,
		toCurrency:   toCurrency,
		rate:         rate,
		expiresAt:    time.Now().Add(c.ttl),
	}
	c.mu.Unlock()
}

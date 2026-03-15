package dict

import (
	"testing"
	"time"
)

func TestGetReturnsFalseWhenMissing(t *testing.T) {
	c := NewWalletExchangeCache(100*time.Millisecond, 50*time.Millisecond)
	t.Cleanup(c.Stop)

	_, ok := c.Get("u1", "USD", "RUB")
	if ok {
		t.Fatalf("expected cache miss")
	}
}

func TestGetReturnsFalseWhenPairDoesNotMatch(t *testing.T) {
	c := NewWalletExchangeCache(100*time.Millisecond, 50*time.Millisecond)
	t.Cleanup(c.Stop)

	c.Set("u1", "USD", "RUB", 90)
	_, ok := c.Get("u1", "EUR", "RUB")
	if ok {
		t.Fatalf("expected cache miss for different pair")
	}
}

func TestGetReturnsFalseWhenExpired(t *testing.T) {
	c := NewWalletExchangeCache(30*time.Millisecond, 10*time.Millisecond)
	t.Cleanup(c.Stop)

	c.Set("u1", "USD", "RUB", 90)
	time.Sleep(40 * time.Millisecond)

	_, ok := c.Get("u1", "USD", "RUB")
	if ok {
		t.Fatalf("expected cache miss after ttl")
	}
}

func TestGetReturnsRateWhenHit(t *testing.T) {
	c := NewWalletExchangeCache(200*time.Millisecond, 50*time.Millisecond)
	t.Cleanup(c.Stop)

	c.Set("u1", "USD", "RUB", 90)
	rate, ok := c.Get("u1", "USD", "RUB")
	if !ok {
		t.Fatalf("expected cache hit")
	}
	if rate != 90 {
		t.Fatalf("expected rate 90, got %v", rate)
	}
}

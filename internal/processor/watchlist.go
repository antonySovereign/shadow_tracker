package processor

import "sync"

// Watchlist предоставляет потокобезопасный реестр отслеживаемых кошельков
type Watchlist struct {
	mu      sync.RWMutex
	wallets map[string]bool
}

func NewWatchlist(addresses []string) *Watchlist {
	m := make(map[string]bool)
	for _, addr := range addresses {
		m[addr] = true
	}
	return &Watchlist{wallets: m}
}

func (wl *Watchlist) Contains(address string) bool {
	wl.mu.RLock()
	defer wl.mu.RUnlock()
	return wl.wallets[address]
}

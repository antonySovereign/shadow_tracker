package domain

// SwapEvent представляет из себя агрегированную структуру транзакции на Pump.fun
type SwapEvent struct {
	WalletAddress string
	TokenMint     string
	IsBuy         bool
	SolAmount     uint64 // в лампортах (1 SOL = 1e9 лампортов)
	Timestamp     int64
}

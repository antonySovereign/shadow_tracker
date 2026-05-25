package monitor

// SolanaNotification сопоставляет структуру Solana JSON-RPC для WebSocket подписок.
// Разработано как универсальное решение для десериализации programNotification и logsNotification.
type SolanaNotification struct {
	JSONRPC string `json:"jsonrpc"`
	Method  string `json:"method"`
	Params  struct {
		Subscription int `json:"subscription"`
		Result       struct {
			Context struct {
				Slot uint64 `json:"slot"`
			} `json:"context"`
			Value struct {
				// Поля для programSubscribe (изменение аккаунтов)
				Pubkey  string `json:"pubkey,omitempty"`
				Account struct {
					Lamports   uint64 `json:"lamports"`
					Data       any    `json:"data"` // jsonParsed или base64 представление
					Owner      string `json:"owner"`
					Executable bool   `json:"executable"`
					RentEpoch  uint64 `json:"rentEpoch"`
				} `json:"account,omitempty"`

				// Поля для logsSubscribe (логи транзакций)
				Signature string   `json:"signature,omitempty"`
				Err       any      `json:"err,omitempty"`
				Logs      []string `json:"logs,omitempty"`
			} `json:"value"`
		} `json:"result"`
	} `json:"params"`
}

type SubscriptionResponse struct {
	JSONRPC string `json:"jsonrpc"`
	Result  int    `json:"result"`
	ID      int    `json:"id"`
}

package monitor

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/antonysovereign/shadow_tracker/internal/parser"
	"github.com/antonysovereign/shadow_tracker/internal/processor"
	"github.com/gorilla/websocket"
)

// PumpMonitor координирует пайплайн обработки сообщений и переподключения
type PumpMonitor struct {
	rpcWSS     string
	watchlist  *processor.Watchlist
	dataChan   chan []byte
	numWorkers int
}

func NewPumpMonitor(rpcWSS string, watchlist *processor.Watchlist, numWorkers int) *PumpMonitor {
	return &PumpMonitor{
		rpcWSS:     rpcWSS,
		watchlist:  watchlist,
		dataChan:   make(chan []byte, 10000), // Буфер предотвращает потерю сообщений при всплесках
		numWorkers: numWorkers,
	}
}

// Start запускает воркеров и цикл автоматического переподключения
func (pm *PumpMonitor) Start(ctx context.Context) {
	var wg sync.WaitGroup

	// 1. Инициализация пула параллельных воркеров
	for i := 1; i <= pm.numWorkers; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			pm.worker(ctx, id)
		}(i)
	}

	// 2. Бесконечный цикл переподключения с Auto-Reconnect
	for {
		select {
		case <-ctx.Done():
			log.Println("[MONITOR] Shutting down connection loop...")
			close(pm.dataChan)
			wg.Wait()
			return
		default:
		}

		err := pm.runConnection(ctx)
		if err != nil {
			if ctx.Err() != nil {
				log.Println("[MONITOR] Listener closed gracefully.")
			} else {
				log.Printf("[RECONNECT] Connection dropped: %v. Retrying in 5 seconds...", err)
			}
		}

		select {
		case <-ctx.Done():
			log.Println("[MONITOR] Shutting down connection loop...")
			close(pm.dataChan)
			wg.Wait()
			return
		case <-time.After(5 * time.Second):
			// Ожидание перед повторным подключением
		}
	}
}

func (pm *PumpMonitor) runConnection(ctx context.Context) error {
	dialer := websocket.DefaultDialer
	conn, _, err := dialer.DialContext(ctx, pm.rpcWSS, nil)
	if err != nil {
		return fmt.Errorf("dial: %w", err)
	}
	defer conn.Close()

	// Спецификация JSON-RPC полезной нагрузки
	subPayload := map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "programSubscribe",
		"params": []any{
			"6EF8rrecthAB5PyZasgjejaNReuS8fvv65TcG7eH6bKw", // Pump.fun ID из требований
			map[string]any{
				"encoding":   "jsonParsed",
				"commitment": "confirmed",
			},
		},
	}

	if err := conn.WriteJSON(subPayload); err != nil {
		return fmt.Errorf("write subscription payload: %w", err)
	}
	log.Printf("[CONN] Connected & sent programSubscribe to %s", pm.rpcWSS)

	connCtx, cancelConn := context.WithCancel(ctx)
	defer cancelConn()

	// Мониторинг отмены внешнего контекста для разблокировки чтения из сокета
	go func() {
		<-connCtx.Done()
		conn.Close()
	}()

	errChan := make(chan error, 1)

	// Читающий поток (Producer)
	go func() {
		defer close(errChan)
		for {
			_, msg, err := conn.ReadMessage()
			if err != nil {
				errChan <- err
				return
			}

			select {
			case pm.dataChan <- msg:
			case <-connCtx.Done():
				return
			}
		}
	}()

	select {
	case err := <-errChan:
		if err != nil {
			return fmt.Errorf("socket read error: %w", err)
		}
	case <-ctx.Done():
		return ctx.Err()
	}

	return nil
}

func (pm *PumpMonitor) worker(ctx context.Context, workerID int) {
	log.Printf("[WORKER-%d] Worker initialized", workerID)
	for {
		select {
		case msg, ok := <-pm.dataChan:
			if !ok {
				log.Printf("[WORKER-%d] Data channel closed, exiting...", workerID)
				return
			}
			pm.processRawPayload(msg)
		case <-ctx.Done():
			log.Printf("[WORKER-%d] Context cancelled, exiting...", workerID)
			return
		}
	}
}

func (pm *PumpMonitor) processRawPayload(msg []byte) {
	// Игнорируем регистрацию подписки
	var subResp SubscriptionResponse
	if err := json.Unmarshal(msg, &subResp); err == nil && subResp.Result != 0 {
		log.Printf("[SYSTEM] Active Subscription confirmed. ID: %d", subResp.Result)
		return
	}

	var notification SolanaNotification
	if err := json.Unmarshal(msg, &notification); err != nil {
		return
	}

	if notification.Method == "" {
		return
	}

	logs := notification.Params.Result.Value.Logs
	if len(logs) == 0 {
		return
	}

	isBuy := false
	isSell := false
	for _, l := range logs {
		if strings.Contains(l, "Instruction: Buy") {
			isBuy = true
		} else if strings.Contains(l, "Instruction: Sell") {
			isSell = true
		}
	}

	if !isBuy && !isSell {
		return
	}

	event, err := parser.ParseSwapEvent(logs)
	if err != nil {
		// Ошибка декодирования (неподходящий тип транзакции)
		return
	}

	// Фильтрация событий через watchlist (O(1) чтение под RWMutex)
	if pm.watchlist.Contains(event.WalletAddress) {
		direction := "SELL"
		if event.IsBuy {
			direction = "BUY"
		}
		solFloat := float64(event.SolAmount) / 1e9
		log.Printf("[ALERT] Watched Wallet [%s] executed a [%s] of token [%s] for [%.6f] SOL",
			event.WalletAddress, direction, event.TokenMint, solFloat)
	}
}

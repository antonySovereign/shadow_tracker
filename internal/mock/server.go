package mock

import (
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/antonysovereign/shadow_tracker/internal/monitor"
	"github.com/antonysovereign/shadow_tracker/pkg/base58"
	"github.com/gorilla/websocket"
)

// --- Локальный Mock WebSocket-сервер для тестирования без Solana RPC ---

func createMockPumpFunTradeData(mint, user string, solAmount uint64, isBuy bool) string {
	userBytes := base58.DecodeBase58To32Bytes(user)
	mintBytes := base58.DecodeBase58To32Bytes(mint)

	data := make([]byte, 113)
	// Anchor Discriminator
	copy(data[0:8], []byte{0xde, 0xad, 0xbe, 0xef, 0xca, 0xfe, 0xba, 0xbe})
	copy(data[8:40], mintBytes)
	binary.LittleEndian.PutUint64(data[40:48], solAmount)
	binary.LittleEndian.PutUint64(data[48:56], 5000000) // tokenAmount
	if isBuy {
		data[56] = 1
	} else {
		data[56] = 0
	}
	copy(data[57:89], userBytes)
	binary.LittleEndian.PutUint64(data[89:97], uint64(time.Now().Unix()))

	return "Program data: " + base64.StdEncoding.EncodeToString(data)
}

func RunMockWebSocketServer(addr string) {
	upgrader := websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool { return true },
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			log.Printf("[MOCK] Upgrade error: %v", err)
			return
		}
		defer conn.Close()

		log.Println("[MOCK] Client connected.")

		// Чтение payload подписки
		_, msg, err := conn.ReadMessage()
		if err != nil {
			return
		}
		log.Printf("[MOCK] Recieved request: %s", string(msg))

		// Подтверждение
		_ = conn.WriteJSON(monitor.SubscriptionResponse{JSONRPC: "2.0", Result: 101, ID: 1})

		mockWallets := []string{
			"3gWRbRyVBMgQ7sRxFe1NaypvYHaJmqg9YZh7SuentTRa", // В Watchlist
			"CebN5WGQ4jvEPvsVU4EoHEpgzq1VV7AbicfhtW4xC9iM", // В Watchlist
			"E8RzYn2f77sAgzR8fvv65TcG7eH6bKw4h7H6bKwZaKew", // Отсутствует в Watchlist
		}

		ticker := time.NewTicker(1 * time.Second)
		defer ticker.Stop()

		var counter uint64
		for range ticker.C {
			wallet := mockWallets[time.Now().UnixNano()%int64(len(mockWallets))]
			mint := "HeLp1A2b3C4d5E6f7G8h9i0j1k2l3m4n5o6p7q8r9s0t"
			solAmount := uint64(1000000000 + (time.Now().UnixNano() % 4000000000)) // 1.0 - 5.0 SOL
			isBuy := (time.Now().UnixNano() % 2) == 0

			instText := "Instruction: Sell"
			if isBuy {
				instText = "Instruction: Buy"
			}

			programDataLog := createMockPumpFunTradeData(mint, wallet, solAmount, isBuy)

			notification := map[string]any{
				"jsonrpc": "2.0",
				"method":  "logsNotification",
				"params": map[string]any{
					"subscription": 101,
					"result": map[string]any{
						"context": map[string]any{"slot": 250000000 + counter},
						"value": map[string]any{
							"signature": fmt.Sprintf("MockSignature%d", counter),
							"err":       nil,
							"logs": []string{
								"Program 6EF8rrecthAB5PyZasgjejaNReuS8fvv65TcG7eH6bKw invoke [1]",
								"Program log: " + instText,
								programDataLog,
								"Program 6EF8rrecthAB5PyZasgjejaNReuS8fvv65TcG7eH6bKw success",
							},
						},
					},
				},
			}

			if err := conn.WriteJSON(notification); err != nil {
				log.Printf("[MOCK] Write error (connection lost): %v", err)
				return
			}
			counter++
		}
	})

	_ = http.ListenAndServe(addr, nil)
}

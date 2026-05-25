package main // Обязательно main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/antonysovereign/shadow_tracker/internal/mock"
	"github.com/antonysovereign/shadow_tracker/internal/monitor"
	"github.com/antonysovereign/shadow_tracker/internal/processor"
)

func main() {
	mockFlag := flag.Bool("mock", true, "Use local mock WebSocket server instead of real Solana RPC")
	urlFlag := flag.String("url", "wss://api.mainnet-beta.solana.com", "Solana RPC WSS URL")
	flag.Parse()

	watchedWallets := []string{
		"3gWRbRyVBMgQ7sRxFe1NaypvYHaJmqg9YZh7SuentTRa",
		"CebN5WGQ4jvEPvsVU4EoHEpgzq1VV7AbicfhtW4xC9iM",
		"7gZufwwAo17y5kg8FMyJy2phgpvv9RSdzWtdXiWHjFr8",
	}
	watchlist := processor.NewWatchlist(watchedWallets)

	wssURL := *urlFlag
	if *mockFlag {
		const mockAddr = "127.0.0.1:8989"
		go mock.RunMockWebSocketServer(mockAddr)
		wssURL = "ws://" + mockAddr
		time.Sleep(100 * time.Millisecond)
		log.Println("[SYSTEM] Running in local MOCK mode. Generating matching events...")
	}

	log.Printf("[SYSTEM] Watchlist initialized with %d targets.", len(watchedWallets))

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigChan
		log.Println("[SYSTEM] OS signal received. Cleaning resources...")
		cancel()
	}()

	m := monitor.NewPumpMonitor(wssURL, watchlist, 5)

	m.Start(ctx)
	log.Println("[SYSTEM] Process exited.")
}

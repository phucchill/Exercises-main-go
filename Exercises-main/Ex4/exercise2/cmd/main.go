package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"ex4/exercise2/internal/rawg"
)

type pageResult struct {
	Page  int
	Games []rawg.Game
}

func main() {
	apiKey := os.Getenv("RAWG_API_KEY")
	if apiKey == "" {
		fmt.Println("Thiếu RAWG_API_KEY. Ví dụ: $env:RAWG_API_KEY=\"your_key\"")
		return
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	resultsCh := make(chan pageResult, 3)
	errCh := make(chan error, 3)
	signalCh := make(chan os.Signal, 1)
	signal.Notify(signalCh, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(signalCh)

	client := rawg.Client{
		BaseURL:    "https://api.rawg.io/api/games",
		APIKey:     apiKey,
		HTTPClient: &http.Client{Timeout: 10 * time.Second},
	}

	totalPages := 3
	for p := 1; p <= totalPages; p++ {
		page := p
		go func() {
			games, err := client.FetchGames(ctx, page, 10)
			if err != nil {
				errCh <- err
				return
			}
			resultsCh <- pageResult{Page: page, Games: games}
		}()
	}

	received := 0
	for {
		select {
		case sig := <-signalCh:
			fmt.Printf("Nhận signal: %v, dừng chương trình.\n", sig)
			cancel()
			return
		case err := <-errCh:
			fmt.Println("Lỗi khi fetch:", err)
			cancel()
			return
		case result := <-resultsCh:
			fmt.Printf("Page %d: nhận %d game(s)\n", result.Page, len(result.Games))
			for _, g := range result.Games {
				fmt.Printf("- %d: %s\n", g.ID, g.Name)
			}
			received++
			if received == totalPages {
				fmt.Println("Hoàn tất fetch tất cả pages.")
				return
			}
		case <-ctx.Done():
			fmt.Println("Context đã bị hủy.")
			return
		}
	}
}

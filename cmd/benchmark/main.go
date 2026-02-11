package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"
	"nextrade-engine/internal/domain"
)

func main() {
	const totalOrders = 10000 // Teste inicial com 10k (pode subir para 100k)
	const concurrentUsers = 100 // Simula 100 pessoas clicando ao mesmo tempo
	
	url := "http://localhost:8080/trade"
	var wg sync.WaitGroup
	ordersPerUser := totalOrders / concurrentUsers

	fmt.Printf("🔥 Iniciando ataque de estresse: %d ordens totais...\n", totalOrders)
	start := time.Now()

	for i := 0; i < concurrentUsers; i++ {
		wg.Add(1)
		go func(userID int) {
			defer wg.Done()
			client := &http.Client{}

			for j := 0; j < ordersPerUser; j++ {
				order := domain.Trade{
					UserID: userID + 100, // IDs de 100 a 200
					Asset:  "BTC",
					Quote:  "USDT",
					Amount: 0.01,
					Price:  50000.0,
					Type:   "BUY",
				}

				payload, _ := json.Marshal(order)
				req, _ := http.NewRequest("POST", url, bytes.NewBuffer(payload))
				req.Header.Set("Content-Type", "application/json")

				resp, err := client.Do(req)
				if err != nil {
					continue
				}
				resp.Body.Close()
			}
		}(i)
	}

	wg.Wait()
	duration := time.Since(start)

	fmt.Println("\n--- 📊 RELATÓRIO DE PERFORMANCE ---")
	fmt.Printf("Tempo Total: %v\n", duration)
	fmt.Printf("Ordens por Segundo (TPS): %.2f\n", float64(totalOrders)/duration.Seconds())
	fmt.Println("-----------------------------------")
}
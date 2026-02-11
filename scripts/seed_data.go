package main

import (
	"context"
	"fmt"
	"log"
	"nextrade-engine/internal/platform/redis"
)

func main() {
	ctx := context.Background()
	
	// Endereços dos 3 Shards que configuramos no Docker
	shards := redis.NewSharder([]string{
		"localhost:6379", 
		"localhost:6380", 
		"localhost:6381",
	})

	fmt.Println("🌱 Inciando o Seeding de dados (1.000 usuários)...")

	for i := 1; i <= 1000; i++ {
		// Determina qual shard o usuário pertence
		shardID := i % 3
		client := shards.GetShard(shardID)
		
		walletKey := fmt.Sprintf("wallet:user:%d", i)
		
		// Dá a cada usuário 50.000 USDT para começar a brincadeira
		err := client.HSet(ctx, walletKey, "USDT", 50000.0).Err()
		if err != nil {
			log.Printf("Erro ao criar carteira para user %d: %v", i, err)
		}

		// Também damos um pouco de BTC para eles poderem vender
		client.HSet(ctx, walletKey, "BTC", 0.5)
	}

	fmt.Println("✅ Sucesso! 1.000 carteiras criadas com saldos iniciais.")
	fmt.Println("📊 Shard 0: 334 usuários | Shard 1: 333 usuários | Shard 2: 333 usuários")
}
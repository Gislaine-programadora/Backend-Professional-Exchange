package redis

import (
	"context"
	"fmt"
	"log"

	"github.com/go-redis/redis/v8"
)

// Sharder gerencia um pool de instâncias Redis
type Sharder struct {
	Clients map[int]*redis.Client
}

// NewSharder inicializa as conexões com os múltiplos Shards do Redis
func NewSharder(addresses []string) *Sharder {
	sharder := &Sharder{
		Clients: make(map[int]*redis.Client),
	}

	for i, addr := range addresses {
		client := redis.NewClient(&redis.Options{
			Addr:     addr,
			Password: "", // Adicione senha se necessário
			DB:       0,  // DB padrão
			// Otimização para alta performance
			PoolSize:     100, // Máximo de conexões simultâneas por Shard
			MinIdleConns: 10,
		})

		// Testar conexão
		ctx := context.Background()
		if err := client.Ping(ctx).Err(); err != nil {
			log.Fatalf("❌ Erro ao conectar no Shard Redis %d (%s): %v", i, addr, err)
		}

		sharder.Clients[i] = client
		fmt.Printf("📡 Shard Redis %d conectado em %s\n", i, addr)
	}

	return sharder
}

// GetShard retorna o cliente Redis específico baseado no ID do Shard
func (s *Sharder) GetShard(shardID int) *redis.Client {
	client, ok := s.Clients[shardID]
	if !ok {
		// Fallback para o primeiro shard caso o ID seja inválido
		return s.Clients[0]
	}
	return client
}

// Close fecha todas as conexões (útil para shutdown gracioso)
func (s *Sharder) Close() {
	for _, client := range s.Clients {
		client.Close()
	}
}
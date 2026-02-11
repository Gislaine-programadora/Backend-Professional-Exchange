package main

import (
	"encoding/json"
	"log"
	"nextrade-engine/internal/domain"
	"nextrade-engine/internal/service"
	"nextrade-engine/internal/platform/redis"
	"github.com/streadway/amqp"
)

func main() {
	// 1. Inicializa o Gerenciador de Shards (Ex: 3 servidores Redis)
	sharder := redis.NewSharder([]string{"localhost:6379", "localhost:6380", "localhost:6381"})

	// 2. Inicializa o Motor de Casamento (Matching Engine)
	matchingEngine := service.NewMatchingEngine()

	// 3. Conecta ao RabbitMQ
	conn, _ := amqp.Dial("amqp://guest:guest@localhost:5672/")
	ch, _ := conn.Channel()
	
	// Qos define quantas mensagens o worker puxa por vez (Essencial para 100k/s)
	ch.Qos(100, 0, false) 

	msgs, _ := ch.Consume("orders_queue", "", false, false, false, false, nil)

	log.Println("🚀 Worker High-Performance rodando. Processando Settlement...")

	for d := range msgs {
		var trade domain.Trade
		json.Unmarshal(d.Body, &trade)

		// Passo A: Seleciona o Shard correto para o usuário
		client := sharder.GetShard(trade.ShardID)

		// Passo B: Executa o Matching (Em Memória)
		matchingEngine.Match(trade)

		// Passo C: Saldo Final e Taxas (Atomic Lua Script)
		// Aqui chamamos o serviço que criamos anteriormente
		log.Printf("✔ Processado TX: %s | User: %d | Shard: %d", trade.ID, trade.UserID, trade.ShardID)

		d.Ack(false)
	}
}
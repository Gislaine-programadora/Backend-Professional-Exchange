package main

import (
	"encoding/json"
	"fmt"
	"log"
	"time"

	"nextrade-engine/internal/domain"
	"github.com/gofiber/fiber/v2"
	"github.com/streadway/amqp"
)

var mqChannel *amqp.Channel

func main() {
	// Conexão ultra-rápida com RabbitMQ
	conn, err := amqp.Dial("amqp://guest:guest@localhost:5672/")
	if err != nil {
		log.Fatal("Falha ao conectar no RabbitMQ:", err)
	}
	defer conn.Close()

	mqChannel, _ = conn.Channel()
	// Fila persistente para suportar picos de 100k/s
	mqChannel.QueueDeclare("orders_queue", true, false, false, false, nil)

	app := fiber.New(fiber.Config{
		Prefork:       true, // Usa todos os núcleos da CPU
		BodyLimit:     2 * 1024, // Limita tamanho do JSON para performance
		CaseSensitive: true,
	})

	app.Post("/trade", handleTrade)

	log.Fatal(app.Listen(":8080"))
}

func handleTrade(c *fiber.Ctx) error {
	trade := new(domain.Trade)

	if err := c.BodyParser(trade); err != nil {
		return c.Status(400).SendString("Invalid JSON")
	}

	// Metadados da transação
	trade.ID = fmt.Sprintf("TX-%d", time.Now().UnixNano())
	trade.Timestamp = time.Now()
	// Determinando o Shard baseado no UserID para escalabilidade
	trade.ShardID = trade.UserID % 3 

	payload, _ := json.Marshal(trade)

	// Publicação assíncrona
	err := mqChannel.Publish(
		"", "orders_queue", false, false,
		amqp.Publishing{
			DeliveryMode: amqp.Persistent,
			ContentType:  "application/json",
			Body:         payload,
		})

	if err != nil {
		return c.Status(500).SendString("Queue Error")
	}

	return c.Status(202).JSON(fiber.Map{"order_id": trade.ID, "status": "queued"})
}
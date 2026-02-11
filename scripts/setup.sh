#!/bin/bash

echo "⚙️  Limpando ambiente antigo..."
docker-compose down

echo "🐳 Subindo infraestrutura (Redis Shards & RabbitMQ)..."
docker-compose up -d

echo "⏳ Aguardando serviços ficarem online..."
sleep 10

echo "💰 Populando carteiras de teste..."
go run scripts/seed_data.go

echo "🚀 TUDO PRONTO! Você pode iniciar a API e o Worker agora."
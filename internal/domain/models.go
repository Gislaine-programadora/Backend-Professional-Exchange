package domain

import "time"

// Trade representa a ordem de negociação no sistema
type Trade struct {
	ID        string    `json:"id"`
	UserID    int       `json:"user_id"`
	Asset     string    `json:"asset"`      // Ex: "BTC", "ETH"
	Quote     string    `json:"quote"`      // Moeda de pagamento, Ex: "USDT"
	Amount    float64   `json:"amount"`     // Quantidade a comprar/vender
	Price     float64   `json:"price"`      // Preço unitário
	Fee       float64   `json:"fee"`        // Taxa que a empresa vai ganhar nesta transação
	Type      string    `json:"type"`       // "BUY" ou "SELL"
	ShardID   int       `json:"shard_id"`   // Identificador do servidor Redis onde este usuário reside
	Timestamp time.Time `json:"timestamp"`
}

// UserWallet reflete o estado atual do saldo no Redis
type UserWallet struct {
	UserID  int                `json:"user_id"`
	Balances map[string]float64 `json:"balances"` // Ex: {"USDT": 50000.0, "BTC": 0.5}
}

// SystemRevenue é o modelo para o fechamento de caixa da empresa
type SystemRevenue struct {
	TotalVolume  float64   `json:"total_volume"`  // Volume total transacionado
	TotalFees    float64   `json:"total_fees"`    // Lucro real da empresa (o que vai para o banco)
	TradeCount   int       `json:"trade_count"`   // Quantidade de transações processadas
	LastUpdate   time.Time `json:"last_update"`
}
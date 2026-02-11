package service

import (
	"context"
	"fmt"
	"nextrade-engine/internal/domain"
	"github.com/go-redis/redis/v8"
)

type WalletManager struct {
	// O Manager recebe o cliente Redis já selecionado pelo Sharder
	RedisClient *redis.Client
}

// Script Lua: O Coração Financeiro do Sistema
// KEYS[1]: Carteira do Usuário (Ex: wallet:user:101)
// KEYS[2]: Chave de Receita da Empresa (system:revenue)
// ARGV[1]: Ativo a ser debitado (Ex: USDT)
// ARGV[2]: Ativo a ser creditado (Ex: BTC)
// ARGV[3]: Valor total a debitar do usuário (Preço + Taxa)
// ARGV[4]: Valor líquido a creditar ao usuário (Quantidade comprada)
// ARGV[5]: Valor da Taxa (Fee) para a empresa
var atomicTradeScript = `
local userWallet = KEYS[1]
local sysRevenue = KEYS[2]
local assetDebit = ARGV[1]
local assetCredit = ARGV[2]
local totalDebit = tonumber(ARGV[3])
local amountCredit = tonumber(ARGV[4])
local feeAmount = tonumber(ARGV[5])

-- 1. Verifica se o usuário tem saldo suficiente
local currentBalance = tonumber(redis.call('HGET', userWallet, assetDebit) or "0")

if currentBalance >= totalDebit then
    -- 2. Deduz o valor total do usuário (Preço da Ordem + Taxa)
    redis.call('HINCRBYFLOAT', userWallet, assetDebit, -totalDebit)
    
    -- 3. Credita o ativo comprado na carteira do usuário
    redis.call('HINCRBYFLOAT', userWallet, assetCredit, amountCredit)
    
    -- 4. Move a Taxa (Fee) para o saldo da empresa
    redis.call('HINCRBYFLOAT', sysRevenue, assetDebit, feeAmount)
    
    return 1 -- Sucesso
else
    return 0 -- Saldo Insuficiente
end
`

func (wm *WalletManager) ExecuteSettlement(ctx context.Context, trade domain.Trade) error {
	userKey := fmt.Sprintf("wallet:user:%d", trade.UserID)
	sysRevenueKey := "system:revenue"

	// Calculamos a taxa de 0.1% para a empresa
	fee := (trade.Amount * trade.Price) * 0.001
	totalDebit := (trade.Amount * trade.Price) + fee

	// Executa o script atômico no Redis
	result, err := wm.RedisClient.Eval(ctx, atomicTradeScript, 
		[]string{userKey, sysRevenueKey}, 
		trade.Quote, trade.Asset, totalDebit, trade.Amount, fee).Int()

	if err != nil {
		return fmt.Errorf("erro técnico na execução da transação: %v", err)
	}

	if result == 0 {
		return fmt.Errorf("transação rejeitada: saldo insuficiente para o usuário %d", trade.UserID)
	}

	return nil
}
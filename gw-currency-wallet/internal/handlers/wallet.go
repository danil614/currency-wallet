package handlers

import (
	"gw-currency-wallet/internal/grpc/exchanger"
	"gw-currency-wallet/internal/storages"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

var allowed = map[string]struct{}{"USD": {}, "RUB": {}, "EUR": {}}

func normalizeCur(cur string) (string, bool) {
	cur = strings.ToUpper(cur)
	_, ok := allowed[cur]
	return cur, ok
}

type Wallet struct {
	Store  storages.Storage
	ExgCli *exchanger.Client
}

func getUID(c *gin.Context) int64 { return c.GetInt64("userID") }

// Balance Get user balance
//
// @Summary Get user balance
// @Description Возвращает текущий баланс пользователя по всем валютам
// @Tags wallet
// @Security BearerAuth
// @Produce json
// @Success 200 {object} map[string]any "balance: { USD: float, RUB: float, EUR: float }"
// @Failure 401 {object} map[string]string "error: unauthorized"
// @Router /balance [get]
func (w *Wallet) Balance(c *gin.Context) {
	b, err := w.Store.GetUserBalances(c, getUID(c))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"balance": b})
}

type ExchangeRequest struct {
	From   string  `json:"from_currency" binding:"required"`
	To     string  `json:"to_currency"   binding:"required"`
	Amount float32 `json:"amount"        binding:"required,gt=0"`
}

// Exchange currencies
//
// @Summary Exchange currencies
// @Description Обмен валют по актуальному курсу (используется кэш с коротким TTL)
// @Tags exchange
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param payload body ExchangeRequest true "Exchange request"
// @Success 200 {object} map[string]any "message: Exchange successful, exchanged_amount: number, new_balance: { USD: float, RUB: float, EUR: float }"
// @Failure 400 {object} map[string]string "error: Insufficient funds or invalid currencies"
// @Router /exchange [post]
func (w *Wallet) Exchange(c *gin.Context) {
	var req ExchangeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	from, ok := normalizeCur(req.From)
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Insufficient funds or invalid amount"})
		return
	}
	to, ok := normalizeCur(req.To)
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Insufficient funds or invalid amount"})
		return
	}

	rate, err := w.ExgCli.Rate(c, from, to)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	newBal, err := w.Store.Exchange(c, getUID(c), strings.ToLower(from), strings.ToLower(to), rate, req.Amount)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Insufficient funds or invalid currencies"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message":          "Exchange successful",
		"exchanged_amount": req.Amount * rate,
		"new_balance":      newBal,
	})
}

type DepositRequest struct {
	Amount   float32 `json:"amount"   binding:"required,gt=0"`
	Currency string  `json:"currency" binding:"required"`
}

// Deposit funds
//
// @Summary Deposit funds
// @Description Пополнение счёта; проверяются валюта и положительная сумма
// @Tags wallet
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param payload body DepositRequest true "Deposit request"
// @Success 200 {object} map[string]any "message: Account topped up successfully, new_balance: { USD: float, RUB: float, EUR: float }"
// @Failure 400 {object} map[string]string "error: Invalid amount or currency"
// @Router /wallet/deposit [post]
func (w *Wallet) Deposit(c *gin.Context) {
	var req DepositRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid amount or currency"})
		return
	}
	cur, ok := normalizeCur(req.Currency)
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid amount or currency"})
		return
	}
	if err := w.Store.AddFunds(c, getUID(c), strings.ToLower(cur), req.Amount); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	nb, _ := w.Store.GetUserBalances(c, getUID(c))
	c.JSON(http.StatusOK, gin.H{
		"message":     "Account topped up successfully",
		"new_balance": nb,
	})
}

type WithdrawRequest struct {
	Amount   float32 `json:"amount"   binding:"required,gt=0"`
	Currency string  `json:"currency" binding:"required"`
}

// Withdraw funds
//
// @Summary Withdraw funds
// @Description Вывод средств; проверяются валюта, сумма и достаточность средств
// @Tags wallet
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param payload body WithdrawRequest true "Withdraw request"
// @Success 200 {object} map[string]any "message: Withdrawal successful, new_balance: { USD: float, RUB: float, EUR: float }"
// @Failure 400 {object} map[string]string "error: Insufficient funds or invalid amount"
// @Router /wallet/withdraw [post]
func (w *Wallet) Withdraw(c *gin.Context) {
	var req WithdrawRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Insufficient funds or invalid amount"})
		return
	}
	cur, ok := normalizeCur(req.Currency)
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Insufficient funds or invalid amount"})
		return
	}
	if err := w.Store.Withdraw(c, getUID(c), strings.ToLower(cur), req.Amount); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Insufficient funds or invalid amount"})
		return
	}
	nb, _ := w.Store.GetUserBalances(c, getUID(c))
	c.JSON(http.StatusOK, gin.H{
		"message":     "Withdrawal successful",
		"new_balance": nb,
	})
}

// Rates Get exchange rates
//
// @Summary Get exchange rates
// @Description Получение актуальных курсов валют из внешнего gRPC сервиса
// @Tags exchange
// @Security BearerAuth
// @Produce json
// @Success 200 {object} map[string]any "rates: { USD: float, RUB: float, EUR: float }"
// @Failure 500 {object} map[string]string "error: Failed to retrieve exchange rates"
// @Router /exchange/rates [get]
func (w *Wallet) Rates(c *gin.Context) {
	r, err := w.ExgCli.Rates(c)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve exchange rates"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"rates": r})
}

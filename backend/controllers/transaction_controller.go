package controllers

import (
	"database/sql"
	"encoding/binary"
	"net/http"
	"strconv"

	"bank-backend/config"

	"github.com/gin-gonic/gin"
	tb "github.com/tigerbeetle/tigerbeetle-go"
	"github.com/tigerbeetle/tigerbeetle-go/pkg/types"
)

type TransactionController struct {
	db *sql.DB
	tb tb.Client
}

func NewTransactionController(db *sql.DB, tb tb.Client) *TransactionController {
	return &TransactionController{
		db: db,
		tb: tb,
	}
}

type DepositWithdrawRequest struct {
	Amount float64 `json:"amount" binding:"required,gt=0"`
}

type TransferRequest struct {
	ToEmail string  `json:"to_email" binding:"required,email"`
	Amount  float64 `json:"amount" binding:"required,gt=0"`
}

// GetBalance retrieves the authenticated user's balance from TigerBeetle
// GET /api/account/balance
func (tc *TransactionController) GetBalance(c *gin.Context) {
	userID, _ := c.Get("userID")

	var tbAccountIDStr sql.NullString
	err := tc.db.QueryRow(`SELECT tigerbeetle_account_id FROM users WHERE id = $1`, userID).Scan(&tbAccountIDStr)
	if err != nil || !tbAccountIDStr.Valid {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to resolve ledger account"})
		return
	}

	tbID, err := types.HexStringToUint128(tbAccountIDStr.String)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Invalid ledger account ID format"})
		return
	}

	accounts, err := tc.tb.LookupAccounts([]types.Uint128{tbID})
	if err != nil || len(accounts) == 0 {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ledger account not found"})
		return
	}

	account := accounts[0]
	
	// Balance = credits_posted - debits_posted (since it's a customer account)
	// Actually, depending on whether it's an asset or liability account, 
	// typically user accounts are liabilities for the bank (credit balance).
	// We'll return credits_posted - debits_posted.
	
	// Convert [16]byte (little endian) to uint64 for simple arithmetic
	credits := binary.LittleEndian.Uint64(account.CreditsPosted[:8])
	debits := binary.LittleEndian.Uint64(account.DebitsPosted[:8])
	
	// Ensure we don't underflow
	balance := credits
	if debits > balance {
		balance = 0 
	} else {
		balance -= debits
	}

	c.JSON(http.StatusOK, gin.H{
		"balance":        float64(balance) / 100.0,
		"credits_posted": float64(credits) / 100.0,
		"debits_posted":  float64(debits) / 100.0,
	})
}

// Deposit creates a transfer from Central Bank to User
// POST /api/transactions/deposit
func (tc *TransactionController) Deposit(c *gin.Context) {
	var req DepositWithdrawRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID, _ := c.Get("userID")
	var tbAccountIDStr string
	if err := tc.db.QueryRow(`SELECT tigerbeetle_account_id FROM users WHERE id = $1`, userID).Scan(&tbAccountIDStr); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "User account not found"})
		return
	}

	tbID, _ := types.HexStringToUint128(tbAccountIDStr)
	centralID := types.ToUint128(config.CentralAccountID)

	tbAmount := uint64(req.Amount * 100)

	transfer := types.Transfer{
		ID:              types.ID(),
		DebitAccountID:  centralID, // Debit central (Asset)
		CreditAccountID: tbID,      // Credit user (Liability)
		Amount:          types.ToUint128(tbAmount),
		Ledger:          config.LedgerID,
		Code:            config.CodeDeposit,
	}

	res, err := tc.tb.CreateTransfers([]types.Transfer{transfer})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process deposit"})
		return
	}
	if len(res) > 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Deposit failed", "reason": res[0].Result.String()})
		return
	}

	// Mirror to Postgres
	_, err = tc.db.Exec(`INSERT INTO transactions (user_id, type, amount) VALUES ($1, $2, $3)`, userID, "deposit", req.Amount)
	if err != nil {
		// Just log in a real app, since TB succeeded
	}

	c.JSON(http.StatusOK, gin.H{"message": "Deposit successful", "amount": req.Amount})
}

// Withdraw creates a transfer from User to Central Bank
// POST /api/transactions/withdraw
func (tc *TransactionController) Withdraw(c *gin.Context) {
	var req DepositWithdrawRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID, _ := c.Get("userID")
	var tbAccountIDStr string
	if err := tc.db.QueryRow(`SELECT tigerbeetle_account_id FROM users WHERE id = $1`, userID).Scan(&tbAccountIDStr); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "User account not found"})
		return
	}

	// Anti-Spam Check
	var recentCount int
	err := tc.db.QueryRow(`
		SELECT COUNT(*) FROM transactions 
		WHERE user_id = $1 AND type = 'withdraw' AND amount = $2
		AND created_at >= NOW() - INTERVAL '5 minutes'
	`, userID, -req.Amount).Scan(&recentCount)
	if err == nil && recentCount > 0 {
		c.JSON(http.StatusTooManyRequests, gin.H{"error": "Has retirado este mismo monto recientemente. Por seguridad, intenta de nuevo en 5 minutos."})
		return
	}

	tbID, _ := types.HexStringToUint128(tbAccountIDStr)
	centralID := types.ToUint128(config.CentralAccountID)

	tbAmount := uint64(req.Amount * 100)

	transfer := types.Transfer{
		ID:              types.ID(),
		DebitAccountID:  tbID,      // Debit user
		CreditAccountID: centralID, // Credit central
		Amount:          types.ToUint128(tbAmount),
		Ledger:          config.LedgerID,
		Code:            config.CodeWithdraw,
	}

	res, err := tc.tb.CreateTransfers([]types.Transfer{transfer})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process withdrawal"})
		return
	}
	if len(res) > 0 {
		if res[0].Result == types.TransferExceedsCredits {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Saldo insuficiente"})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": "Withdrawal failed", "reason": res[0].Result.String()})
		return
	}

	// Mirror to Postgres
	_, err = tc.db.Exec(`INSERT INTO transactions (user_id, type, amount) VALUES ($1, $2, $3)`, userID, "withdraw", -req.Amount)
	if err != nil {}

	c.JSON(http.StatusOK, gin.H{"message": "Withdrawal successful", "amount": req.Amount})
}

// Transfer moves funds from authenticated user to another user
// POST /api/transactions/transfer
func (tc *TransactionController) Transfer(c *gin.Context) {
	var req TransferRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	senderID, _ := c.Get("userID")

	// Get sender TB account
	var senderTBStr string
	if err := tc.db.QueryRow(`SELECT tigerbeetle_account_id FROM users WHERE id = $1`, senderID).Scan(&senderTBStr); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Sender account not found"})
		return
	}

	// Get receiver TB account
	var receiverTBStr string
	if err := tc.db.QueryRow(`SELECT tigerbeetle_account_id FROM users WHERE email = $1`, req.ToEmail).Scan(&receiverTBStr); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Recipient not found"})
		return
	}

	if senderTBStr == receiverTBStr {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Cannot transfer to yourself"})
		return
	}

	// Anti-Spam Check
	var recentCount int
	err := tc.db.QueryRow(`
		SELECT COUNT(*) FROM transactions 
		WHERE user_id = $1 AND type = 'transfer' AND amount = $2 AND recipient_email = $3
		AND created_at >= NOW() - INTERVAL '5 minutes'
	`, senderID, -req.Amount, req.ToEmail).Scan(&recentCount)
	if err == nil && recentCount > 0 {
		c.JSON(http.StatusTooManyRequests, gin.H{"error": "Has transferido este mismo monto recientemente. Por seguridad, intenta de nuevo en 5 minutos."})
		return
	}

	senderTBID, _ := types.HexStringToUint128(senderTBStr)
	receiverTBID, _ := types.HexStringToUint128(receiverTBStr)

	tbAmount := uint64(req.Amount * 100)

	transfer := types.Transfer{
		ID:              types.ID(),
		DebitAccountID:  senderTBID,   // Debit sender
		CreditAccountID: receiverTBID, // Credit receiver
		Amount:          types.ToUint128(tbAmount),
		Ledger:          config.LedgerID,
		Code:            config.CodeTransfer,
	}

	res, err := tc.tb.CreateTransfers([]types.Transfer{transfer})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process transfer"})
		return
	}
	if len(res) > 0 {
		if res[0].Result == types.TransferExceedsCredits {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Saldo insuficiente"})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": "Transfer failed", "reason": res[0].Result.String()})
		return
	}

	// Mirror to Postgres for Sender
	tc.db.Exec(`INSERT INTO transactions (user_id, type, amount, recipient_email) VALUES ($1, $2, $3, $4)`, senderID, "transfer", -req.Amount, req.ToEmail)
	
	// Mirror to Postgres for Receiver (lookup receiver id and sender email)
	var receiverID string
	var senderEmail string
	tc.db.QueryRow(`SELECT email FROM users WHERE id = $1`, senderID).Scan(&senderEmail)
	if err := tc.db.QueryRow(`SELECT id FROM users WHERE email = $1`, req.ToEmail).Scan(&receiverID); err == nil {
		tc.db.Exec(`INSERT INTO transactions (user_id, type, amount, recipient_email) VALUES ($1, $2, $3, $4)`, receiverID, "transfer_received", req.Amount, senderEmail)
	}

	c.JSON(http.StatusOK, gin.H{"message": "Transfer successful", "amount": req.Amount, "to": req.ToEmail})
}

// GetHistory retrieves the authenticated user's recent transaction history
// GET /api/account/history
func (tc *TransactionController) GetHistory(c *gin.Context) {
	userID, _ := c.Get("userID")

	pageStr := c.DefaultQuery("page", "1")
	limitStr := c.DefaultQuery("limit", "10")
	page, _ := strconv.Atoi(pageStr)
	limit, _ := strconv.Atoi(limitStr)
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}
	offset := (page - 1) * limit

	var total int
	err := tc.db.QueryRow(`SELECT COUNT(*) FROM transactions WHERE user_id = $1`, userID).Scan(&total)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch history count"})
		return
	}

	rows, err := tc.db.Query(`
		SELECT id, type, amount, status, recipient_email, created_at
		FROM transactions 
		WHERE user_id = $1 
		ORDER BY created_at DESC 
		LIMIT $2 OFFSET $3
	`, userID, limit, offset)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch history"})
		return
	}
	defer rows.Close()

	var history []map[string]interface{}
	for rows.Next() {
		var id, txType, status, createdAt string
		var amount float64
		var recipientEmail sql.NullString

		if err := rows.Scan(&id, &txType, &amount, &status, &recipientEmail, &createdAt); err == nil {
			tx := map[string]interface{}{
				"id":     id,
				"type":   txType,
				"amount": amount,
				"status": status,
				"date":   createdAt,
			}
			if recipientEmail.Valid {
				tx["recipient"] = recipientEmail.String
			}
			history = append(history, tx)
		}
	}

	if history == nil {
		history = []map[string]interface{}{}
	}

	totalPages := (total + limit - 1) / limit
	if totalPages == 0 {
		totalPages = 1
	}

	c.JSON(http.StatusOK, gin.H{
		"history":      history,
		"page":         page,
		"limit":        limit,
		"total_pages":  totalPages,
		"total_items":  total,
	})
}


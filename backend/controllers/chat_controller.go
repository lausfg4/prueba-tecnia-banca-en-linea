package controllers

import (
	"database/sql"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"bank-backend/config"
	"bank-backend/services"
	"bank-backend/utils"

	"github.com/gin-gonic/gin"
	"github.com/go-resty/resty/v2"
	tb "github.com/tigerbeetle/tigerbeetle-go"
	"github.com/tigerbeetle/tigerbeetle-go/pkg/types"
)

type ChatController struct {
	cfg        *config.Config
	db         *sql.DB
	tbClient   tb.Client
	resty      *resty.Client
	mcpService *services.MCPService
}

func NewChatController(cfg *config.Config, db *sql.DB, tbClient tb.Client, mcpService *services.MCPService) *ChatController {
	return &ChatController{
		cfg:        cfg,
		db:         db,
		tbClient:   tbClient,
		resty:      resty.New(),
		mcpService: mcpService,
	}
}

type ChatRequest struct {
	Prompt string `json:"prompt" binding:"required"`
}

type ChatResponse struct {
	Response            string `json:"response"`
	RequiresConfirmation bool   `json:"requires_confirmation,omitempty"`
	TransactionIntentID  string `json:"transaction_intent_id,omitempty"`
}

type TransactionConfirmRequest struct {
	TransactionIntentID string `json:"transaction_intent_id" binding:"required"`
}



// POST /api/chat
func (cc *ChatController) Chat(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User context not found"})
		return
	}

	var req ChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Prepare request to OpenRouter using fallback models
	openRouterReq := map[string]interface{}{
		"models": []string{
			"google/gemma-4-31b-it:free",
			"openai/gpt-oss-20b:free",
			"nvidia/nemotron-3-nano-30b-a3b:free",
		},
		"messages": []map[string]interface{}{
			{
				"role": "system",
				"content": "You are a helpful financial assistant for a banking app. Use the provided tools to help the user check their balance, view history, or prepare transactions. Do not ask for their account ID, you already have their context. When preparing a transaction, tell the user they need to click the Confirm button that will appear on their screen.",
			},
			{
				"role":    "user",
				"content": req.Prompt,
			},
		},
		"tools": cc.mcpService.GetOpenRouterTools(),
		"tool_choice": "auto",
	}

	resp, err := cc.resty.R().
		SetHeader("Authorization", "Bearer "+cc.cfg.OpenRouterAPIKey).
		SetHeader("Content-Type", "application/json").
		SetBody(openRouterReq).
		Post("https://openrouter.ai/api/v1/chat/completions")

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to connect to LLM"})
		return
	}

	var orResponse map[string]interface{}
	if err := json.Unmarshal(resp.Body(), &orResponse); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to parse LLM response"})
		return
	}

	choices, ok := orResponse["choices"].([]interface{})
	if !ok || len(choices) == 0 {
		errMsg := "No response from LLM"
		if orErr, hasErr := orResponse["error"]; hasErr {
			b, _ := json.Marshal(orErr)
			errMsg = "LLM Error: " + string(b)
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": errMsg})
		return
	}

	choice := choices[0].(map[string]interface{})
	message := choice["message"].(map[string]interface{})

	// Check if the LLM called a tool
	if toolCalls, ok := message["tool_calls"].([]interface{}); ok && len(toolCalls) > 0 {
		toolCall, ok := toolCalls[0].(map[string]interface{})
		if !ok {
			c.JSON(http.StatusOK, ChatResponse{Response: "Error: Invalid tool call format from AI."})
			return
		}
		function, ok := toolCall["function"].(map[string]interface{})
		if !ok {
			c.JSON(http.StatusOK, ChatResponse{Response: "Error: Invalid function format from AI."})
			return
		}
		toolName, _ := function["name"].(string)

		var args map[string]interface{}
		if argumentsStr, ok := function["arguments"].(string); ok {
			json.Unmarshal([]byte(argumentsStr), &args)
		} else if argumentsMap, ok := function["arguments"].(map[string]interface{}); ok {
			args = argumentsMap
		}
		if args == nil {
			args = make(map[string]interface{})
		}

		result, err := cc.mcpService.CallTool(c.Request.Context(), toolName, args, userID.(string))
		if err != nil {
			c.JSON(http.StatusOK, ChatResponse{Response: fmt.Sprintf("Error executing tool: %v", err)})
			return
		}
		
		// If the result is a JSON object with action "require_confirmation", handle it separately
		if strings.Contains(result, "\"require_confirmation\"") {
			var confirmPayload map[string]interface{}
			if json.Unmarshal([]byte(result), &confirmPayload) == nil {
				txType := confirmPayload["type"].(string)
				amount := confirmPayload["amount"].(float64)
				intentToken := confirmPayload["transaction_intent_id"].(string)
				
				msg := fmt.Sprintf("I have prepared a %s for $%.2f. Please confirm below.", txType, amount)
				if targetEmail, ok := confirmPayload["target_email"].(string); ok && targetEmail != "" {
					msg = fmt.Sprintf("I have prepared a transfer of $%.2f to %s. Please confirm below.", amount, targetEmail)
				}
				
				c.JSON(http.StatusOK, ChatResponse{
					Response:             msg,
					RequiresConfirmation: true,
					TransactionIntentID:  intentToken,
				})
				return
			}
		}

		c.JSON(http.StatusOK, ChatResponse{Response: result})
		return
	}

	// Normal text response
	content, _ := message["content"].(string)
	c.JSON(http.StatusOK, ChatResponse{Response: content})
}

// POST /api/chat/confirm
func (cc *ChatController) ConfirmTransaction(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User context not found"})
		return
	}

	var req TransactionConfirmRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Decode the intent JWT
	claims, err := utils.ValidateToken(req.TransactionIntentID, cc.cfg.JWTSecret)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid or expired transaction intent"})
		return
	}

	// Verify intent belongs to this user
	if claims.UserID != userID.(string) {
		c.JSON(http.StatusForbidden, gin.H{"error": "You can only confirm your own transactions"})
		return
	}

	// Parse payload
	parts := strings.Split(claims.Email, "|") // We stored the payload in the Email field of the JWT to reuse utils.GenerateToken
	if len(parts) != 3 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Corrupted intent payload"})
		return
	}

	txType := parts[0]
	amount, _ := strconv.ParseFloat(parts[1], 64)
	targetEmail := parts[2]

	// Execute transaction
	// Anti-Spam Check for Chat
	var recentCount int
	var qErr error
	if txType == "transfer" {
		qErr = cc.db.QueryRow(`
			SELECT COUNT(*) FROM transactions 
			WHERE user_id = $1 AND type = 'transfer' AND amount = $2 AND recipient_email = $3
			AND created_at >= NOW() - INTERVAL '5 minutes'
		`, userID, -amount, targetEmail).Scan(&recentCount)
	} else if txType == "withdraw" {
		qErr = cc.db.QueryRow(`
			SELECT COUNT(*) FROM transactions 
			WHERE user_id = $1 AND type = 'withdraw' AND amount = $2
			AND created_at >= NOW() - INTERVAL '5 minutes'
		`, userID, -amount).Scan(&recentCount)
	}
	if qErr == nil && recentCount > 0 {
		c.JSON(http.StatusTooManyRequests, gin.H{"error": "Has realizado esta misma operación recientemente. Por seguridad, intenta de nuevo en 5 minutos."})
		return
	}

	var tbAccountID sql.NullString
	err = cc.db.QueryRow(`SELECT tigerbeetle_account_id FROM users WHERE id = $1`, userID).Scan(&tbAccountID)
	if err != nil || !tbAccountID.Valid {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "User does not have a ledger account"})
		return
	}
	senderTBID, _ := types.HexStringToUint128(tbAccountID.String)

	tbAmount := uint64(amount * 100)

	var transfer types.Transfer

	if txType == "deposit" {
		transfer = types.Transfer{
			ID:              types.ID(),
			DebitAccountID:  types.ID(), // We use Central Account ID = 1 below
			CreditAccountID: senderTBID,
			Amount:          types.ToUint128(tbAmount),
			Ledger:          1, // config.LedgerID isn't accessible if not exported, assume 1
			Code:            1, // Deposit
		}
		centralAccount, _ := types.HexStringToUint128("1")
		transfer.DebitAccountID = centralAccount
	} else if txType == "withdraw" {
		transfer = types.Transfer{
			ID:              types.ID(),
			DebitAccountID:  senderTBID,
			CreditAccountID: types.ID(), // Central Account ID = 1
			Amount:          types.ToUint128(tbAmount),
			Ledger:          1, // assume 1
			Code:            2, // Withdraw
		}
		centralAccount, _ := types.HexStringToUint128("1")
		transfer.CreditAccountID = centralAccount
	} else if txType == "transfer" {
		var targetTBID sql.NullString
		err = cc.db.QueryRow(`SELECT tigerbeetle_account_id FROM users WHERE email = $1`, targetEmail).Scan(&targetTBID)
		if err != nil || !targetTBID.Valid {
			c.JSON(http.StatusNotFound, gin.H{"error": "Recipient ledger account not found"})
			return
		}
		recipientTBID, _ := types.HexStringToUint128(targetTBID.String)
		transfer = types.Transfer{
			ID:              types.ID(),
			DebitAccountID:  senderTBID,
			CreditAccountID: recipientTBID,
			Amount:          types.ToUint128(tbAmount),
			Ledger:          1, // assume 1
			Code:            3, // Transfer
		}
	}

	res, err := cc.tbClient.CreateTransfers([]types.Transfer{transfer})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ledger communication failed"})
		return
	}

	if len(res) > 0 {
		if res[0].Result == types.TransferExceedsCredits {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Insufficient funds"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Ledger rejected transaction: %v", res[0].Result)})
		return
	}

	// Mirror to Postgres
	if txType == "deposit" {
		cc.db.Exec(`INSERT INTO transactions (user_id, type, amount) VALUES ($1, $2, $3)`, userID, txType, amount)
	} else if txType == "withdraw" {
		cc.db.Exec(`INSERT INTO transactions (user_id, type, amount) VALUES ($1, $2, $3)`, userID, txType, -amount)
	} else if txType == "transfer" {
		cc.db.Exec(`INSERT INTO transactions (user_id, type, amount, recipient_email) VALUES ($1, $2, $3, $4)`, userID, txType, -amount, targetEmail)
		var receiverID string
		var senderEmail string
		cc.db.QueryRow(`SELECT email FROM users WHERE id = $1`, userID).Scan(&senderEmail)
		if err := cc.db.QueryRow(`SELECT id FROM users WHERE email = $1`, targetEmail).Scan(&receiverID); err == nil {
			cc.db.Exec(`INSERT INTO transactions (user_id, type, amount, recipient_email) VALUES ($1, $2, $3, $4)`, receiverID, "transfer_received", amount, senderEmail)
		}
	}

	c.JSON(http.StatusOK, gin.H{"message": "Transaction executed successfully!"})
}

// Helper to get balance
func (cc *ChatController) getBalance(userID string) (uint64, error) {
	var tbAccountID sql.NullString
	err := cc.db.QueryRow(`SELECT tigerbeetle_account_id FROM users WHERE id = $1`, userID).Scan(&tbAccountID)
	if err != nil || !tbAccountID.Valid {
		return 0, fmt.Errorf("user does not have a ledger account")
	}

	tbID, err := types.HexStringToUint128(tbAccountID.String)
	if err != nil {
		return 0, err
	}

	accounts, err := cc.tbClient.LookupAccounts([]types.Uint128{tbID})
	if err != nil || len(accounts) == 0 {
		return 0, fmt.Errorf("ledger account not found")
	}
	
	credits := binary.LittleEndian.Uint64(accounts[0].CreditsPosted[:8])
	debits := binary.LittleEndian.Uint64(accounts[0].DebitsPosted[:8])
	
	balance := credits
	if debits < balance {
		balance -= debits
	} else {
		balance = 0
	}

	return balance, nil
}

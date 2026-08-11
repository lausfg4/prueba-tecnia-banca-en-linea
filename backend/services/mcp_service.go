package services

import (
	"context"
	"database/sql"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"strconv"

	"bank-backend/config"
	"bank-backend/utils"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	tb "github.com/tigerbeetle/tigerbeetle-go"
	"github.com/tigerbeetle/tigerbeetle-go/pkg/types"
)

type ToolInputSchema struct {
	Type       string                 `json:"type"`
	Properties map[string]interface{} `json:"properties"`
	Required   []string               `json:"required,omitempty"`
}

type MCPService struct {
	Server *mcp.Server
	cfg    *config.Config
	db     *sql.DB
	tb     tb.Client
	
	// Store tools for easy OpenRouter conversion
	registeredTools []mcp.Tool
}

func NewMCPService(cfg *config.Config, db *sql.DB, tbClient tb.Client) *MCPService {
	s := mcp.NewServer(&mcp.Implementation{
		Name:    "banking-mcp-server",
		Version: "1.0.0",
	}, nil)

	svc := &MCPService{
		Server: s,
		cfg:    cfg,
		db:     db,
		tb:     tbClient,
	}
	svc.registerTools()

	return svc
}

func (s *MCPService) registerTools() {
	getBalanceTool := mcp.Tool{
		Name:        "get_balance",
		Description: "Check the current account balance of the authenticated user.",
		InputSchema: ToolInputSchema{
			Type:       "object",
			Properties: map[string]interface{}{},
		},
	}
	
	getHistoryTool := mcp.Tool{
		Name:        "get_history",
		Description: "Check the recent transaction history of the authenticated user.",
		InputSchema: ToolInputSchema{
			Type:       "object",
			Properties: map[string]interface{}{},
		},
	}
	
	prepareTxTool := mcp.Tool{
		Name:        "prepare_transaction",
		Description: "Prepare a financial transaction (deposit, withdraw, or transfer). It returns a transaction_intent_id that MUST be confirmed by the user before execution.",
		InputSchema: ToolInputSchema{
			Type: "object",
			Properties: map[string]interface{}{
				"type": map[string]interface{}{
					"type":        "string",
					"description": "Type of transaction: 'deposit', 'withdraw', or 'transfer'",
					"enum":        []string{"deposit", "withdraw", "transfer"},
				},
				"amount": map[string]interface{}{
					"type":        "number",
					"description": "The amount of money to transact. Must be positive.",
				},
				"target_email": map[string]interface{}{
					"type":        "string",
					"description": "The email of the recipient (ONLY required if type is 'transfer')",
				},
			},
			Required: []string{"type", "amount"},
		},
	}

	mcp.AddTool(s.Server, &getBalanceTool, s.handleGetBalance)
	mcp.AddTool(s.Server, &getHistoryTool, s.handleGetHistory)
	mcp.AddTool(s.Server, &prepareTxTool, s.handlePrepareTransaction)
	
	s.registeredTools = []mcp.Tool{getBalanceTool, getHistoryTool, prepareTxTool}
}

func (s *MCPService) GetOpenRouterTools() []map[string]interface{} {
	var tools []map[string]interface{}
	for _, t := range s.registeredTools {
		tools = append(tools, map[string]interface{}{
			"type": "function",
			"function": map[string]interface{}{
				"name":        t.Name,
				"description": t.Description,
				"parameters":  t.InputSchema,
			},
		})
	}
	return tools
}

// Manually route tool calls (acting as the MCP framework bridge)
func (s *MCPService) CallTool(ctx context.Context, name string, args map[string]interface{}, userID string) (string, error) {
	// Inject userID into args so handlers can access it
	args["_user_id"] = userID
	
	var result *mcp.CallToolResult
	var err error
	
	switch name {
	case "get_balance":
		result, _, err = s.handleGetBalance(ctx, nil, args)
	case "get_history":
		result, _, err = s.handleGetHistory(ctx, nil, args)
	case "prepare_transaction":
		result, _, err = s.handlePrepareTransaction(ctx, nil, args)
	default:
		return "", fmt.Errorf("unknown tool: %s", name)
	}
	
	if err != nil {
		return "", err
	}
	
	if len(result.Content) > 0 {
		if textContent, ok := result.Content[0].(*mcp.TextContent); ok {
			return textContent.Text, nil
		}
	}
	return "Tool executed successfully but returned no text content.", nil
}

func (s *MCPService) handleGetBalance(ctx context.Context, request *mcp.CallToolRequest, input map[string]interface{}) (*mcp.CallToolResult, any, error) {
	userID := input["_user_id"].(string)
	
	var tbAccountIDStr string
	if err := s.db.QueryRow(`SELECT tigerbeetle_account_id FROM users WHERE id = $1`, userID).Scan(&tbAccountIDStr); err != nil {
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: "Error: User account not found."}}}, nil, nil
	}

	tbID, err := types.HexStringToUint128(tbAccountIDStr)
	if err != nil {
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: "Error: Invalid account ID."}}}, nil, nil
	}

	accounts, err := s.tb.LookupAccounts([]types.Uint128{tbID})
	if err != nil || len(accounts) == 0 {
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: "Error: Failed to fetch balance."}}}, nil, nil
	}

	account := accounts[0]
	credits := binary.LittleEndian.Uint64(account.CreditsPosted[:8])
	debits := binary.LittleEndian.Uint64(account.DebitsPosted[:8])
	
	balance := credits
	if debits > balance {
		balance = 0
	} else {
		balance -= debits
	}

	resText := fmt.Sprintf("Your current balance is $%.2f", float64(balance)/100.0)
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: resText}}}, nil, nil
}

func (s *MCPService) handleGetHistory(ctx context.Context, request *mcp.CallToolRequest, input map[string]interface{}) (*mcp.CallToolResult, any, error) {
	userID := input["_user_id"].(string)
	
	rows, err := s.db.Query(`
		SELECT id, type, amount, recipient_email, created_at 
		FROM transactions 
		WHERE user_id = $1 
		ORDER BY created_at DESC LIMIT 10
	`, userID)
	if err != nil {
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: "Error: Could not retrieve history."}}}, nil, nil
	}
	defer rows.Close()

	var txs []map[string]interface{}
	for rows.Next() {
		var id, txType, createdAt string
		var amount float64
		var recEmail sql.NullString
		rows.Scan(&id, &txType, &amount, &recEmail, &createdAt)
		
		tx := map[string]interface{}{
			"id": id,
			"type": txType,
			"amount": amount,
			"created_at": createdAt,
		}
		if recEmail.Valid {
			tx["recipient_email"] = recEmail.String
		}
		txs = append(txs, tx)
	}

	b, _ := json.Marshal(txs)
	resText := fmt.Sprintf("Your recent transaction history: %s", string(b))
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: resText}}}, nil, nil
}

func (s *MCPService) handlePrepareTransaction(ctx context.Context, request *mcp.CallToolRequest, input map[string]interface{}) (*mcp.CallToolResult, any, error) {
	userID := input["_user_id"].(string)
	txType, _ := input["type"].(string)
	
	var amount float64
	switch v := input["amount"].(type) {
	case float64:
		amount = v
	case int:
		amount = float64(v)
	case string:
		parsed, err := strconv.ParseFloat(v, 64)
		if err == nil {
			amount = parsed
		}
	}
	var targetEmail string
	if email, ok := input["target_email"].(string); ok {
		targetEmail = email
	}

	if amount <= 0 {
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: "Amount must be positive."}}}, nil, nil
	}

	if txType == "transfer" {
		if targetEmail == "" {
			return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: "Please specify the email of the person you want to transfer to."}}}, nil, nil
		}
		var targetExists bool
		err := s.db.QueryRow(`SELECT EXISTS(SELECT 1 FROM users WHERE email = $1)`, targetEmail).Scan(&targetExists)
		if err != nil || !targetExists {
			return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: "The recipient email does not exist in our system."}}}, nil, nil
		}
	}

	intentToken, err := utils.GenerateToken(userID, txType+"|"+fmt.Sprintf("%f", amount)+"|"+targetEmail, s.cfg.JWTSecret)
	if err != nil {
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: "Error: Failed to generate transaction intent."}}}, nil, nil
	}

	b, _ := json.Marshal(map[string]interface{}{
		"action":                "require_confirmation",
		"transaction_intent_id": intentToken,
		"type":                  txType,
		"amount":                amount,
		"target_email":          targetEmail,
	})
	
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: string(b)}}}, nil, nil
}

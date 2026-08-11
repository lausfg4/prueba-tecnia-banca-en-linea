package controllers

import (
	"database/sql"
	"fmt"
	"net/http"
	"strings"

	"bank-backend/config"
	"bank-backend/models"
	"bank-backend/utils"

	"github.com/gin-gonic/gin"
	tb "github.com/tigerbeetle/tigerbeetle-go"
	"github.com/tigerbeetle/tigerbeetle-go/pkg/types"
	"golang.org/x/crypto/bcrypt"
)

type AuthController struct {
	cfg *config.Config
	db  *sql.DB
	tb  tb.Client
}

func NewAuthController(cfg *config.Config, db *sql.DB, tb tb.Client) *AuthController {
	return &AuthController{
		cfg: cfg,
		db:  db,
		tb:  tb,
	}
}

// Register handles user registration with bcrypt password hashing
// POST /api/auth/register
func (ac *AuthController) Register(c *gin.Context) {
	var req models.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	req.FullName = strings.TrimSpace(req.FullName)

	// Hash password securely with bcrypt
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash password"})
		return
	}

	var user models.User
	var tbAccountID sql.NullString

	query := `
		INSERT INTO users (full_name, email, password_hash)
		VALUES ($1, $2, $3)
		RETURNING id, full_name, email, tigerbeetle_account_id, created_at, updated_at
	`

	err = ac.db.QueryRow(query, req.FullName, req.Email, string(hashedPassword)).Scan(
		&user.ID,
		&user.FullName,
		&user.Email,
		&tbAccountID,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err != nil {
		if strings.Contains(err.Error(), "duplicate key value") || strings.Contains(err.Error(), "users_email_key") {
			c.JSON(http.StatusConflict, gin.H{"error": "Email is already registered"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user: " + err.Error()})
		return
	}

	// 2. Generate TigerBeetle Account ID (uint128 UUIDv4 equivalent)
	tbID := types.ID()

	// 3. Create Account in TigerBeetle
	tbAccount := types.Account{
		ID:     tbID,
		Ledger: config.LedgerID,
		Code:   2, // Code 2 = Customer Account
		Flags:  types.AccountFlags{History: true, DebitsMustNotExceedCredits: true}.ToUint16(),
	}

	res, err := ac.tb.CreateAccounts([]types.Account{tbAccount})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to communicate with ledger"})
		return
	}
	if len(res) > 0 {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to provision ledger account"})
		return
	}

	// 4. Update the user with their TigerBeetle Account ID
	tbAccountIDStr := tbID.String()
	_, err = ac.db.Exec(`UPDATE users SET tigerbeetle_account_id = $1 WHERE id = $2`, tbAccountIDStr, user.ID)
	if err != nil {
		// Compensating action could be added here to remove/disable the TB account if possible, 
		// but TB accounts are immutable. In reality, we'd use a robust saga.
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to link ledger account"})
		return
	}
	
	user.TigerBeetleAccountID = &tbAccountIDStr

	// Generate JWT token for immediate authenticated session
	token, err := utils.GenerateToken(user.ID, user.Email, ac.cfg.JWTSecret)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate authentication token"})
		return
	}

	c.JSON(http.StatusCreated, models.AuthResponse{
		Token: token,
		User:  user,
	})
}

// Login verifies user credentials and issues a JWT token
// POST /api/auth/login
func (ac *AuthController) Login(c *gin.Context) {
	var req models.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	req.Email = strings.ToLower(strings.TrimSpace(req.Email))

	var user models.User
	var tbAccountID sql.NullString

	query := `
		SELECT id, full_name, email, password_hash, tigerbeetle_account_id, created_at, updated_at
		FROM users
		WHERE email = $1
	`

	err := ac.db.QueryRow(query, req.Email).Scan(
		&user.ID,
		&user.FullName,
		&user.Email,
		&user.PasswordHash,
		&tbAccountID,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	remainingAttempts := c.GetInt("remaining_attempts")

	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusUnauthorized, gin.H{"error": fmt.Sprintf("La cuenta %s no existe. Verifica tu correo.", req.Email)})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error: " + err.Error()})
		return
	}

	// Verify bcrypt password hash
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": fmt.Sprintf("Contraseña incorrecta. Te quedan %d intentos.", remainingAttempts)})
		return
	}

	if tbAccountID.Valid {
		user.TigerBeetleAccountID = &tbAccountID.String
	}

	// Generate JWT token
	token, err := utils.GenerateToken(user.ID, user.Email, ac.cfg.JWTSecret)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
		return
	}

	c.JSON(http.StatusOK, models.AuthResponse{
		Token: token,
		User:  user,
	})
}

// GetProfile returns the authenticated user's profile
// GET /api/auth/me
func (ac *AuthController) GetProfile(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User context not found"})
		return
	}

	var user models.User
	var tbAccountID sql.NullString

	query := `
		SELECT id, full_name, email, tigerbeetle_account_id, created_at, updated_at
		FROM users
		WHERE id = $1
	`

	err := ac.db.QueryRow(query, userID).Scan(
		&user.ID,
		&user.FullName,
		&user.Email,
		&tbAccountID,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error: " + err.Error()})
		return
	}

	if tbAccountID.Valid {
		user.TigerBeetleAccountID = &tbAccountID.String
	}

	c.JSON(http.StatusOK, user)
}

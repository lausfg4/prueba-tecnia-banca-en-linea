package main

import (
	"encoding/json"
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/tigerbeetle/tigerbeetle-go/pkg/types"
	"golang.org/x/crypto/bcrypt"

	"bank-backend/config"
)

type SeedUser struct {
	ID        string `json:"id"`
	Email     string `json:"email"`
	Password  string `json:"password"`
	FullName  string `json:"full_name"`
	CreatedAt string `json:"created_at"`
}

type SeedAccount struct {
	AccountNumber  string  `json:"account_number"`
	UserID         string  `json:"user_id"`
	InitialBalance float64 `json:"initial_balance"`
	Currency       string  `json:"currency"`
	AccountType    string  `json:"account_type"`
}

type SeedData struct {
	Users    []SeedUser    `json:"users"`
	Accounts []SeedAccount `json:"accounts"`
}

func main() {
	// Try to load .env from parent directory if it exists
	godotenv.Load("../.env")

	// 1. Initialize configurations
	cfg := config.LoadConfig()
	db := config.InitDB(cfg)
	defer db.Close()
	
	tbClient := config.InitTigerBeetle(cfg)
	defer tbClient.Close()

	// 2. Load JSON data
	dataPath := os.Getenv("SEED_FILE_PATH")
	if dataPath == "" {
		dataPath = "../scripts/seed_data.json" // Default local fallback
	}

	file, err := os.Open(dataPath)
	if err != nil {
		log.Fatalf("❌ Could not open seed data file %s: %v", dataPath, err)
	}
	defer file.Close()

	var data SeedData
	if err := json.NewDecoder(file).Decode(&data); err != nil {
		log.Fatalf("❌ Failed to parse JSON: %v", err)
	}

	log.Printf("📥 Loaded %d users and %d accounts from JSON", len(data.Users), len(data.Accounts))

	// 3. Process Users
	for _, su := range data.Users {
		hash, err := bcrypt.GenerateFromPassword([]byte(su.Password), bcrypt.DefaultCost)
		if err != nil {
			log.Fatalf("Failed to hash password for user %s: %v", su.Email, err)
		}

		// Insert or ignore if exists
		_, err = db.Exec(`
			INSERT INTO users (id, email, full_name, password_hash, created_at)
			VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (email) DO NOTHING
		`, su.ID, su.Email, su.FullName, string(hash), su.CreatedAt)
		
		if err != nil {
			log.Fatalf("Failed to insert user %s: %v", su.Email, err)
		}
	}
	log.Println("✅ Inserted users into PostgreSQL")

	// 4. Process Accounts & TigerBeetle
	for _, sa := range data.Accounts {
		// Generate TigerBeetle ID
		tbID := types.ID()

		// 4a. Create TB Account
		account := types.Account{
			ID:     tbID,
			Ledger: config.LedgerID,
			Code:   10, // Application defined code for regular user accounts
			Flags:  types.AccountFlags{History: true, DebitsMustNotExceedCredits: true}.ToUint16(),
		}

		res, err := tbClient.CreateAccounts([]types.Account{account})
		if err != nil {
			log.Fatalf("Failed to create TigerBeetle account: %v", err)
		}
		for _, r := range res {
			log.Printf("Error creating TB account %s: code %d", tbID.String(), r.Result)
		}

		// 4b. Fund the account from CentralAccountID
		amount := uint64(sa.InitialBalance * 100)
		if amount > 0 {
			transfer := types.Transfer{
				ID:              types.ID(),
				DebitAccountID:  types.ToUint128(config.CentralAccountID),
				CreditAccountID: tbID,
				Amount:          types.ToUint128(amount),
				Ledger:          config.LedgerID,
				Code:            config.CodeDeposit,
			}

			tres, err := tbClient.CreateTransfers([]types.Transfer{transfer})
			if err != nil {
				log.Fatalf("Failed to fund account %s: %v", tbID.String(), err)
			}
			for _, r := range tres {
				log.Printf("Error transferring to TB account %s: code %d", tbID.String(), r.Result)
			}
		}

		// 4c. Update PostgreSQL User with tbID
		_, err = db.Exec(`
			UPDATE users SET tigerbeetle_account_id = $1 WHERE id = $2
		`, tbID.String(), sa.UserID)
		if err != nil {
			log.Fatalf("Failed to update user %s with TB ID: %v", sa.UserID, err)
		}
	}
	
	log.Println("✅ Provisioned accounts in TigerBeetle and updated PostgreSQL")
	log.Println("🚀 Seeding completed successfully!")
}

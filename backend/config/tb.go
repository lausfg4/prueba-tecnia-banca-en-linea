package config

import (
	"log/slog"
	"net"
	"os"

	tb "github.com/tigerbeetle/tigerbeetle-go"
	"github.com/tigerbeetle/tigerbeetle-go/pkg/types"
)

var TB tb.Client

const (
	// Ledger ID for the primary banking currency/ledger
	LedgerID = 1

	// Central Bank Account ID
	CentralAccountID = 1

	// Transfer Codes (Application defined logic)
	CodeDeposit  = 1
	CodeWithdraw = 2
	CodeTransfer = 3
)

// InitTigerBeetle initializes the connection to the TigerBeetle cluster
func InitTigerBeetle(cfg *Config) tb.Client {
	// Parse cluster ID (uint128 from string is simplified here, assuming it's usually 0)
	// For production, parse the actual cluster ID if non-zero.
	clusterID, err := types.HexStringToUint128("0")
	if err != nil {
		slog.Error("❌ Invalid TigerBeetle Cluster ID", "error", err)
		os.Exit(1)
	}

	// Older TigerBeetle SDKs (v0.15.x) do not resolve Docker hostnames natively.
	// We must resolve the hostname to an IP manually.
	host, port, err := net.SplitHostPort(cfg.TigerBeetleAddress)
	if err != nil {
		slog.Error("❌ Invalid TigerBeetle address format", "error", err)
		os.Exit(1)
	}
	ips, err := net.LookupIP(host)
	if err != nil || len(ips) == 0 {
		slog.Error("❌ Could not resolve TigerBeetle hostname", "host", host, "error", err)
		os.Exit(1)
	}
	resolvedAddress := ips[0].String() + ":" + port

	addresses := []string{resolvedAddress}

	client, err := tb.NewClient(clusterID, addresses)
	if err != nil {
		slog.Error("❌ Failed to connect to TigerBeetle", "error", err)
		os.Exit(1)
	}

	slog.Info("✅ Connected to TigerBeetle successfully")
	TB = client

	setupCentralAccount(client)
	return client
}

// setupCentralAccount ensures the central banking account exists
func setupCentralAccount(client tb.Client) {
	// Create the Central Bank Account representation
	centralAccount := types.Account{
		ID:     types.ToUint128(CentralAccountID),
		Ledger: LedgerID,
		Code:   1, // Code 1 = Central Bank
		Flags:  types.AccountFlags{History: true}.ToUint16(),
	}

	accounts := []types.Account{centralAccount}
	results, err := client.CreateAccounts(accounts)
	if err != nil {
		slog.Error("❌ Error communicating with TigerBeetle", "error", err)
		os.Exit(1)
	}

	// Iterate through the results to check for errors
	for _, res := range results {
		if res.Result == types.AccountExists {
			slog.Info("ℹ️ Central Bank Account already exists in TigerBeetle.")
		} else {
			slog.Warn("⚠️ Central Bank Account creation warning/error", "code", res.Result)
		}
	}

	if len(results) == 0 {
		slog.Info("🏦 Central Bank Account provisioned successfully.")
	}
}

package api

import (
	"github.com/gorilla/mux"
	"Nlimit-Cosmos/orchestrator/config"
)

func SetupRoutes(router *mux.Router, cfg *config.Config) {
	// Health check
	router.HandleFunc("/health", HealthHandler).Methods("GET")

	// API v1
	v1 := router.PathPrefix("/api/v1").Subrouter()

	// Transfer endpoints
	v1.HandleFunc("/transfer", TransferHandler).Methods("POST")
	v1.HandleFunc("/transfer/{id}", GetTransferHandler).Methods("GET")

	// Status endpoints
	v1.HandleFunc("/status/cosmos", CosmosStatusHandler).Methods("GET")
	v1.HandleFunc("/status/solana", SolanaStatusHandler).Methods("GET")
	v1.HandleFunc("/status/avalanche", AvalancheStatusHandler).Methods("GET")

	// Stats endpoints
	v1.HandleFunc("/stats", StatsHandler).Methods("GET")
	v1.HandleFunc("/stats/bridges", BridgeStatsHandler).Methods("GET")

	// Bridge endpoints
	v1.HandleFunc("/bridge/lock", LockAssetsHandler).Methods("POST")
	v1.HandleFunc("/bridge/unlock", UnlockAssetsHandler).Methods("POST")

	// Governance endpoints
	v1.HandleFunc("/governance/proposals", ListProposalsHandler).Methods("GET")
	v1.HandleFunc("/governance/vote", VoteHandler).Methods("POST")
}

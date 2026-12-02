package handlers

import (
	"net/http"

	"paytabs-transaction-engine/internal/services"
)

// NewRouter registers all REST API routes on a standard-library ServeMux.
func NewRouter(txService *services.TransactionService) http.Handler {
	mux := http.NewServeMux()
	txHandler := NewTransactionHandler(txService)
	cardHandler := NewCardHandler(txService)

	mux.HandleFunc("POST /api/transaction", txHandler.HandleTransaction)
	mux.HandleFunc("GET /api/card/balance/{cardNumber}", cardHandler.HandleGetBalance)
	mux.HandleFunc("GET /api/card/transactions/{cardNumber}", cardHandler.HandleGetTransactions)

	return mux
}

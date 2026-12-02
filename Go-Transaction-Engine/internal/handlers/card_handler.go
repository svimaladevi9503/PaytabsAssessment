package handlers

import (
	"net/http"

	"paytabs-transaction-engine/internal/services"
)

// CardHandler handles card balance and transaction-history HTTP endpoints.
type CardHandler struct {
	service *services.TransactionService
}

// NewCardHandler creates a CardHandler.
func NewCardHandler(service *services.TransactionService) *CardHandler {
	return &CardHandler{service: service}
}

// HandleGetBalance handles GET /api/card/balance/{cardNumber}.
func (h *CardHandler) HandleGetBalance(w http.ResponseWriter, r *http.Request) {
	cardNumber := r.PathValue("cardNumber")
	statusCode, resp := h.service.GetCardBalance(cardNumber)
	writeJSON(w, statusCode, resp)
}

// HandleGetTransactions handles GET /api/card/transactions/{cardNumber}.
func (h *CardHandler) HandleGetTransactions(w http.ResponseWriter, r *http.Request) {
	cardNumber := r.PathValue("cardNumber")
	statusCode, resp := h.service.GetCardTransactions(cardNumber)
	writeJSON(w, statusCode, resp)
}

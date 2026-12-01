package handlers

import (
	"log"
	"net/http"

	"paytabs-transaction-engine/internal/models"
	"paytabs-transaction-engine/internal/services"
)

// TransactionHandler handles transaction processing HTTP endpoints.
type TransactionHandler struct {
	service *services.TransactionService
}

// NewTransactionHandler creates a TransactionHandler.
func NewTransactionHandler(service *services.TransactionService) *TransactionHandler {
	return &TransactionHandler{service: service}
}

// HandleTransaction handles POST /api/transaction.
func (h *TransactionHandler) HandleTransaction(w http.ResponseWriter, r *http.Request) {
	var req models.TransactionRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, models.TransactionResponse{
			Status:   models.TransactionStatusFailed,
			RespCode: services.RespCodeMalformedRequest,
			Message:  "Malformed JSON request",
		})
		return
	}

	statusCode, resp := h.service.ProcessTransaction(req)
	log.Printf("transaction processed card=%s type=%s status=%s respCode=%s",
		maskCardNumber(req.CardNumber), req.Type, resp.Status, resp.RespCode)

	writeJSON(w, statusCode, resp)
}

func maskCardNumber(cardNumber string) string {
	if len(cardNumber) <= 4 {
		return "****"
	}
	return "****" + cardNumber[len(cardNumber)-4:]
}

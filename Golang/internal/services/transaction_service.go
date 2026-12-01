package services

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"math"
	"net/http"
	"strings"
	"time"

	"paytabs-transaction-engine/internal/models"
	"paytabs-transaction-engine/internal/storage"
)

const (
	RespCodeSuccess             = "00"
	RespCodeInvalidCard         = "05"
	RespCodeInvalidPIN          = "06"
	RespCodeCardBlocked         = "07"
	RespCodeMissingField        = "10"
	RespCodeMalformedRequest    = "11"
	RespCodeInvalidType         = "12"
	RespCodeInvalidAmount       = "13"
	RespCodeInsufficientBalance = "99"
)

// TransactionService encapsulates card validation, PIN verification, balance updates,
// and transaction history retrieval.
type TransactionService struct {
	store *storage.MemoryStore
	now   func() time.Time
}

// NewTransactionService creates a TransactionService backed by the provided MemoryStore.
func NewTransactionService(store *storage.MemoryStore) *TransactionService {
	return &TransactionService{
		store: store,
		now:   func() time.Time { return time.Now().UTC() },
	}
}

// ProcessTransaction validates and executes a withdrawal or top-up transaction.
// It returns the HTTP status code and the JSON response payload.
func (s *TransactionService) ProcessTransaction(req models.TransactionRequest) (int, models.TransactionResponse) {
	req.CardNumber = strings.TrimSpace(req.CardNumber)
	req.Type = strings.TrimSpace(req.Type)

	if status, resp, ok := validateTransactionRequest(req); !ok {
		return status, resp
	}

	txID := generateTransactionID()
	timestamp := s.now()

	var (
		httpStatus int
		response   models.TransactionResponse
	)

	s.store.RunCardTransaction(req.CardNumber, func(card models.Card, exists bool) (models.Card, bool, *models.Transaction) {
		tx := models.Transaction{
			TransactionID: txID,
			CardNumber:    req.CardNumber,
			Type:          req.Type,
			Amount:        req.Amount,
			Status:        models.TransactionStatusFailed,
			Timestamp:     timestamp,
		}

		if !exists {
			httpStatus = http.StatusNotFound
			response = failedResponse(RespCodeInvalidCard, "Invalid card")
			return card, false, &tx
		}

		if card.Status != models.CardStatusActive {
			httpStatus = http.StatusForbidden
			response = failedResponse(RespCodeCardBlocked, "Card is blocked")
			return card, false, &tx
		}

		if !VerifyPIN(req.PIN, card.PINHash) {
			httpStatus = http.StatusUnauthorized
			response = failedResponse(RespCodeInvalidPIN, "Invalid PIN")
			return card, false, &tx
		}

		var newBalance float64
		switch req.Type {
		case models.TransactionTypeWithdraw:
			if card.Balance < req.Amount {
				httpStatus = http.StatusUnprocessableEntity
				response = failedResponse(RespCodeInsufficientBalance, "Insufficient balance")
				return card, false, &tx
			}
			newBalance = roundAmount(card.Balance - req.Amount)
		case models.TransactionTypeTopup:
			newBalance = roundAmount(card.Balance + req.Amount)
		}

		card.Balance = newBalance
		tx.Status = models.TransactionStatusSuccess

		httpStatus = http.StatusOK
		response = models.TransactionResponse{
			Status:   models.TransactionStatusSuccess,
			RespCode: RespCodeSuccess,
			Balance:  &newBalance,
		}
		return card, true, &tx
	})

	return httpStatus, response
}

// GetCardBalance returns the current balance and status for an existing card,
// or an invalid-card failure response if the card does not exist.
func (s *TransactionService) GetCardBalance(cardNumber string) (int, any) {
	cardNumber = strings.TrimSpace(cardNumber)
	if cardNumber == "" {
		return http.StatusBadRequest, failedResponse(RespCodeMissingField, "Card number is required")
	}

	card, ok := s.store.GetCard(cardNumber)
	if !ok {
		return http.StatusNotFound, failedResponse(RespCodeInvalidCard, "Invalid card")
	}

	return http.StatusOK, models.CardBalanceResponse{
		CardNumber: card.CardNumber,
		Balance:    card.Balance,
		Status:     card.Status,
	}
}

// GetCardTransactions returns all recorded transactions for an existing card,
// or an invalid-card failure response if the card does not exist.
func (s *TransactionService) GetCardTransactions(cardNumber string) (int, any) {
	cardNumber = strings.TrimSpace(cardNumber)
	if cardNumber == "" {
		return http.StatusBadRequest, failedResponse(RespCodeMissingField, "Card number is required")
	}

	txs, ok := s.store.GetTransactionsByCard(cardNumber)
	if !ok {
		return http.StatusNotFound, failedResponse(RespCodeInvalidCard, "Invalid card")
	}

	return http.StatusOK, models.CardTransactionsResponse{
		CardNumber:   cardNumber,
		Transactions: txs,
	}
}

func validateTransactionRequest(req models.TransactionRequest) (int, models.TransactionResponse, bool) {
	if req.CardNumber == "" {
		return http.StatusBadRequest, failedResponse(RespCodeMissingField, "cardNumber is required"), false
	}
	if req.PIN == "" {
		return http.StatusBadRequest, failedResponse(RespCodeMissingField, "pin is required"), false
	}
	if req.Type == "" {
		return http.StatusBadRequest, failedResponse(RespCodeMissingField, "type is required"), false
	}
	if req.Type != models.TransactionTypeWithdraw && req.Type != models.TransactionTypeTopup {
		return http.StatusBadRequest, failedResponse(RespCodeInvalidType, "Invalid transaction type; must be withdraw or topup"), false
	}
	if math.IsNaN(req.Amount) || math.IsInf(req.Amount, 0) || req.Amount <= 0 {
		return http.StatusBadRequest, failedResponse(RespCodeInvalidAmount, "Amount must be greater than zero"), false
	}
	return 0, models.TransactionResponse{}, true
}

func failedResponse(code, message string) models.TransactionResponse {
	return models.TransactionResponse{
		Status:   models.TransactionStatusFailed,
		RespCode: code,
		Message:  message,
	}
}

func roundAmount(v float64) float64 {
	return math.Round(v*1e8) / 1e8
}

func generateTransactionID() string {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("txn-%d", time.Now().UnixNano())
	}
	return "txn-" + hex.EncodeToString(b[:])
}

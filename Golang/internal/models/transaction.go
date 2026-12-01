package models

import "time"

const (
	TransactionTypeWithdraw = "withdraw"
	TransactionTypeTopup    = "topup"

	TransactionStatusSuccess = "SUCCESS"
	TransactionStatusFailed  = "FAILED"
)

// Transaction represents an individual processed or attempted card transaction.
type Transaction struct {
	TransactionID string    `json:"transactionId"`
	CardNumber    string    `json:"cardNumber"`
	Type          string    `json:"type"`
	Amount        float64   `json:"amount"`
	Status        string    `json:"status"`
	Timestamp     time.Time `json:"timestamp"`
}

// TransactionRequest represents the payload accepted by POST /api/transaction.
type TransactionRequest struct {
	CardNumber string  `json:"cardNumber"`
	PIN        string  `json:"pin"`
	Type       string  `json:"type"`
	Amount     float64 `json:"amount"`
}

// TransactionResponse represents the JSON response returned by POST /api/transaction
// and standardized error payloads across endpoints.
type TransactionResponse struct {
	Status   string   `json:"status"`
	RespCode string   `json:"respCode"`
	Balance  *float64 `json:"balance,omitempty"`
	Message  string   `json:"message,omitempty"`
}

// CardTransactionsResponse represents the JSON payload returned by GET /api/card/transactions/{cardNumber}.
type CardTransactionsResponse struct {
	CardNumber   string        `json:"cardNumber"`
	Transactions []Transaction `json:"transactions"`
}

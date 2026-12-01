package models

const (
	CardStatusActive  = "ACTIVE"
	CardStatusBlocked = "BLOCKED"
)

// Card represents a payment card stored in memory.
// PINHash is excluded from JSON serialization via json:"-".
type Card struct {
	CardNumber string  `json:"cardNumber"`
	CardHolder string  `json:"cardHolder"`
	PINHash    string  `json:"-"`
	Balance    float64 `json:"balance"`
	Status     string  `json:"status"`
}

// CardBalanceResponse is the public DTO returned by the balance endpoint.
type CardBalanceResponse struct {
	CardNumber string  `json:"cardNumber"`
	Balance    float64 `json:"balance"`
	Status     string  `json:"status"`
}

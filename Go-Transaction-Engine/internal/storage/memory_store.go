package storage

import (
	"sync"

	"paytabs-transaction-engine/internal/models"
)

// MemoryStore provides thread-safe in-memory storage for cards and transactions.
type MemoryStore struct {
	mu           sync.RWMutex
	cards        map[string]models.Card
	transactions []models.Transaction
}

// NewMemoryStore initializes an in-memory store with a copy of the supplied seed cards.
func NewMemoryStore(seedCards []models.Card) *MemoryStore {
	cards := make(map[string]models.Card, len(seedCards))
	for _, c := range seedCards {
		cards[c.CardNumber] = c
	}
	return &MemoryStore{
		cards:        cards,
		transactions: make([]models.Transaction, 0),
	}
}

// DefaultSeedCards builds the assessment demo cards using the provided PIN hashing function.
// Plaintext PINs are never persisted in the Card structs.
func DefaultSeedCards(hashPIN func(string) string) []models.Card {
	return []models.Card{
		{
			CardNumber: "4123456789012345",
			CardHolder: "John Doe",
			PINHash:    hashPIN("1234"),
			Balance:    1000,
			Status:     models.CardStatusActive,
		},
		{
			CardNumber: "4123456789019999",
			CardHolder: "Jane Smith",
			PINHash:    hashPIN("5678"),
			Balance:    500,
			Status:     models.CardStatusBlocked,
		},
		{
			CardNumber: "4123456789010000",
			CardHolder: "Alice Brown",
			PINHash:    hashPIN("4321"),
			Balance:    100,
			Status:     models.CardStatusActive,
		},
	}
}

// GetCard returns a copy of the card for the given card number, if it exists.
func (s *MemoryStore) GetCard(cardNumber string) (models.Card, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	card, ok := s.cards[cardNumber]
	return card, ok
}

// GetTransactionsByCard returns a copy of all recorded transactions for an existing card.
// Returns (nil, false) when the card does not exist.
func (s *MemoryStore) GetTransactionsByCard(cardNumber string) ([]models.Transaction, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if _, ok := s.cards[cardNumber]; !ok {
		return nil, false
	}

	result := make([]models.Transaction, 0)
	for _, tx := range s.transactions {
		if tx.CardNumber == cardNumber {
			result = append(result, tx)
		}
	}
	return result, true
}

// GetAllTransactions returns a copy of all recorded transactions (useful for auditing and tests).
func (s *MemoryStore) GetAllTransactions() []models.Transaction {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]models.Transaction, len(s.transactions))
	copy(out, s.transactions)
	return out
}

// RunCardTransaction executes a card lookup, optional balance update, and transaction log append
// under a single exclusive write lock so concurrent requests cannot race on balance checks.
func (s *MemoryStore) RunCardTransaction(
	cardNumber string,
	fn func(card models.Card, exists bool) (updatedCard models.Card, shouldUpdate bool, tx *models.Transaction),
) {
	s.mu.Lock()
	defer s.mu.Unlock()

	card, exists := s.cards[cardNumber]
	updatedCard, shouldUpdate, tx := fn(card, exists)
	if shouldUpdate && exists {
		s.cards[cardNumber] = updatedCard
	}
	if tx != nil {
		s.transactions = append(s.transactions, *tx)
	}
}

package tests

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"paytabs-transaction-engine/internal/handlers"
	"paytabs-transaction-engine/internal/models"
	"paytabs-transaction-engine/internal/services"
	"paytabs-transaction-engine/internal/storage"
)

func setupTestRouter() (http.Handler, *storage.MemoryStore) {
	store := storage.NewMemoryStore(storage.DefaultSeedCards(services.HashPIN))
	txService := services.NewTransactionService(store)
	return handlers.NewRouter(txService), store
}

func doJSONRequest(t *testing.T, router http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	var req *http.Request
	if body != "" {
		req = httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
	} else {
		req = httptest.NewRequest(method, path, nil)
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func decodeTransactionResponse(t *testing.T, rec *httptest.ResponseRecorder) models.TransactionResponse {
	t.Helper()
	var resp models.TransactionResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal response %q: %v", rec.Body.String(), err)
	}
	return resp
}

func TestPINHashingAndVerification(t *testing.T) {
	hash := services.HashPIN("1234")
	if hash == "1234" || len(hash) != 64 {
		t.Fatalf("expected 64-char SHA-256 hex digest, got %q", hash)
	}
	if !services.VerifyPIN("1234", hash) {
		t.Fatal("expected VerifyPIN to succeed for matching PIN")
	}
	if services.VerifyPIN("9999", hash) {
		t.Fatal("expected VerifyPIN to fail for mismatched PIN")
	}
	if services.VerifyPIN("", hash) {
		t.Fatal("expected VerifyPIN to fail for empty PIN")
	}
}

func TestTC01_ValidWithdrawal(t *testing.T) {
	router, _ := setupTestRouter()

	rec := doJSONRequest(t, router, http.MethodPost, "/api/transaction",
		`{"cardNumber":"4123456789012345","pin":"1234","type":"withdraw","amount":200}`)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d (%s)", rec.Code, rec.Body.String())
	}
	resp := decodeTransactionResponse(t, rec)
	if resp.Status != "SUCCESS" || resp.RespCode != "00" {
		t.Fatalf("unexpected response: %+v", resp)
	}
	if resp.Balance == nil || *resp.Balance != 800 {
		t.Fatalf("expected balance 800, got %+v", resp.Balance)
	}

	// Withdraw remaining 800 and verify balance 0 is explicitly present in JSON.
	recZero := doJSONRequest(t, router, http.MethodPost, "/api/transaction",
		`{"cardNumber":"4123456789012345","pin":"1234","type":"withdraw","amount":800}`)
	if recZero.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", recZero.Code)
	}
	if !strings.Contains(recZero.Body.String(), `"balance":0`) {
		t.Fatalf("expected zero balance field in JSON response, got %s", recZero.Body.String())
	}
}

func TestTC02_ValidTopup(t *testing.T) {
	router, _ := setupTestRouter()

	rec := doJSONRequest(t, router, http.MethodPost, "/api/transaction",
		`{"cardNumber":"4123456789012345","pin":"1234","type":"topup","amount":250}`)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d (%s)", rec.Code, rec.Body.String())
	}
	resp := decodeTransactionResponse(t, rec)
	if resp.Status != "SUCCESS" || resp.RespCode != "00" || resp.Balance == nil || *resp.Balance != 1250 {
		t.Fatalf("unexpected top-up response: %+v", resp)
	}
}

func TestTC03_UnknownCard(t *testing.T) {
	router, _ := setupTestRouter()

	rec := doJSONRequest(t, router, http.MethodPost, "/api/transaction",
		`{"cardNumber":"9999999999999999","pin":"1234","type":"withdraw","amount":100}`)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", rec.Code)
	}
	resp := decodeTransactionResponse(t, rec)
	if resp.Status != "FAILED" || resp.RespCode != "05" || resp.Message != "Invalid card" {
		t.Fatalf("unexpected response: %+v", resp)
	}
}

func TestTC04_IncorrectPIN(t *testing.T) {
	router, store := setupTestRouter()

	rec := doJSONRequest(t, router, http.MethodPost, "/api/transaction",
		`{"cardNumber":"4123456789012345","pin":"0000","type":"withdraw","amount":100}`)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d", rec.Code)
	}
	resp := decodeTransactionResponse(t, rec)
	if resp.Status != "FAILED" || resp.RespCode != "06" || resp.Message != "Invalid PIN" {
		t.Fatalf("unexpected response: %+v", resp)
	}

	card, _ := store.GetCard("4123456789012345")
	if card.Balance != 1000 {
		t.Fatalf("expected balance unchanged at 1000, got %v", card.Balance)
	}
}

func TestTC05_InsufficientBalance(t *testing.T) {
	router, store := setupTestRouter()

	rec := doJSONRequest(t, router, http.MethodPost, "/api/transaction",
		`{"cardNumber":"4123456789012345","pin":"1234","type":"withdraw","amount":1500}`)

	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected status 422, got %d", rec.Code)
	}
	resp := decodeTransactionResponse(t, rec)
	if resp.Status != "FAILED" || resp.RespCode != "99" || resp.Message != "Insufficient balance" {
		t.Fatalf("unexpected response: %+v", resp)
	}

	card, _ := store.GetCard("4123456789012345")
	if card.Balance != 1000 {
		t.Fatalf("expected balance unchanged at 1000, got %v", card.Balance)
	}
}

func TestTC06_BlockedCard(t *testing.T) {
	router, store := setupTestRouter()

	rec := doJSONRequest(t, router, http.MethodPost, "/api/transaction",
		`{"cardNumber":"4123456789019999","pin":"5678","type":"withdraw","amount":50}`)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected status 403, got %d", rec.Code)
	}
	resp := decodeTransactionResponse(t, rec)
	if resp.Status != "FAILED" || resp.RespCode != "07" {
		t.Fatalf("unexpected response: %+v", resp)
	}

	card, _ := store.GetCard("4123456789019999")
	if card.Balance != 500 {
		t.Fatalf("expected blocked card balance unchanged at 500, got %v", card.Balance)
	}
}

func TestTC07_TC08_TC09_ValidationFailures(t *testing.T) {
	cases := []struct {
		name     string
		body     string
		wantCode string
	}{
		{
			name:     "unsupported transaction type",
			body:     `{"cardNumber":"4123456789012345","pin":"1234","type":"transfer","amount":100}`,
			wantCode: "12",
		},
		{
			name:     "zero amount",
			body:     `{"cardNumber":"4123456789012345","pin":"1234","type":"withdraw","amount":0}`,
			wantCode: "13",
		},
		{
			name:     "negative amount",
			body:     `{"cardNumber":"4123456789012345","pin":"1234","type":"topup","amount":-25}`,
			wantCode: "13",
		},
		{
			name:     "missing pin",
			body:     `{"cardNumber":"4123456789012345","pin":"","type":"withdraw","amount":50}`,
			wantCode: "10",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			router, store := setupTestRouter()
			rec := doJSONRequest(t, router, http.MethodPost, "/api/transaction", tc.body)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("expected status 400, got %d (%s)", rec.Code, rec.Body.String())
			}
			resp := decodeTransactionResponse(t, rec)
			if resp.Status != "FAILED" || resp.RespCode != tc.wantCode {
				t.Fatalf("expected FAILED/%s, got %+v", tc.wantCode, resp)
			}
			card, _ := store.GetCard("4123456789012345")
			if card.Balance != 1000 {
				t.Fatalf("expected balance unchanged at 1000, got %v", card.Balance)
			}
		})
	}
}

func TestTC10_MalformedJSON(t *testing.T) {
	malformedPayloads := []string{
		`{"cardNumber": "4123456789012345", "pin":`,
		`{"cardNumber":"4123456789012345","pin":"1234","type":"withdraw","amount":100,"extraField":true}`,
		`{"cardNumber":"4123456789012345","pin":"1234","type":"withdraw","amount":100}{"extra":1}`,
	}

	for _, payload := range malformedPayloads {
		router, store := setupTestRouter()
		rec := doJSONRequest(t, router, http.MethodPost, "/api/transaction", payload)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected status 400 for %q, got %d", payload, rec.Code)
		}
		resp := decodeTransactionResponse(t, rec)
		if resp.Status != "FAILED" || resp.RespCode != "11" {
			t.Fatalf("expected FAILED/11, got %+v", resp)
		}
		card, _ := store.GetCard("4123456789012345")
		if card.Balance != 1000 {
			t.Fatalf("expected balance unchanged at 1000, got %v", card.Balance)
		}
	}
}

func TestTC11_TC12_BalanceEndpoint(t *testing.T) {
	router, _ := setupTestRouter()

	rec := doJSONRequest(t, router, http.MethodGet, "/api/card/balance/4123456789012345", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d (%s)", rec.Code, rec.Body.String())
	}
	var balResp models.CardBalanceResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &balResp); err != nil {
		t.Fatalf("failed to unmarshal balance response: %v", err)
	}
	if balResp.CardNumber != "4123456789012345" || balResp.Balance != 1000 || balResp.Status != "ACTIVE" {
		t.Fatalf("unexpected balance response: %+v", balResp)
	}

	recUnknown := doJSONRequest(t, router, http.MethodGet, "/api/card/balance/0000000000000000", "")
	if recUnknown.Code != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", recUnknown.Code)
	}
	errResp := decodeTransactionResponse(t, recUnknown)
	if errResp.Status != "FAILED" || errResp.RespCode != "05" {
		t.Fatalf("unexpected unknown-card response: %+v", errResp)
	}
}

func TestTC13_TransactionHistoryEndpoint(t *testing.T) {
	router, _ := setupTestRouter()

	// Valid card with no transactions should return empty array, not null.
	emptyRec := doJSONRequest(t, router, http.MethodGet, "/api/card/transactions/4123456789010000", "")
	if emptyRec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", emptyRec.Code)
	}
	if !strings.Contains(emptyRec.Body.String(), `"transactions":[]`) {
		t.Fatalf("expected empty transactions array, got %s", emptyRec.Body.String())
	}

	// Execute mixed success and failure transactions on 4123456789012345.
	doJSONRequest(t, router, http.MethodPost, "/api/transaction",
		`{"cardNumber":"4123456789012345","pin":"1234","type":"withdraw","amount":200}`)
	doJSONRequest(t, router, http.MethodPost, "/api/transaction",
		`{"cardNumber":"4123456789012345","pin":"9999","type":"withdraw","amount":50}`)
	doJSONRequest(t, router, http.MethodPost, "/api/transaction",
		`{"cardNumber":"4123456789012345","pin":"1234","type":"withdraw","amount":5000}`)
	doJSONRequest(t, router, http.MethodPost, "/api/transaction",
		`{"cardNumber":"4123456789012345","pin":"1234","type":"topup","amount":150}`)

	histRec := doJSONRequest(t, router, http.MethodGet, "/api/card/transactions/4123456789012345", "")
	if histRec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", histRec.Code)
	}

	var histResp models.CardTransactionsResponse
	if err := json.Unmarshal(histRec.Body.Bytes(), &histResp); err != nil {
		t.Fatalf("failed to unmarshal history response: %v", err)
	}
	if len(histResp.Transactions) != 4 {
		t.Fatalf("expected 4 transaction records, got %d", len(histResp.Transactions))
	}

	expectedStatuses := []string{"SUCCESS", "FAILED", "FAILED", "SUCCESS"}
	for i, tx := range histResp.Transactions {
		if tx.TransactionID == "" || tx.CardNumber != "4123456789012345" || tx.Timestamp.IsZero() {
			t.Fatalf("transaction %d missing required fields: %+v", i, tx)
		}
		if tx.Status != expectedStatuses[i] {
			t.Fatalf("transaction %d expected status %s, got %s", i, expectedStatuses[i], tx.Status)
		}
	}

	// Unknown card should return 404.
	unknownRec := doJSONRequest(t, router, http.MethodGet, "/api/card/transactions/0000000000000000", "")
	if unknownRec.Code != http.StatusNotFound {
		t.Fatalf("expected status 404 for unknown card history, got %d", unknownRec.Code)
	}
}

func TestTC14_NoSecretsExposedInResponsesOrLogs(t *testing.T) {
	pin := "8742"
	pinHash := services.HashPIN(pin)
	store := storage.NewMemoryStore([]models.Card{
		{
			CardNumber: "4555000011119999",
			CardHolder: "Secret Check",
			PINHash:    pinHash,
			Balance:    1000,
			Status:     models.CardStatusActive,
		},
	})
	router := handlers.NewRouter(services.NewTransactionService(store))

	var logBuf bytes.Buffer
	origOut := log.Writer()
	log.SetOutput(&logBuf)
	defer log.SetOutput(origOut)

	r1 := doJSONRequest(t, router, http.MethodPost, "/api/transaction",
		`{"cardNumber":"4555000011119999","pin":"8742","type":"withdraw","amount":100}`)
	r2 := doJSONRequest(t, router, http.MethodGet, "/api/card/balance/4555000011119999", "")
	r3 := doJSONRequest(t, router, http.MethodGet, "/api/card/transactions/4555000011119999", "")

	combined := strings.Join([]string{
		r1.Body.String(),
		r2.Body.String(),
		r3.Body.String(),
		logBuf.String(),
	}, "\n")

	for _, secret := range []string{pin, pinHash, "pinHash", "PINHash", `"pin"`} {
		if strings.Contains(combined, secret) {
			t.Fatalf("sensitive value %q was exposed in response or logs:\n%s", secret, combined)
		}
	}
}

func TestConcurrentWithdrawalsPreventDoubleSpend(t *testing.T) {
	router, store := setupTestRouter()

	const workers = 20
	var (
		wg         sync.WaitGroup
		mu         sync.Mutex
		successCnt int
		failedCnt  int
	)

	wg.Add(workers)
	for range workers {
		go func() {
			defer wg.Done()
			rec := doJSONRequest(t, router, http.MethodPost, "/api/transaction",
				`{"cardNumber":"4123456789012345","pin":"1234","type":"withdraw","amount":100}`)
			resp := decodeTransactionResponse(t, rec)

			mu.Lock()
			defer mu.Unlock()
			switch resp.Status {
			case "SUCCESS":
				successCnt++
			case "FAILED":
				if resp.RespCode != "99" {
					t.Errorf("expected insufficient balance code 99, got %+v", resp)
				}
				failedCnt++
			default:
				t.Errorf("unexpected status %+v", resp)
			}
		}()
	}
	wg.Wait()

	if successCnt != 10 || failedCnt != 10 {
		t.Fatalf("expected 10 successes and 10 failures, got %d successes and %d failures", successCnt, failedCnt)
	}

	card, _ := store.GetCard("4123456789012345")
	if card.Balance != 0 {
		t.Fatalf("expected final balance 0, got %v", card.Balance)
	}

	txs, _ := store.GetTransactionsByCard("4123456789012345")
	if len(txs) != workers {
		t.Fatalf("expected %d recorded transactions, got %d", workers, len(txs))
	}
}

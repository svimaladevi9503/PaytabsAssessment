# Go Transaction Processing Engine

## 1. Project Overview

A lightweight Go backend service that simulates a payment-switch transaction processing and authorization engine. It validates card existence, card status (`ACTIVE` / `BLOCKED`), SHA-256-hashed PINs, and transaction amounts; processes `withdraw` and `topup` requests atomically with mutex-protected in-memory state; and maintains per-card transaction history.

## 2. Assessment Objective

Implement a standalone backend transaction engine in Go using only the Go standard library that fulfills all PayTabs Golang assessment requirements:

| Requirement | Implementation |
|---|---|
| Standard-library REST API | `net/http`, `encoding/json`, `crypto/sha256`, `crypto/subtle`, `sync`, `time` |
| In-memory card storage | `MemoryStore` backed by `map[string]models.Card` + `sync.RWMutex` |
| Card fields | `cardNumber`, `cardHolder`, `PINHash` (`json:"-"`), `balance`, `status` (`ACTIVE` / `BLOCKED`) |
| Transaction endpoint | `POST /api/transaction` (`withdraw` / `topup`) |
| PIN security | SHA-256 hex digest comparison via `crypto/subtle.ConstantTimeCompare`; no plaintext PIN stored, logged, or returned |
| Transaction history | Records `transactionId`, `cardNumber`, `type`, `amount`, `status`, `timestamp` for successes and card/auth/balance failures |
| Balance & history APIs | `GET /api/card/balance/{cardNumber}` and `GET /api/card/transactions/{cardNumber}` |
| Mandatory response codes | `00` (Success), `05` (Invalid card), `06` (Invalid PIN), `99` (Insufficient balance), plus validation codes `07`, `10`, `11`, `12`, `13` |

## 3. Technology Stack

- **Language:** Go `1.27.4`
- **Dependencies:** Go standard library only (zero third-party modules)
- **Testing:** Go standard `testing`, `net/http/httptest`, and `go vet`

## 4. Project Structure

```text
Golang/
├── cmd/
│   └── server/
│       └── main.go
├── internal/
│   ├── handlers/
│   │   ├── card_handler.go
│   │   ├── response.go
│   │   ├── router.go
│   │   └── transaction_handler.go
│   ├── models/
│   │   ├── card.go
│   │   └── transaction.go
│   ├── services/
│   │   ├── pin_service.go
│   │   └── transaction_service.go
│   └── storage/
│       └── memory_store.go
├── tests/
│   └── transaction_test.go
├── go.mod
└── README.md
```

## 5. Prerequisites

- **Go** `1.22+` (verified with `go1.27.4` for method+path `http.ServeMux` routing)
- `curl` or Postman for manual API testing (optional)

## 6. Installation Instructions

1. Clone the repository and navigate to the `Golang/` assessment folder:
   ```bash
   git clone <repository-url>
   cd PayTabs-Internship-Assessment/Golang
   ```
2. Verify Go installation and module cleanliness:
   ```bash
   go version
   go mod verify
   ```

## 7. Setup Instructions

No external database, environment file, or third-party package download is required. At server startup, `storage.DefaultSeedCards(services.HashPIN)` seeds the in-memory store with synthetic test-only demonstration cards (plaintext PINs are hashed immediately via SHA-256 and are never persisted or logged):

| Card Number | Cardholder | Test PIN (test-only) | Initial Balance | Status |
|---|---|---|---|---|
| `4123456789012345` | John Doe | `1234` | `1000` | `ACTIVE` |
| `4123456789019999` | Jane Smith | `5678` | `500` | `BLOCKED` |
| `4123456789010000` | Alice Brown | `4321` | `100` | `ACTIVE` |

## 8. Execution Commands

Start the HTTP server (default port `8080`):
```bash
go run ./cmd/server
```

Override the listening port using `PORT`:
```bash
# Linux / macOS
PORT=9090 go run ./cmd/server
```
```powershell
# Windows PowerShell
$env:PORT="9090"; go run ./cmd/server
```

Build the server binary (without keeping build artefacts in Git):
```bash
go build ./cmd/server
```

## 9. API Endpoints & Examples

### 1. `POST /api/transaction`

Processes a `withdraw` or `topup` request for a card.

**Request body:**
```json
{
  "cardNumber": "4123456789012345",
  "pin": "1234",
  "type": "withdraw",
  "amount": 200
}
```

**Response Codes:**

| Scenario | HTTP Status | `status` | `respCode` | `message` |
|---|---|---|---|---|
| Transaction processed | `200` | `SUCCESS` | `00` | *(omitted; returns `balance`)* |
| Unknown card | `404` | `FAILED` | `05` | `Invalid card` |
| Invalid PIN | `401` | `FAILED` | `06` | `Invalid PIN` |
| Blocked card | `403` | `FAILED` | `07` | `Card is blocked` |
| Missing required field | `400` | `FAILED` | `10` | `cardNumber is required` / `pin is required` / `type is required` |
| Malformed JSON / unknown fields | `400` | `FAILED` | `11` | `Malformed JSON request` |
| Invalid transaction type | `400` | `FAILED` | `12` | `Invalid transaction type; must be withdraw or topup` |
| Non-positive / invalid amount | `400` | `FAILED` | `13` | `Amount must be greater than zero` |
| Insufficient balance | `422` | `FAILED` | `99` | `Insufficient balance` |

### 2. `GET /api/card/balance/{cardNumber}`

Returns the current balance and status for an existing card, or `404` (`respCode: "05"`) if unknown.

### 3. `GET /api/card/transactions/{cardNumber}`

Returns recorded `SUCCESS` and `FAILED` transaction attempts for an existing card, or `404` (`respCode: "05"`) if unknown.

### cURL Examples

```bash
# 1. Withdrawal (SUCCESS, respCode 00)
curl -X POST http://localhost:8080/api/transaction \
  -H "Content-Type: application/json" \
  -d '{"cardNumber":"4123456789012345","pin":"1234","type":"withdraw","amount":200}'

# 2. Top-up (SUCCESS, respCode 00)
curl -X POST http://localhost:8080/api/transaction \
  -H "Content-Type: application/json" \
  -d '{"cardNumber":"4123456789012345","pin":"1234","type":"topup","amount":100}'

# 3. Unknown card (FAILED, respCode 05)
curl -X POST http://localhost:8080/api/transaction \
  -H "Content-Type: application/json" \
  -d '{"cardNumber":"9999999999999999","pin":"1234","type":"withdraw","amount":50}'

# 4. Invalid PIN (FAILED, respCode 06)
curl -X POST http://localhost:8080/api/transaction \
  -H "Content-Type: application/json" \
  -d '{"cardNumber":"4123456789012345","pin":"0000","type":"withdraw","amount":50}'

# 5. Blocked card (FAILED, respCode 07)
curl -X POST http://localhost:8080/api/transaction \
  -H "Content-Type: application/json" \
  -d '{"cardNumber":"4123456789019999","pin":"5678","type":"withdraw","amount":50}'

# 6. Insufficient balance (FAILED, respCode 99)
curl -X POST http://localhost:8080/api/transaction \
  -H "Content-Type: application/json" \
  -d '{"cardNumber":"4123456789012345","pin":"1234","type":"withdraw","amount":5000}'

# 7. Check balance
curl http://localhost:8080/api/card/balance/4123456789012345

# 8. Check transaction history
curl http://localhost:8080/api/card/transactions/4123456789012345
```

### Postman Instructions

1. Create a Postman collection with base URL variable `baseUrl = http://localhost:8080`.
2. Add `POST {{baseUrl}}/api/transaction` with header `Content-Type: application/json` and raw JSON body matching the examples above.
3. Add `GET {{baseUrl}}/api/card/balance/4123456789012345` and `GET {{baseUrl}}/api/card/transactions/4123456789012345`.
4. Exercise positive (`withdraw`, `topup`) and negative (`05`, `06`, `07`, `10`, `11`, `12`, `13`, `99`) scenarios and verify balances and transaction history update accurately.

## 10. Testing Instructions

Run automated tests, static analysis, and build verification from `Golang/`:

```bash
go test -v ./...
go vet ./...
go build ./cmd/server
```

## 11. Expected Outputs

### Sample JSON Responses

**Successful Withdrawal (`200 OK`):**
```json
{
  "status": "SUCCESS",
  "respCode": "00",
  "balance": 800
}
```

**Insufficient Balance (`422 Unprocessable Entity`):**
```json
{
  "status": "FAILED",
  "respCode": "99",
  "message": "Insufficient balance"
}
```

**Card Balance (`200 OK`):**
```json
{
  "cardNumber": "4123456789012345",
  "balance": 800,
  "status": "ACTIVE"
}
```

**Transaction History (`200 OK`):**
```json
{
  "cardNumber": "4123456789012345",
  "transactions": [
    {
      "transactionId": "txn-a1b2c3d4e5f60718293a4b5c",
      "cardNumber": "4123456789012345",
      "type": "withdraw",
      "amount": 200,
      "status": "SUCCESS",
      "timestamp": "2026-12-01T10:00:00Z"
    }
  ]
}
```

### Automated Test Suite Output (Verified)
`go test -v ./...` passes all test functions in `tests/transaction_test.go`:
- `TestPINHashingAndVerification`
- `TestTC01_ValidWithdrawal`
- `TestTC02_ValidTopup`
- `TestTC03_UnknownCard`
- `TestTC04_IncorrectPIN`
- `TestTC05_InsufficientBalance`
- `TestTC06_BlockedCard`
- `TestTC07_TC08_TC09_ValidationFailures` (`unsupported_transaction_type`, `zero_amount`, `negative_amount`, `missing_pin`)
- `TestTC10_MalformedJSON`
- `TestTC11_TC12_BalanceEndpoint`
- `TestTC13_TransactionHistoryEndpoint`
- `TestTC14_NoSecretsExposedInResponsesOrLogs`
- `TestConcurrentWithdrawalsPreventDoubleSpend`

`go vet ./...` and `go build ./cmd/server` both exit with code `0`.

## 12. Limitations and Security Notes (POC)

- **In-memory persistence:** All card balances and transaction histories live in memory and reset to the seeded defaults whenever the server restarts.
- **Numeric representation:** Balances and amounts use `float64` for POC simplicity (with rounding to mitigate binary floating-point noise). Production payment systems should use integer minor units or arbitrary-precision decimal arithmetic.
- **PIN hashing:** Uses unsalted SHA-256 as specified by the assessment, compared in constant time via `crypto/subtle.ConstantTimeCompare`. Production systems should use HSM-backed PIN blocks or salted key-derivation functions with rate limiting and lockout policies.
- **Transaction logging scope:** Structurally valid transaction requests (including failures for unknown card, blocked card, invalid PIN, and insufficient balance) are recorded in the transaction log; malformed JSON or missing/invalid schema requests are rejected before creating a transaction record.

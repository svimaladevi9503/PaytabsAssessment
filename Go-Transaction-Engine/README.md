# Go Transaction Processing Engine

## 1. Project Overview

A lightweight, standard-library-only Go backend service that simulates a payment-switch transaction processing and authorization engine. It manages payment cards in mutex-protected memory, verifies SHA-256-hashed PINs in constant time, executes `withdraw` and `topup` operations atomically, and records per-card transaction history.

## 2. Assessment Objective

Fulfill Assessment 2 (**Assessment_Intern Golang**) of the PayTabs Internship Hiring 2027 round:

| Requirement | Implementation |
|---|---|
| Standard-library REST API | `net/http`, `encoding/json`, `crypto/sha256`, `crypto/subtle`, `sync`, `time` |
| In-memory card storage | `MemoryStore` backed by `map[string]models.Card` protected by `sync.RWMutex` |
| Card fields | `cardNumber`, `cardHolder`, `PINHash` (`json:"-"`), `balance`, `status` (`ACTIVE` / `BLOCKED`) |
| Transaction processing | `POST /api/transaction` supporting `withdraw` and `topup` |
| PIN security | SHA-256 hex digest comparison only; no plaintext PIN stored, logged, or returned |
| Mandatory response codes | `00` (Success), `05` (Invalid card), `06` (Invalid PIN), `99` (Insufficient balance), plus `07`, `10`–`13` |
| Transaction history | Records `transactionId`, `cardNumber`, `type`, `amount`, `status`, `timestamp` |
| Balance & history APIs | `GET /api/card/balance/{cardNumber}` and `GET /api/card/transactions/{cardNumber}` |

## 3. Technology Stack

- **Language:** Go `1.27.4` (`go 1.27.4` in `go.mod`; standard library only, zero external dependencies)
- **HTTP & Routing:** `net/http` (`http.ServeMux` with method+path patterns)
- **Serialization:** `encoding/json` with strict `DisallowUnknownFields()` and `http.MaxBytesReader`
- **Cryptography:** `crypto/sha256`, `crypto/subtle`, `crypto/rand`
- **Concurrency:** `sync.RWMutex` in `storage.MemoryStore`
- **Testing:** Go standard `testing` + `net/http/httptest` + `go vet`

## 4. Architecture and Folder Structure

Request flow: `HTTP Client -> handlers (router / transaction_handler / card_handler) -> services (transaction_service / pin_service) -> storage (MemoryStore)`.

```text
Go-Transaction-Engine/
├── cmd/
│   └── server/
│       └── main.go                      # HTTP server startup, seed init, graceful shutdown
├── internal/
│   ├── models/
│   │   ├── card.go                      # Card & CardBalanceResponse models
│   │   └── transaction.go               # Transaction, request, and response DTOs
│   ├── handlers/
│   │   ├── card_handler.go              # Balance & transaction-history handlers
│   │   ├── response.go                  # Strict JSON decode & JSON response helpers
│   │   ├── router.go                    # Route registration (ServeMux)
│   │   └── transaction_handler.go       # POST /api/transaction handler & card masking
│   ├── services/
│   │   ├── pin_service.go               # SHA-256 PIN hashing & constant-time verification
│   │   └── transaction_service.go       # Validation, authorization, balance updates, history
│   └── storage/
│       └── memory_store.go              # Thread-safe map storage & seeded demo cards
├── tests/
│   └── transaction_test.go              # Unit, API, security, and concurrency tests
├── docs/
│   ├── screenshots/                     # API response screenshots folder
│   ├── PayTabs-Golang-Transaction-Engine.postman_collection.json
│   ├── api-testing.md                   # Live cURL execution report & actual responses
│   └── test-results.md                  # Automated test & build verification report
├── .gitignore
├── go.mod
└── README.md
```

## 5. Prerequisites

- **Go** `1.22` or later (verified on `go1.27.4 windows/amd64`; Go 1.22+ required for `POST /api/transaction` and `{cardNumber}` path parameters in `http.ServeMux`)
- `curl` or **Postman** for manual API testing (optional)

## 6. Go Installation

If Go is not installed:
1. Download the official installer for your OS from <https://go.dev/dl/> (this project was verified with `go1.27.4`).
2. Verify installation in your terminal:
   ```powershell
   go version
   ```

## 7. Module Setup

Navigate to the `Go-Transaction-Engine/` folder and verify the module (no external dependencies or `go.sum` are required because only the Go standard library is used):

```powershell
cd Go-Transaction-Engine
go mod verify
```

## 8. Execution Instructions

Start the server (default listening address `http://localhost:8080`):

```powershell
go run ./cmd/server
```

To use a custom port via `PORT`:

```powershell
# Windows PowerShell
$env:PORT="9090"; go run ./cmd/server
```
```bash
# macOS / Linux
PORT=9090 go run ./cmd/server
```

Build a standalone binary (ignored by `.gitignore`):

```powershell
go build ./cmd/server
```

## 9. API Endpoint Reference

| Method | Endpoint | Purpose |
|---|---|---|
| `POST` | `/api/transaction` | Validate card/PIN/amount and execute `withdraw` or `topup` |
| `GET` | `/api/card/balance/{cardNumber}` | Retrieve current balance and card status (`ACTIVE` / `BLOCKED`) |
| `GET` | `/api/card/transactions/{cardNumber}` | Retrieve recorded `SUCCESS` and `FAILED` transactions for a card |

## 10. Request and Response Examples

### `POST /api/transaction` — Request
```json
{
  "cardNumber": "4123456789012345",
  "pin": "1234",
  "type": "withdraw",
  "amount": 200
}
```

### `POST /api/transaction` — Success (`200 OK`)
```json
{
  "status": "SUCCESS",
  "respCode": "00",
  "balance": 800
}
```

### `POST /api/transaction` — Failure (`422 Unprocessable Entity`)
```json
{
  "status": "FAILED",
  "respCode": "99",
  "message": "Insufficient balance"
}
```

### `GET /api/card/balance/{cardNumber}` — Success (`200 OK`)
```json
{
  "cardNumber": "4123456789012345",
  "balance": 950,
  "status": "ACTIVE"
}
```

### `GET /api/card/transactions/{cardNumber}` — Success (`200 OK`)
```json
{
  "cardNumber": "4123456789012345",
  "transactions": [
    {
      "transactionId": "txn-b53ff86896b3966dce3a01a0",
      "cardNumber": "4123456789012345",
      "type": "withdraw",
      "amount": 200,
      "status": "SUCCESS",
      "timestamp": "2026-12-01T21:35:19.7225915Z"
    }
  ]
}
```

## 11. Response Code Reference

| `respCode` | HTTP Status | `status` | Message / Meaning | Mandatory? |
|---|---|---|---|---|
| `00` | `200` | `SUCCESS` | Transaction approved & balance updated | Mandatory |
| `05` | `404` | `FAILED` | `Invalid card` (unknown card number) | Mandatory |
| `06` | `401` | `FAILED` | `Invalid PIN` (SHA-256 verification failed) | Mandatory |
| `99` | `422` | `FAILED` | `Insufficient balance` | Mandatory |
| `07` | `403` | `FAILED` | `Card is blocked` | Additional |
| `10` | `400` | `FAILED` | `cardNumber is required` / `pin is required` / `type is required` / `Card number is required` | Additional |
| `11` | `400` | `FAILED` | `Malformed JSON request` | Additional |
| `12` | `400` | `FAILED` | `Invalid transaction type; must be withdraw or topup` | Additional |
| `13` | `400` | `FAILED` | `Amount must be greater than zero` | Additional |

## 12. Testing Instructions

Run the automated test suite, static analyzer, and build check from `Go-Transaction-Engine/`:

```powershell
go test -v ./...
go vet ./...
go build ./cmd/server
```

See [`docs/test-results.md`](./docs/test-results.md) for the complete observed test matrix and outputs.

## 13. Postman and cURL Examples

### Postman
Import [`docs/PayTabs-Golang-Transaction-Engine.postman_collection.json`](./docs/PayTabs-Golang-Transaction-Engine.postman_collection.json) into Postman. The collection uses `baseUrl = http://localhost:8080` and includes all 11 positive and negative test requests.

### cURL Examples
```bash
# 1. Get initial balance
curl http://localhost:8080/api/card/balance/4123456789012345

# 2. Withdrawal (SUCCESS, respCode 00)
curl -X POST http://localhost:8080/api/transaction \
  -H "Content-Type: application/json" \
  -d '{"cardNumber":"4123456789012345","pin":"1234","type":"withdraw","amount":200}'

# 3. Top-up (SUCCESS, respCode 00)
curl -X POST http://localhost:8080/api/transaction \
  -H "Content-Type: application/json" \
  -d '{"cardNumber":"4123456789012345","pin":"1234","type":"topup","amount":150}'

# 4. Invalid PIN (FAILED, respCode 06)
curl -X POST http://localhost:8080/api/transaction \
  -H "Content-Type: application/json" \
  -d '{"cardNumber":"4123456789012345","pin":"0000","type":"withdraw","amount":50}'

# 5. Invalid card (FAILED, respCode 05)
curl -X POST http://localhost:8080/api/transaction \
  -H "Content-Type: application/json" \
  -d '{"cardNumber":"9999999999999999","pin":"1234","type":"withdraw","amount":50}'

# 6. Insufficient balance (FAILED, respCode 99)
curl -X POST http://localhost:8080/api/transaction \
  -H "Content-Type: application/json" \
  -d '{"cardNumber":"4123456789012345","pin":"1234","type":"withdraw","amount":5000}'

# 7. Get transaction history
curl http://localhost:8080/api/card/transactions/4123456789012345
```

Full live execution outputs and server logs are documented in [`docs/api-testing.md`](./docs/api-testing.md).

## 14. Sample Demonstration Data & Synthetic Data Rules

> **Synthetic Data Policy (Mandatory):**
> All card numbers, cardholder names, test PINs, balances, and request/response payloads in this repository (including [`docs/PayTabs-Golang-Transaction-Engine.postman_collection.json`](./docs/PayTabs-Golang-Transaction-Engine.postman_collection.json) and [`docs/api-testing.md`](./docs/api-testing.md)) are **100% synthetic, test-only fixtures**:
> - **Never use real card numbers or PII:** Do not test against or commit real PANs, real customer names, or live PINs.
> - **Never store, log, or return plaintext PINs:** `DefaultSeedCards` hashes test PINs via SHA-256 at startup (`models.Card.PINHash` carries `json:"-"`), verification uses `crypto/subtle.ConstantTimeCompare`, and HTTP logs mask card numbers (e.g., `****2345`).
> - **Ephemeral memory only:** All synthetic balances and transactions reside in `storage.MemoryStore` and reset whenever the server restarts.

At startup, `storage.DefaultSeedCards` populates the in-memory store with the following synthetic, test-only demonstration cards:

| Card Number (Synthetic) | Cardholder (Synthetic) | Test PIN (test-only) | Initial Balance | Status |
|---|---|---|---|---|
| `4123456789012345` | John Doe | `1234` | `1000` | `ACTIVE` |
| `4123456789019999` | Jane Smith | `5678` | `500` | `BLOCKED` |
| `4123456789010000` | Alice Brown | `4321` | `100` | `ACTIVE` |

## 15. Limitations

- **In-memory persistence:** Card balances and transaction histories reset to the seeded defaults whenever the server restarts.
- **Numeric representation:** Amounts and balances use `float64` with rounding (`roundAmount`) for POC simplicity rather than integer minor units or fixed-point decimals.
- **Unsalted SHA-256 PIN hashing:** Implemented per assessment specification using `crypto/subtle.ConstantTimeCompare`; production systems should use HSM-backed PIN blocks or salted key-derivation functions with lockout controls.
- **Transaction history scope:** Validly structured requests reaching card processing (successes and card/PIN/status/balance failures) are logged in transaction history; malformed JSON and missing/invalid schema inputs are rejected prior to transaction creation.
- **GUI screenshots:** Live HTTP responses and server logs are recorded verbatim in [`docs/api-testing.md`](./docs/api-testing.md); Postman/desktop GUI screenshots can be placed in [`docs/screenshots/`](./docs/screenshots/) if captured manually.

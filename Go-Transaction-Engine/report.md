# Go Transaction Processing Engine — Test & Verification Report

**Report Date:** `2026-12-02`  
**Project Folder:** [`Go-Transaction-Engine/`](./)  
**Module & Runtime:** `paytabs-transaction-engine`, Go `go1.27.4 windows/amd64` (standard library only, zero external dependencies)

> **Verification Boundary:**  
> `go test -v -count=1 ./...`, `go vet ./...`, `go build -o server.exe ./cmd/server`, and all **15** live `curl.exe` HTTP checks against `server.exe` were **freshly executed on `2026-12-02`**.  
> `go test -race -count=1 ./...` was attempted on this Windows host and failed/blocked due to missing CGO/`gcc`. Visual `.png` screenshots in [`docs/screenshots/`](./docs/screenshots/README.md) are still missing on disk.

---

## 1. Summary of Build, Static Analysis & Test Runs

| Check / Command | Outcome | Observed Output / Notes |
|---|---|---|
| `go version` | **INFO** | `go version go1.27.4 windows/amd64` |
| `go test -v -count=1 ./...` | **PASS** | `ok paytabs-transaction-engine/tests 1.808s` (exit code `0`; **13** test functions + **4** subtests passed) |
| `go test -race -count=1 ./...` | **BLOCKED / FAIL** | Without CGO: `go: -race requires cgo; enable cgo by setting CGO_ENABLED=1` (exit `2`). With `CGO_ENABLED=1`: `cgo: C compiler "gcc" not found: executable file not found in %PATH%` (exit `1`) |
| `go vet ./...` | **PASS** | Exit code `0`, zero warnings |
| `go build -o server.exe ./cmd/server` | **PASS** | Exit code `0`, compiled `server.exe` (`9,961,472` bytes; deleted after live verification) |
| **Live REST API (`curl.exe` vs `server.exe`)** | **15 / 15 PASS** | All 3 endpoints verified (`POST /api/transaction`, `GET /api/card/balance/{cardNumber}`, `GET /api/card/transactions/{cardNumber}`) |
| **Postman Collection Validation** | **PASS** | [`docs/PayTabs-Golang-Transaction-Engine.postman_collection.json`](./docs/PayTabs-Golang-Transaction-Engine.postman_collection.json) valid v2.1.0 JSON with 11 requests |
| **GUI / Terminal `.png` Screenshots** | **MISSING** | 0 of 8 `.png` files present in [`docs/screenshots/`](./docs/screenshots/README.md) |

---

## 2. Automated Test Cases ([`tests/transaction_test.go`](./tests/transaction_test.go))

| # | Test Function / Subtest | Scenario Verified | Expected Behavior | Duration | Result |
|---:|---|---|---|---:|---|
| 1 | `TestPINHashingAndVerification` | `services.HashPIN` & `services.VerifyPIN` | 64-char SHA-256 hex digest; accepts matching PIN, rejects wrong & empty PINs | `0.00 s` | **PASS** |
| 2 | `TestTC01_ValidWithdrawal` | Withdraw `200`, then remaining `800` on `4123456789012345` | `200 OK`, `SUCCESS`, `respCode: "00"`, balance `800`, then `"balance":0` explicitly serialized | `0.01 s` | **PASS** |
| 3 | `TestTC02_ValidTopup` | Top-up `250` on `4123456789012345` | `200 OK`, `SUCCESS`, `respCode: "00"`, balance `1250` | `0.00 s` | **PASS** |
| 4 | `TestTC03_UnknownCard` | Non-existent card `9999999999999999` | `404 Not Found`, `FAILED`, `respCode: "05"`, `"Invalid card"` | `0.00 s` | **PASS** |
| 5 | `TestTC04_IncorrectPIN` | Wrong PIN `0000` on `4123456789012345` | `401 Unauthorized`, `FAILED`, `respCode: "06"`, `"Invalid PIN"`, balance `1000` unchanged | `0.00 s` | **PASS** |
| 6 | `TestTC05_InsufficientBalance` | Withdraw `1500` against `1000` balance | `422 Unprocessable Entity`, `FAILED`, `respCode: "99"`, `"Insufficient balance"`, balance `1000` unchanged | `0.00 s` | **PASS** |
| 7 | `TestTC06_BlockedCard` | Withdraw `50` on `BLOCKED` card `4123456789019999` | `403 Forbidden`, `FAILED`, `respCode: "07"`, `"Card is blocked"`, balance `500` unchanged | `0.00 s` | **PASS** |
| 8a | `TestTC07_TC08_TC09_ValidationFailures` / `unsupported_transaction_type` | `type: "transfer"` | `400 Bad Request`, `FAILED`, `respCode: "12"`, balance `1000` unchanged | `0.00 s` | **PASS** |
| 8b | `TestTC07_TC08_TC09_ValidationFailures` / `zero_amount` | `amount: 0` | `400 Bad Request`, `FAILED`, `respCode: "13"`, balance `1000` unchanged | `0.00 s` | **PASS** |
| 8c | `TestTC07_TC08_TC09_ValidationFailures` / `negative_amount` | `amount: -25` | `400 Bad Request`, `FAILED`, `respCode: "13"`, balance `1000` unchanged | `0.00 s` | **PASS** |
| 8d | `TestTC07_TC08_TC09_ValidationFailures` / `missing_pin` | `pin: ""` | `400 Bad Request`, `FAILED`, `respCode: "10"`, balance `1000` unchanged | `0.00 s` | **PASS** |
| 9 | `TestTC10_MalformedJSON` | Truncated JSON, unknown field (`DisallowUnknownFields`), trailing JSON object | `400 Bad Request`, `FAILED`, `respCode: "11"`, balance `1000` unchanged | `0.00 s` | **PASS** |
| 10 | `TestTC11_TC12_BalanceEndpoint` | `GET /api/card/balance/{cardNumber}` for valid & unknown cards | `200 OK` (`balance: 1000`, `ACTIVE`) and `404 Not Found` (`respCode: "05"`) | `0.00 s` | **PASS** |
| 11 | `TestTC13_TransactionHistoryEndpoint` | Empty array (`4123456789010000`), 4 mixed `SUCCESS`/`FAILED` records (`4123456789012345`), unknown card | `200 OK` (`[]` and 4 valid records with ID & timestamp) and `404 Not Found` (`05`) | `0.00 s` | **PASS** |
| 12 | `TestTC14_NoSecretsExposedInResponsesOrLogs` | Inspects HTTP responses and `log` buffer across all 3 endpoints | Plaintext PIN, SHA-256 hash, `"pinHash"`, `"PINHash"`, `"pin"` absent | `0.00 s` | **PASS** |
| 13 | `TestConcurrentWithdrawalsPreventDoubleSpend` | 20 concurrent `100` withdrawals against `1000` balance | Exactly 10 `SUCCESS` (`00`), 10 `FAILED` (`99`), final balance `0`, 20 logged transactions | `0.00 s` | **PASS** |

---

## 3. Live REST API Verification (`server.exe` on `http://127.0.0.1:8080`)

Executed sequentially against [`storage.DefaultSeedCards`](./internal/storage/memory_store.go):
- `4123456789012345` — John Doe, test-only PIN `1234`, initial balance `1000`, `ACTIVE`
- `4123456789019999` — Jane Smith, test-only PIN `5678`, initial balance `500`, `BLOCKED`
- `4123456789010000` — Alice Brown, test-only PIN `4321`, initial balance `100`, `ACTIVE`

| # | Method & Path | Request Scenario | HTTP Status | Observed JSON Response | Result |
|---:|---|---|---:|---|---|
| 1 | `GET /api/card/balance/4123456789012345` | Initial balance lookup | `200` | `{"cardNumber":"4123456789012345","balance":1000,"status":"ACTIVE"}` | **PASS** |
| 2 | `POST /api/transaction` | Withdraw `200` (PIN `1234`) | `200` | `{"status":"SUCCESS","respCode":"00","balance":800}` | **PASS** |
| 3 | `POST /api/transaction` | Top-up `150` (PIN `1234`) | `200` | `{"status":"SUCCESS","respCode":"00","balance":950}` | **PASS** |
| 4 | `POST /api/transaction` | Wrong PIN `0000` | `401` | `{"status":"FAILED","respCode":"06","message":"Invalid PIN"}` | **PASS** |
| 5 | `POST /api/transaction` | Unknown card `9999999999999999` | `404` | `{"status":"FAILED","respCode":"05","message":"Invalid card"}` | **PASS** |
| 6 | `POST /api/transaction` | Withdraw `5000` (> `950`) | `422` | `{"status":"FAILED","respCode":"99","message":"Insufficient balance"}` | **PASS** |
| 7 | `POST /api/transaction` | Blocked card `4123456789019999` (PIN `5678`) | `403` | `{"status":"FAILED","respCode":"07","message":"Card is blocked"}` | **PASS** |
| 8 | `POST /api/transaction` | Invalid type `"transfer"` | `400` | `{"status":"FAILED","respCode":"12","message":"Invalid transaction type; must be withdraw or topup"}` | **PASS** |
| 9 | `POST /api/transaction` | Zero amount (`0`) | `400` | `{"status":"FAILED","respCode":"13","message":"Amount must be greater than zero"}` | **PASS** |
| 10 | `POST /api/transaction` | Malformed JSON (`{"cardNumber":"4123456789012345","pin":`) | `400` | `{"status":"FAILED","respCode":"11","message":"Malformed JSON request"}` | **PASS** |
| 11 | `GET /api/card/balance/4123456789012345` | Confirm balance preserved across failures | `200` | `{"cardNumber":"4123456789012345","balance":950,"status":"ACTIVE"}` | **PASS** |
| 12 | `GET /api/card/transactions/4123456789012345` | Transaction history retrieval | `200` | Returned 4 records (`withdraw 200 SUCCESS`, `topup 150 SUCCESS`, `withdraw 50 FAILED`, `withdraw 5000 FAILED`) | **PASS** |
| 13 | `GET /api/card/balance/9999999999999999` | Unknown card balance lookup | `404` | `{"status":"FAILED","respCode":"05","message":"Invalid card"}` | **PASS** |
| 14 | `GET /api/card/transactions/4123456789010000` | Valid card with no transactions | `200` | `{"cardNumber":"4123456789010000","transactions":[]}` | **PASS** |
| 15 | `GET /api/card/transactions/9999999999999999` | Unknown card history lookup | `404` | `{"status":"FAILED","respCode":"05","message":"Invalid card"}` | **PASS** |

### 3.1 Observed Server Logs & Secret Hygiene

Live server stdout/stderr emitted only masked card numbers (`card=****2345`, `card=****9999`), `type`, `status`, and `respCode`:
```text
transaction processed card=****2345 type=withdraw status=SUCCESS respCode=00
transaction processed card=****2345 type=topup status=SUCCESS respCode=00
transaction processed card=****2345 type=withdraw status=FAILED respCode=06
transaction processed card=****9999 type=withdraw status=FAILED respCode=05
transaction processed card=****2345 type=withdraw status=FAILED respCode=99
transaction processed card=****9999 type=withdraw status=FAILED respCode=07
transaction processed card=****2345 type=transfer status=FAILED respCode=12
transaction processed card=****2345 type=withdraw status=FAILED respCode=13
```
Plaintext PINs are never stored (`models.Card.PINHash` with `json:"-"`), never returned, and never logged; PIN verification uses `crypto/subtle.ConstantTimeCompare`.

---

## 4. Postman Collection & Screenshot Checklist

- **Postman Collection:** [`docs/PayTabs-Golang-Transaction-Engine.postman_collection.json`](./docs/PayTabs-Golang-Transaction-Engine.postman_collection.json) parsed as valid v2.1.0 JSON with 11 requests matching live API behavior. *(Minor note: item #7 hardcodes `4123456789019999` instead of `{{blockedCard}}`; cases `10`, `11`, and unknown-card transaction history are verified via automated tests and cURL.)*
- **Missing Screenshots Checklist** (target folder: [`docs/screenshots/`](./docs/screenshots/README.md)):
  - [ ] `01-get-balance.png` — `GET /api/card/balance/4123456789012345` (`200 OK`, balance `1000`)
  - [ ] `02-post-withdrawal-success.png` — `POST /api/transaction` withdraw `200` (`200 OK`, `respCode: "00"`, `balance: 800`)
  - [ ] `03-post-topup-success.png` — `POST /api/transaction` top-up `150` (`200 OK`, `respCode: "00"`, `balance: 950`)
  - [ ] `04-get-transactions-history.png` — `GET /api/card/transactions/4123456789012345` (`200 OK`)
  - [ ] `05-post-invalid-pin.png` — `POST /api/transaction` wrong PIN (`401`, `respCode: "06"`)
  - [ ] `06-post-invalid-card.png` — `POST /api/transaction` unknown card (`404`, `respCode: "05"`)
  - [ ] `07-post-insufficient-balance.png` — `POST /api/transaction` withdraw `5000` (`422`, `respCode: "99"`)
  - [ ] `08-go-test-vet-build.png` — Terminal output showing `go test`, `go vet`, and `go build` passing

---

## 5. Pending Next Actions

1. Run `go test -race -count=1 ./...` on Linux/CI or Windows with `gcc` installed to verify the race detector passes cleanly.
2. Capture and save the 8 `.png` screenshots listed above in `docs/screenshots/`.

# Automated Test & Build Results — Go Transaction Processing Engine

**Date:** 2026-12-02  
**Go Version:** `go version go1.27.4 windows/amd64`  
**Module:** `paytabs-transaction-engine` (standard library only)

---

## 1. Test Coverage Matrix (`tests/transaction_test.go`)

| Test Function | Scenario Covered | Expected Result | Status |
|---|---|---|---|
| `TestPINHashingAndVerification` | SHA-256 hashing & constant-time verification | Matches valid PIN, rejects wrong/empty PIN | PASS |
| `TestTC01_ValidWithdrawal` | Valid withdrawal & zero-balance serialization | `200 OK`, `respCode: "00"`, balance updated | PASS |
| `TestTC02_ValidTopup` | Valid top-up transaction | `200 OK`, `respCode: "00"`, balance increased | PASS |
| `TestTC03_UnknownCard` | Non-existent card number | `404 Not Found`, `respCode: "05"` | PASS |
| `TestTC04_IncorrectPIN` | Wrong PIN & balance preservation | `401 Unauthorized`, `respCode: "06"`, balance unchanged | PASS |
| `TestTC05_InsufficientBalance` | Withdrawal > balance & balance preservation | `422 Unprocessable Entity`, `respCode: "99"`, balance unchanged | PASS |
| `TestTC06_BlockedCard` | Transaction on `BLOCKED` card | `403 Forbidden`, `respCode: "07"`, balance unchanged | PASS |
| `TestTC07_TC08_TC09_ValidationFailures` | Invalid type (`12`), zero/negative amount (`13`), missing PIN (`10`) | `400 Bad Request`, balance unchanged | PASS |
| `TestTC10_MalformedJSON` | Truncated JSON, unknown fields, trailing JSON | `400 Bad Request`, `respCode: "11"`, balance unchanged | PASS |
| `TestTC11_TC12_BalanceEndpoint` | Balance lookup for valid & unknown cards | `200 OK` / `404 Not Found` (`05`) | PASS |
| `TestTC13_TransactionHistoryEndpoint` | Empty array for new card, mixed `SUCCESS`/`FAILED` history, unknown card `404` | `200 OK` / `404 Not Found` (`05`) | PASS |
| `TestTC14_NoSecretsExposedInResponsesOrLogs` | Plaintext PIN and SHA-256 PIN hash absent from API responses and logs | No secret leakage | PASS |
| `TestConcurrentWithdrawalsPreventDoubleSpend` | 20 concurrent `100` withdrawals against `1000` balance | Exactly 10 `SUCCESS` (`00`), 10 `FAILED` (`99`), final balance `0`, 20 logged transactions | PASS |

---

## 2. Command Outputs

### `go test -v ./...`
```text
?   	paytabs-transaction-engine/cmd/server	[no test files]
?   	paytabs-transaction-engine/internal/handlers	[no test files]
?   	paytabs-transaction-engine/internal/models	[no test files]
?   	paytabs-transaction-engine/internal/services	[no test files]
?   	paytabs-transaction-engine/internal/storage	[no test files]
=== RUN   TestPINHashingAndVerification
--- PASS: TestPINHashingAndVerification (0.00s)
=== RUN   TestTC01_ValidWithdrawal
--- PASS: TestTC01_ValidWithdrawal (0.00s)
=== RUN   TestTC02_ValidTopup
--- PASS: TestTC02_ValidTopup (0.00s)
=== RUN   TestTC03_UnknownCard
--- PASS: TestTC03_UnknownCard (0.00s)
=== RUN   TestTC04_IncorrectPIN
--- PASS: TestTC04_IncorrectPIN (0.00s)
=== RUN   TestTC05_InsufficientBalance
--- PASS: TestTC05_InsufficientBalance (0.00s)
=== RUN   TestTC06_BlockedCard
--- PASS: TestTC06_BlockedCard (0.00s)
=== RUN   TestTC07_TC08_TC09_ValidationFailures
=== RUN   TestTC07_TC08_TC09_ValidationFailures/unsupported_transaction_type
=== RUN   TestTC07_TC08_TC09_ValidationFailures/zero_amount
=== RUN   TestTC07_TC08_TC09_ValidationFailures/negative_amount
=== RUN   TestTC07_TC08_TC09_ValidationFailures/missing_pin
--- PASS: TestTC07_TC08_TC09_ValidationFailures (0.00s)
=== RUN   TestTC10_MalformedJSON
--- PASS: TestTC10_MalformedJSON (0.00s)
=== RUN   TestTC11_TC12_BalanceEndpoint
--- PASS: TestTC11_TC12_BalanceEndpoint (0.00s)
=== RUN   TestTC13_TransactionHistoryEndpoint
--- PASS: TestTC13_TransactionHistoryEndpoint (0.00s)
=== RUN   TestTC14_NoSecretsExposedInResponsesOrLogs
--- PASS: TestTC14_NoSecretsExposedInResponsesOrLogs (0.00s)
=== RUN   TestConcurrentWithdrawalsPreventDoubleSpend
--- PASS: TestConcurrentWithdrawalsPreventDoubleSpend (0.00s)
PASS
ok  	paytabs-transaction-engine/tests	(0 exit)
```

### `go vet ./...`
- Exited with code `0` (no warnings or issues).

### `go build ./cmd/server`
- Exited with code `0` (cleanly compiled `server.exe`, `9,961,472` bytes; compiled binary removed afterwards to keep the repository free of generated artefacts).

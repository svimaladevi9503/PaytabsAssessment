# Live API Testing Report — Go Transaction Processing Engine

**Environment:** Windows 11 (`go1.27.4`), local server started with `go run ./cmd/server` on `http://localhost:8080`  
**Seeded Synthetic Cards:**
- `4123456789012345` — John Doe, test-only PIN `1234`, initial balance `1000`, status `ACTIVE`
- `4123456789019999` — Jane Smith, test-only PIN `5678`, initial balance `500`, status `BLOCKED`
- `4123456789010000` — Alice Brown, test-only PIN `4321`, initial balance `100`, status `ACTIVE`

**Postman Collection:** [`PayTabs-Golang-Transaction-Engine.postman_collection.json`](./PayTabs-Golang-Transaction-Engine.postman_collection.json)

---

## Live cURL Execution Results

All requests below were executed sequentially against the running server on `http://localhost:8080`.

### 1. GET Initial Balance
```bash
curl http://localhost:8080/api/card/balance/4123456789012345
```
**HTTP `200 OK`**
```json
{"cardNumber":"4123456789012345","balance":1000,"status":"ACTIVE"}
```

---

### 2. POST Withdrawal (Success — `00`)
```bash
curl -X POST http://localhost:8080/api/transaction \
  -H "Content-Type: application/json" \
  -d '{"cardNumber":"4123456789012345","pin":"1234","type":"withdraw","amount":200}'
```
**HTTP `200 OK`**
```json
{"status":"SUCCESS","respCode":"00","balance":800}
```

---

### 3. POST Top-up (Success — `00`)
```bash
curl -X POST http://localhost:8080/api/transaction \
  -H "Content-Type: application/json" \
  -d '{"cardNumber":"4123456789012345","pin":"1234","type":"topup","amount":150}'
```
**HTTP `200 OK`**
```json
{"status":"SUCCESS","respCode":"00","balance":950}
```

---

### 4. POST Invalid PIN (Failed — `06`)
```bash
curl -X POST http://localhost:8080/api/transaction \
  -H "Content-Type: application/json" \
  -d '{"cardNumber":"4123456789012345","pin":"0000","type":"withdraw","amount":50}'
```
**HTTP `401 Unauthorized`**
```json
{"status":"FAILED","respCode":"06","message":"Invalid PIN"}
```

---

### 5. POST Invalid Card (Failed — `05`)
```bash
curl -X POST http://localhost:8080/api/transaction \
  -H "Content-Type: application/json" \
  -d '{"cardNumber":"9999999999999999","pin":"1234","type":"withdraw","amount":50}'
```
**HTTP `404 Not Found`**
```json
{"status":"FAILED","respCode":"05","message":"Invalid card"}
```

---

### 6. POST Insufficient Balance (Failed — `99`)
```bash
curl -X POST http://localhost:8080/api/transaction \
  -H "Content-Type: application/json" \
  -d '{"cardNumber":"4123456789012345","pin":"1234","type":"withdraw","amount":5000}'
```
**HTTP `422 Unprocessable Entity`**
```json
{"status":"FAILED","respCode":"99","message":"Insufficient balance"}
```

---

### 7. POST Blocked Card (Failed — `07`)
```bash
curl -X POST http://localhost:8080/api/transaction \
  -H "Content-Type: application/json" \
  -d '{"cardNumber":"4123456789019999","pin":"5678","type":"withdraw","amount":50}'
```
**HTTP `403 Forbidden`**
```json
{"status":"FAILED","respCode":"07","message":"Card is blocked"}
```

---

### 8. POST Invalid Transaction Type (Failed — `12`)
```bash
curl -X POST http://localhost:8080/api/transaction \
  -H "Content-Type: application/json" \
  -d '{"cardNumber":"4123456789012345","pin":"1234","type":"transfer","amount":50}'
```
**HTTP `400 Bad Request`**
```json
{"status":"FAILED","respCode":"12","message":"Invalid transaction type; must be withdraw or topup"}
```

---

### 9. POST Zero Amount (Failed — `13`)
```bash
curl -X POST http://localhost:8080/api/transaction \
  -H "Content-Type: application/json" \
  -d '{"cardNumber":"4123456789012345","pin":"1234","type":"withdraw","amount":0}'
```
**HTTP `400 Bad Request`**
```json
{"status":"FAILED","respCode":"13","message":"Amount must be greater than zero"}
```

---

### 10. POST Malformed JSON (Failed — `11`)
```bash
curl -X POST http://localhost:8080/api/transaction \
  -H "Content-Type: application/json" \
  -d '{"cardNumber":"4123456789012345","pin":'
```
**HTTP `400 Bad Request`**
```json
{"status":"FAILED","respCode":"11","message":"Malformed JSON request"}
```

---

### 11. GET Balance After Transactions (Balance Preservation Verified)
```bash
curl http://localhost:8080/api/card/balance/4123456789012345
```
**HTTP `200 OK`**
```json
{"cardNumber":"4123456789012345","balance":950,"status":"ACTIVE"}
```
Balance remained `950` (`1000 - 200 + 150`) across all failed attempts (`06`, `99`, `12`, `13`, `11`).

---

### 12. GET Transaction History
```bash
curl http://localhost:8080/api/card/transactions/4123456789012345
```
**HTTP `200 OK`**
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
    },
    {
      "transactionId": "txn-872f1a88711a062940c2711d",
      "cardNumber": "4123456789012345",
      "type": "topup",
      "amount": 150,
      "status": "SUCCESS",
      "timestamp": "2026-12-01T21:35:19.8357778Z"
    },
    {
      "transactionId": "txn-937f53125bdcb2328222a9ef",
      "cardNumber": "4123456789012345",
      "type": "withdraw",
      "amount": 50,
      "status": "FAILED",
      "timestamp": "2026-12-01T21:35:19.9305347Z"
    },
    {
      "transactionId": "txn-17f45a841bfce6a8e9e85dda",
      "cardNumber": "4123456789012345",
      "type": "withdraw",
      "amount": 5000,
      "status": "FAILED",
      "timestamp": "2026-12-01T21:35:20.1053687Z"
    }
  ]
}
```

---

### 13. GET Unknown Card Balance (Failed — `05`)
```bash
curl http://localhost:8080/api/card/balance/9999999999999999
```
**HTTP `404 Not Found`**
```json
{"status":"FAILED","respCode":"05","message":"Invalid card"}
```

---

## Observed Server Logs (Masked Card Numbers, Zero Secrets)

```text
2026/12/02 03:05:18 Go Transaction Processing Engine listening on http://localhost:8080
2026/12/02 03:05:19 transaction processed card=****2345 type=withdraw status=SUCCESS respCode=00
2026/12/02 03:05:19 transaction processed card=****2345 type=topup status=SUCCESS respCode=00
2026/12/02 03:05:19 transaction processed card=****2345 type=withdraw status=FAILED respCode=06
2026/12/02 03:05:20 transaction processed card=****9999 type=withdraw status=FAILED respCode=05
2026/12/02 03:05:20 transaction processed card=****2345 type=withdraw status=FAILED respCode=99
2026/12/02 03:05:20 transaction processed card=****9999 type=withdraw status=FAILED respCode=07
2026/12/02 03:05:20 transaction processed card=****2345 type=transfer status=FAILED respCode=12
2026/12/02 03:05:20 transaction processed card=****2345 type=withdraw status=FAILED respCode=13
```

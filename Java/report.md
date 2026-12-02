# Java Banking POC — Test & Verification Report

**Report Date:** `2026-12-02`  
**Project Folder:** [`Java/`](./)  
**Framework & Runtime:** Java `17` (Eclipse Temurin `17.0.21.1`), Spring Boot `4.0.0`, Apache Maven `3.10.2` (Wrapper), H2 In-Memory DB (`2.4.240`), Spring Security, Thymeleaf, JUnit 5 / Mockito / MockMvc

> **Verification Boundary:**  
> All **20** automated Maven Surefire tests (`.\mvnw.cmd --batch-mode clean test`) and **17** live HTTP endpoint smoke checks (`.\mvnw.cmd spring-boot:run` + `curl.exe`) documented below were **freshly executed on `2026-12-02`** against the current codebase. Credentialed interactive browser UI flows were **NOT RUN** in this session (though mocked via Spring Security `MockMvc` in `DashboardSecurityTest`).

---

## 1. Summary of Test Results

| Verification Layer | Command / Tool | Executed Cases | Passed | Failed / Errors | Status |
|---|---|---:|---:|---:|---|
| **Automated Unit, Routing, Security & Context Tests** | `.\mvnw.cmd --batch-mode clean test` | 20 | 20 | 0 | **PASS** (`BUILD SUCCESS`, `37.934 s`) |
| **Live Spring Boot HTTP API & Redirect Checks** | `.\mvnw.cmd spring-boot:run` + `curl.exe` | 17 | 17 | 0 | **PASS** |
| **Interactive Credentialed Browser UI Session** | Manual Browser | — | — | — | **NOT RUN** *(existing evidence in [`docs/Java based Paytabs POC Dashboard documentation.docx`](./docs/Java%20based%20Paytabs%20POC%20Dashboard%20documentation.docx))* |
| **API Security Hardening Patch** | `Java-API-Security-Hardening.patch` | — | — | — | **NOT PRESENT** in repository |

---

## 2. Automated Test Suite (`.\mvnw.cmd --batch-mode clean test`)

- **JDK Verified:** `openjdk version "17.0.21.1"` (`C:\Program Files\Eclipse Adoptium\jdk-17.0.21.10002-hotspot`)
- **Maven Wrapper Verified:** `Apache Maven 3.10.2`
- **Compilation:** 20 main `.java` source files and 5 test `.java` files compiled cleanly with `javac [debug parameters release 17]`.

### 2.1 Detailed Automated Test Cases (20 / 20 Passing)

| # | Test Class | Test Case Method | What It Verifies | Duration | Result |
|---:|---|---|---|---:|---|
| 1 | [`DashboardSecurityTest`](./src/test/java/com/paytabs/banking/DashboardSecurityTest.java) | `adminCanAccessAdminDashboardAndViewAllRecords` | `ROLE_ADMIN` gets `HTTP 200`, `admin-dashboard` view, and `transactions` model attribute | `0.062 s` | **PASS** |
| 2 | `DashboardSecurityTest` | `customerCannotAccessAdminDashboard` | `ROLE_CUSTOMER` gets `HTTP 403 Forbidden` on `GET /admin` | `0.212 s` | **PASS** |
| 3 | `DashboardSecurityTest` | `customerCanAccessOwnDashboardData` | `ROLE_CUSTOMER` gets `HTTP 200`, `customer-dashboard` view, `card` & `transactions` attributes | `0.810 s` | **PASS** |
| 4 | `DashboardSecurityTest` | `adminCannotAccessCustomerDashboard` | `ROLE_ADMIN` gets `HTTP 403 Forbidden` on `GET /customer` | `0.035 s` | **PASS** |
| 5 | `DashboardSecurityTest` | `customerCanInitiateTopupAndIsRedirected` | Authenticated `POST /customer/topup` with CSRF delegates to `TransactionRoutingService` and returns `302 -> /customer` | `0.192 s` | **PASS** |
| 6 | `DashboardSecurityTest` | `anonymousUserCannotAccessProtectedDashboards` | Unauthenticated `GET /admin` and `GET /customer` return `302` redirect | `0.030 s` | **PASS** |
| 7 | [`PayTabsBankingPocApplicationTests`](./src/test/java/com/paytabs/banking/PayTabsBankingPocApplicationTests.java) | `contextLoads` | Full Spring Boot `4.0.0` context startup, Hibernate `7.1.8.Final`, HikariCP, H2 `jdbc:h2:mem:paytabsdb`, JPA repositories | `0.040 s` *(suite `11.348 s`)* | **PASS** |
| 8 | [`PinHashServiceTest`](./src/test/java/com/paytabs/banking/PinHashServiceTest.java) | `hashesPinConsistently` | Deterministic SHA-256 hex digest; hashed value does not equal plaintext PIN | `0.022 s` | **PASS** |
| 9 | `PinHashServiceTest` | `verifiesAndRejectsPins` | `matches()` returns `true` for valid PIN and `false` for wrong PIN | `0.040 s` | **PASS** |
| 10 | [`TransactionProcessingServiceTest`](./src/test/java/com/paytabs/banking/TransactionProcessingServiceTest.java) | `successfulWithdrawalUpdatesBalanceAndCreatesRecord` | Withdraw `50.00` from `100.00` -> `SUCCESS`, balance `50.00`, card & transaction persisted | `0.012 s` | **PASS** |
| 11 | `TransactionProcessingServiceTest` | `successfulTopupUpdatesBalanceAndCreatesRecord` | Top-up `25.50` on `100.00` -> `SUCCESS`, balance `125.50`, card & transaction persisted | `0.012 s` | **PASS** |
| 12 | `TransactionProcessingServiceTest` | `invalidCardDoesNotChangeBalanceOrCreateSuccessRecord` | Non-existent card `9999999999999999` -> `FAILED`, card not saved, failed transaction logged | `0.018 s` | **PASS** |
| 13 | `TransactionProcessingServiceTest` | `incorrectPinDoesNotChangeBalance` | Wrong PIN -> `FAILED`, balance preserved at `100.00`, card not saved, failed transaction logged | `0.011 s` | **PASS** |
| 14 | `TransactionProcessingServiceTest` | `insufficientBalanceDoesNotChangeBalance` | Withdraw `11.00` from `10.00` -> `FAILED`, balance preserved at `10.00`, failed transaction logged | `0.132 s` | **PASS** |
| 15 | `TransactionProcessingServiceTest` | `blockedCardDoesNotChangeBalance` | `CardStatus.BLOCKED` -> `FAILED`, balance preserved at `100.00`, failed transaction logged | `0.020 s` | **PASS** |
| 16 | `TransactionProcessingServiceTest` | `invalidTransactionTypeDoesNotChangeBalance` | Unsupported type `REFUND` -> `FAILED`, balance preserved at `100.00`, card not saved | `0.010 s` | **PASS** |
| 17 | `TransactionProcessingServiceTest` | `zeroAmountDoesNotChangeBalance` | Amount `0.00` -> `FAILED`, balance preserved at `100.00`, card not saved | `0.010 s` | **PASS** |
| 18 | `TransactionProcessingServiceTest` | `negativeAmountDoesNotChangeBalance` | Amount `-1.00` -> `FAILED`, balance preserved at `100.00`, card not saved | `0.010 s` | **PASS** |
| 19 | [`TransactionRoutingTest`](./src/test/java/com/paytabs/banking/TransactionRoutingTest.java) | `rejectsUnsupportedCardRange` | Non-`4*` prefix (`5000000000000001`) rejected with `FAILED` and `"Card range not supported"` | `0.002 s` | **PASS** |
| 20 | `TransactionRoutingTest` | `rejectsInvalidAmount` | Zero amount on routing layer rejected with `"Amount must be greater than zero"` | `0.002 s` | **PASS** |

---

## 3. Live HTTP Endpoint Smoke Tests (`spring-boot:run` + `curl.exe`)

Executed sequentially against the live application on `http://127.0.0.1:8080` using the synthetic seed data initialized by [`DataInitializer.java`](./src/main/java/com/paytabs/banking/config/DataInitializer.java):
- `4123456789012345` — John Doe, PIN `1234`, opening balance `1000.00`, `ACTIVE` (`4*` supported)
- `4234567890123456` — Jane Doe, PIN `5678`, opening balance `2500.00`, `ACTIVE` (`4*` supported)
- `5123456789012345` — Alex Smith, PIN `1234`, opening balance `1500.00`, `ACTIVE` (`5*` unsupported by System 1 routing)

| # | Method & Path | Request Payload / Condition | HTTP Status | Observed Response | Result |
|---:|---|---|---:|---|---|
| 1 | `GET /login` | Public login page | `200` | HTML login page returned | **PASS** |
| 2 | `GET /api/card/balance/4123456789012345` | Initial balance lookup | `200` | `{"balance":1000.00,"cardNumber":"4123456789012345"}` | **PASS** |
| 3 | `POST /transaction` | `4123456789012345`, PIN `1234`, `withdraw`, `50` | `200` | `{"status":"SUCCESS","respCode":"00","message":"Transaction processed","balance":950.00}` | **PASS** |
| 4 | `POST /transaction` | `4123456789012345`, PIN `1234`, `topup`, `500` | `200` | `{"status":"SUCCESS","respCode":"00","message":"Transaction processed","balance":1450.00}` | **PASS** |
| 5 | `POST /transaction` | `5123456789012345`, PIN `1234`, `withdraw`, `100` (`5*` range) | `200` | `{"status":"FAILED","respCode":"08","message":"Card range not supported","balance":null}` | **PASS** |
| 6 | `POST /transaction` | `4123456789012345`, wrong PIN `0000`, `withdraw`, `50` | `200` | `{"status":"FAILED","respCode":"06","message":"Invalid PIN","balance":1450.00}` | **PASS** |
| 7 | `POST /transaction` | `4123456789012345`, PIN `1234`, `withdraw`, `999999` | `200` | `{"status":"FAILED","respCode":"99","message":"Insufficient balance","balance":1450.00}` | **PASS** |
| 8 | `POST /transaction` | `4123456789012345`, PIN `1234`, `transfer`, `50` | `200` | `{"status":"FAILED","respCode":"03","message":"Unsupported transaction type","balance":null}` | **PASS** |
| 9 | `POST /transaction` | `4123456789012345`, PIN `1234`, `withdraw`, `0` | `200` | `{"status":"FAILED","respCode":"04","message":"Amount must be greater than zero","balance":null}` | **PASS** |
| 10 | `POST /transaction` | Blank `cardNumber` (`""`) | `200` | `{"status":"FAILED","respCode":"01","message":"Card number is required","balance":null}` | **PASS** |
| 11 | `POST /transaction` | Blank `pin` (`""`) | `200` | `{"status":"FAILED","respCode":"02","message":"PIN is required","balance":null}` | **PASS** |
| 12 | `POST /process` | Direct System 2 call on `5123456789012345`, `withdraw`, `100` | `200` | `{"status":"SUCCESS","respCode":"00","message":"Transaction processed","balance":1400.00}` | **PASS** |
| 13 | `POST /process` | Unknown card `9999999999999999` | `200` | `{"status":"FAILED","respCode":"05","message":"Invalid card","balance":null}` | **PASS** |
| 14 | `GET /api/card/balance/4123456789012345` | Confirm failed attempts preserved balance | `200` | `{"balance":1450.00,"cardNumber":"4123456789012345"}` | **PASS** |
| 15 | `GET /api/card/balance/9999999999999999` | Unknown card lookup | `404` | `{"message":"Invalid card"}` | **PASS** |
| 16 | `GET /api/card/transactions/4123456789012345` | Transaction history ordered descending by timestamp | `200` | 4 records returned (`FAILED 999999.00`, `FAILED 50.00`, `TOPUP 500.00`, `WITHDRAW 50.00`) | **PASS** |
| 17 | `GET /admin` & `GET /customer` | Anonymous access without login session | `302` | Both return `HTTP 302` redirect to login | **PASS** |

---

## 4. Response Code Verification Matrix

| `respCode` | Meaning | Automated Test Coverage | Live HTTP Verification |
|---|---|---|---|
| `00` | Transaction processed (`SUCCESS`) | `TransactionProcessingServiceTest` | `POST /transaction` & `POST /process` (`HTTP 200`) |
| `01` | Card number is required | — | `POST /transaction` (`HTTP 200`) |
| `02` | PIN is required | — | `POST /transaction` (`HTTP 200`) |
| `03` | Unsupported transaction type | `TransactionProcessingServiceTest` | `POST /transaction` (`HTTP 200`) |
| `04` | Amount must be greater than zero | `TransactionProcessingServiceTest`, `TransactionRoutingTest` | `POST /transaction` (`HTTP 200`) |
| `05` | Invalid card | `TransactionProcessingServiceTest` | `POST /process` (`HTTP 200`) & `GET /api/card/balance/...` (`HTTP 404`) |
| `06` | Invalid PIN | `TransactionProcessingServiceTest` | `POST /transaction` (`HTTP 200`) |
| `07` | Card is blocked | `TransactionProcessingServiceTest` *(Mockito unit test)* | *Not exercised live (`DataInitializer` seeds only `ACTIVE` cards)* |
| `08` | Card range not supported | `TransactionRoutingTest` | `POST /transaction` on `5123456789012345` (`HTTP 200`) |
| `99` | Insufficient balance | `TransactionProcessingServiceTest` | `POST /transaction` (`HTTP 200`) |

---

## 5. Findings, Scope Limitations & Pending Items

1. **Unused Empty File:** [`CardHolderPin.java`](./src/main/java/com/paytabs/banking/controller/CardHolderPin.java) contains only `public class CardHolderPin {}` and is unused.
2. **Demo Credentials & Open API Endpoints:** [`SecurityConfig.java`](./src/main/java/com/paytabs/banking/config/SecurityConfig.java) hardcodes demo users (`admin`/`admin123`, `john`/`1234`, `jane`/`5678`) and permits `/transaction`, `/process`, and `/api/card/**` without authentication (`Java-API-Security-Hardening.patch` is not present in the repo). [`README.md`](./README.md) should document the synthetic dashboard credentials or move them to environment properties.
3. **Unsalted SHA-256 PINs & In-Memory H2:** Implemented per assessment POC scope; H2 state resets on restart.
4. **Documentation Consistency:** [`docs/Java based Paytabs POC Dashboard documentation.docx`](./docs/Java%20based%20Paytabs%20POC%20Dashboard%20documentation.docx) includes 10 embedded UI/API/Maven screenshots (Figures 3–12), while [`docs/testing-report.md`](./docs/testing-report.md) marks credentialed live browser checks `NOT RUN` (still not run in this session).

# PayTabs Java Banking POC

## 1. Project Overview

A Spring Boot proof-of-concept banking application simulating a simplified banking system with two connected systems:
- **System 1 (Routing Layer):** Validates request fields and card-range routing rules (cards starting with `4` are routed to processing; unsupported ranges such as `5` are rejected).
- **System 2 (Processing Engine):** Verifies card existence, card status, and SHA-256-hashed PINs, updates account balances atomically in an in-memory H2 database, and records transaction history.

It also provides role-based Thymeleaf web dashboards for **Customer** and **Super Admin** users backed by Spring Security.

## 2. Assessment Objective

Demonstrate an end-to-end Java Spring Boot banking POC featuring:
- Two connected subsystems (routing and transaction processing)
- Card-range routing and validation
- SHA-256 PIN hashing and verification
- Support for `withdraw` and `topup` operations
- Balance and transaction-history REST APIs
- Role-based Customer and Super Admin dashboards
- Automated unit, routing, security, and context-loading tests

## 3. Technology Stack

- **Language & Runtime:** Java 17
- **Framework:** Spring Boot 4.0.0 (`spring-boot-starter-webmvc`, `spring-boot-starter-validation`)
- **Security:** Spring Security (`BCryptPasswordEncoder` for dashboard login; SHA-256 via `PinHashService` for card PIN verification)
- **Persistence:** Spring Data JPA + H2 In-Memory Database (`jdbc:h2:mem:paytabsdb`)
- **Frontend Templates:** Thymeleaf + `thymeleaf-extras-springsecurity6` + static CSS
- **Build Tool:** Maven + Maven Wrapper (`mvnw`, `mvnw.cmd`)
- **Testing:** JUnit 5, Mockito, Spring Security Test, MockMvc

## 4. Project Structure

```text
Java/
├── .mvn/
│   └── wrapper/maven-wrapper.properties
├── docs/
│   ├── future-enhancements/
│   │   ├── README.md
│   │   ├── customer-grievance-management.md
│   │   └── transaction-reliability.md
│   ├── Java based Paytabs POC Dashboard documentation.docx
│   └── testing-report.md
├── src/
│   ├── main/
│   │   ├── java/com/paytabs/banking/
│   │   │   ├── PayTabsBankingPocApplication.java
│   │   │   ├── config/
│   │   │   │   ├── DataInitializer.java
│   │   │   │   └── SecurityConfig.java
│   │   │   ├── controller/
│   │   │   │   ├── CardController.java
│   │   │   │   ├── CardHolderPin.java
│   │   │   │   ├── DashboardController.java
│   │   │   │   ├── ProcessingController.java
│   │   │   │   └── TransactionController.java
│   │   │   ├── dto/
│   │   │   │   ├── TransactionRequest.java
│   │   │   │   └── TransactionResponse.java
│   │   │   ├── enums/
│   │   │   │   ├── CardStatus.java
│   │   │   │   ├── TransactionStatus.java
│   │   │   │   └── TransactionType.java
│   │   │   ├── model/
│   │   │   │   ├── Card.java
│   │   │   │   └── Transaction.java
│   │   │   ├── repository/
│   │   │   │   ├── CardRepository.java
│   │   │   │   └── TransactionRepository.java
│   │   │   └── service/
│   │   │       ├── PinHashService.java
│   │   │       ├── TransactionProcessingService.java
│   │   │       └── TransactionRoutingService.java
│   │   └── resources/
│   │       ├── application.properties
│   │       ├── static/css/style.css
│   │       └── templates/
│   │           ├── admin-dashboard.html
│   │           ├── customer-dashboard.html
│   │           └── login.html
│   └── test/java/com/paytabs/banking/
│       ├── DashboardSecurityTest.java
│       ├── PayTabsBankingPocApplicationTests.java
│       ├── PinHashServiceTest.java
│       ├── TransactionProcessingServiceTest.java
│       └── TransactionRoutingTest.java
├── .gitattributes
├── .gitignore
├── mvnw
├── mvnw.cmd
├── pom.xml
└── README.md
```

## 5. Prerequisites

- **JDK 17** or later (verified with Eclipse Temurin OpenJDK `17.0.21.1`)
- Internet access on first build so Maven Wrapper can resolve dependencies

## 6. Installation Instructions

Navigate to the `Java/` assessment folder and verify the Maven Wrapper and JDK:

On Windows PowerShell:
```powershell
cd Java
$env:JAVA_HOME="C:\Program Files\Eclipse Adoptium\jdk-17.0.21.10002-hotspot"
$env:Path="$env:JAVA_HOME\bin;$env:Path"
java -version
.\mvnw.cmd -version
```

On macOS / Linux:
```bash
cd Java
java -version
./mvnw -version
```

## 7. Setup Instructions & Synthetic Demonstration Data

> **Synthetic Data Rules (Test-Only Fixtures):**
> All cards, cardholder names, PINs, balances, and dashboard accounts below are **synthetic, non-production POC fixtures**. Never enter, log, or commit real payment card numbers (PANs), real customer PII, or production credentials.

1. Default server and database settings live in [`src/main/resources/application.properties`](./src/main/resources/application.properties):
   - Port: `8080`
   - H2 JDBC URL: `jdbc:h2:mem:paytabsdb` (`username=sa`, empty password — local in-memory POC only; resets on every restart)
   - H2 Console path: `/h2-console`
2. Startup automatically seeds three **synthetic demonstration cards** via [`DataInitializer.java`](./src/main/java/com/paytabs/banking/config/DataInitializer.java) (test PINs are hashed with SHA-256 at startup):
   - `4123456789012345` — John Doe (synthetic), test-only PIN `1234`, initial balance `1000.00`, `ACTIVE`, supported range `4*`
   - `4234567890123456` — Jane Doe (synthetic), test-only PIN `5678`, initial balance `2500.00`, `ACTIVE`, supported range `4*`
   - `5123456789012345` — Alex Smith (synthetic), test-only PIN `1234`, initial balance `1500.00`, `ACTIVE`, unsupported routing range `5*`
3. Local-only **synthetic dashboard accounts** configured in [`SecurityConfig.java`](./src/main/java/com/paytabs/banking/config/SecurityConfig.java) (BCrypt-encoded at startup; intentionally omitted from [`login.html`](./src/main/resources/templates/login.html) to avoid on-screen credential disclosure):
   - `admin` / `admin123` — `ROLE_ADMIN` (Super Admin transaction log view)
   - `john` / `1234` — `ROLE_CUSTOMER` (mapped to synthetic card `4123456789012345` in [`DashboardController.java`](./src/main/java/com/paytabs/banking/controller/DashboardController.java))
   - `jane` / `5678` — `ROLE_CUSTOMER` (mapped to synthetic card `4234567890123456` in [`DashboardController.java`](./src/main/java/com/paytabs/banking/controller/DashboardController.java))
4. **Automated tests:** Unit and MockMvc tests in [`src/test/java/com/paytabs/banking/`](./src/test/java/com/paytabs/banking/) use isolated synthetic placeholders (`4000000000000001`, `synthetic-card-a`, `synthetic-pin-a`, `synthetic-admin`, `synthetic-customer`) rather than real or live account data.

## 8. Execution Commands

Start the Spring Boot application from the `Java/` directory:

On Windows PowerShell:
```powershell
.\mvnw.cmd spring-boot:run
```

On macOS / Linux:
```bash
./mvnw spring-boot:run
```

Once running:
- Web login portal: `http://localhost:8080/login`
- H2 database console: `http://localhost:8080/h2-console` (JDBC URL `jdbc:h2:mem:paytabsdb`, username `sa`, blank password)

## 9. API Endpoints & Request/Response Examples

| Method | Endpoint | Description |
|---|---|---|
| `POST` | `/transaction` | System 1 routing endpoint — validates input & card prefix `4`, then forwards to processing |
| `POST` | `/process` | System 2 direct processing endpoint — verifies card, status, PIN, and updates balance |
| `GET` | `/api/card/balance/{cardNumber}` | Returns current card balance (or `404` `{"message":"Invalid card"}`) |
| `GET` | `/api/card/transactions/{cardNumber}` | Returns transaction history ordered by timestamp descending |
| `GET` | `/login`, `/dashboard`, `/customer`, `/admin` | Spring Security login & role-protected Thymeleaf dashboards |
| `POST` | `/customer/topup` | Customer dashboard form endpoint delegating top-up to `TransactionRoutingService` |

### Response Codes Implemented

| Code | Status | Meaning |
|---|---|---|
| `00` | `SUCCESS` | Transaction processed |
| `01` | `FAILED` | Card number is required |
| `02` | `FAILED` | PIN is required |
| `03` | `FAILED` | Unsupported transaction type |
| `04` | `FAILED` | Amount must be greater than zero |
| `05` | `FAILED` | Invalid card |
| `06` | `FAILED` | Invalid PIN |
| `07` | `FAILED` | Card is blocked |
| `08` | `FAILED` | Card range not supported (non-`4*` card on `/transaction`) |
| `99` | `FAILED` | Insufficient balance |

### cURL Examples

**Withdrawal (Success):**
```bash
curl -X POST http://localhost:8080/transaction \
  -H "Content-Type: application/json" \
  -d '{"cardNumber":"4123456789012345","pin":"1234","type":"withdraw","amount":50}'
```

**Top-up (Success):**
```bash
curl -X POST http://localhost:8080/transaction \
  -H "Content-Type: application/json" \
  -d '{"cardNumber":"4123456789012345","pin":"1234","type":"topup","amount":500}'
```

**Unsupported Card Range (`5*`):**
```bash
curl -X POST http://localhost:8080/transaction \
  -H "Content-Type: application/json" \
  -d '{"cardNumber":"5123456789012345","pin":"1234","type":"withdraw","amount":100}'
```

**Balance & Transaction History:**
```bash
curl http://localhost:8080/api/card/balance/4123456789012345
curl http://localhost:8080/api/card/transactions/4123456789012345
```

## 10. Testing Instructions

Run the automated test suite from `Java/`:

```powershell
# Windows
.\mvnw.cmd test

# macOS / Linux
./mvnw test
```

Maven Surefire reports are written to `target/surefire-reports/`.

## 11. Expected Outputs

### Automated Test Results (Verified)
Running `.\mvnw.cmd test` executes **20 tests with 0 failures, 0 errors, and 0 skipped**:
- `DashboardSecurityTest` — 6 passed (admin/customer role separation, top-up redirect, anonymous redirect)
- `PayTabsBankingPocApplicationTests` — 1 passed (Spring Boot context & H2/JPA initialization)
- `PinHashServiceTest` — 2 passed (SHA-256 deterministic hashing & verification)
- `TransactionProcessingServiceTest` — 9 passed (withdrawal, top-up, invalid card, invalid PIN, insufficient funds, blocked card, invalid type, zero/negative amounts)
- `TransactionRoutingTest` — 2 passed (card range `5*` rejection, zero amount rejection)

### Sample API Output
Success (`POST /transaction` withdrawal of `50` on `4123456789012345`):
```json
{
  "status": "SUCCESS",
  "respCode": "00",
  "message": "Transaction processed",
  "balance": 950.00
}
```

Unsupported Card Range (`POST /transaction` on `5123456789012345`):
```json
{
  "status": "FAILED",
  "respCode": "08",
  "message": "Card range not supported",
  "balance": null
}
```

### Documentation & Screenshot Evidence
- Detailed walkthrough, API verification outputs, and **10 captured screenshots** (login, customer dashboard, top-up, Super Admin logs, Maven test pass, and cURL API outputs — Figures 3–12) are preserved in [`docs/Java based Paytabs POC Dashboard documentation.docx`](./docs/Java%20based%20Paytabs%20POC%20Dashboard%20documentation.docx).
- Detailed test scenario breakdown and findings are documented in [`docs/testing-report.md`](./docs/testing-report.md).

## 12. Limitations & Project Scope

- **In-memory persistence:** H2 resets on every application restart.
- **Unsalted SHA-256 PIN hashing:** Implemented per assessment specification; production systems should use salted KDFs or HSM-backed PIN blocks.
- **Direct API security:** `/transaction`, `/process`, and `/api/card/**` are permitted without authentication for local API testing per POC design.
- **Future enhancements:** Ideas in [`docs/future-enhancements/`](./docs/future-enhancements/README.md) are design proposals only and are not part of the implemented POC.

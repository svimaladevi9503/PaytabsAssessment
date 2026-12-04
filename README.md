# PayTabs Internship Hiring 2027 — Technical Assessments

This repository consolidates all three technical assessments for the **PayTabs Internship Hiring 2027** process into a single, structured repository with independent project folders, source code, documentation, and verification evidence.

> **Synthetic Data & Security Notice (Mandatory):**
> All card numbers, cardholder names, PINs, balances, transactions, and local portal credentials in this repository are **100% synthetic, test-only demonstration data**. Follow these synthetic-data rules at all times:
> - **Never use real data:** Do not test with, paste, or commit real payment card numbers (PANs), real personal/customer PII, live banking PINs, or production passwords.
> - **Label fixtures clearly:** Keep all sample cards, accounts, and payloads explicitly marked as synthetic / demo-only in code, READMEs, Postman collections, and test reports.
> - **Use ephemeral local state only:** Both `Java/` (in-memory H2) and `Go-Transaction-Engine/` (`MemoryStore`) run offline in memory with no external payment gateway or persistent PII store.
> - **No real secrets or infrastructure credentials:** Never commit `.pem`/`.key` files, AWS keys, API tokens, unredacted server IPs, or live credentials (see [`.gitignore`](./.gitignore) and [`Infra-DevOps/README.md`](./Infra-DevOps/README.md)).

## Assessments Overview

| # | Assessment | Folder | Technology Stack | Current Status |
|---|---|---|---|---|
| 1 | **Java Banking POC** (Simplified Banking System with Two Connected Systems) | [`Java/`](./Java/) | Java 17, Spring Boot 4.0.0, Spring Security, Spring Data JPA, H2 Database, Thymeleaf, Maven Wrapper, JUnit 5 / Mockito / MockMvc | Implemented & Automated Tests Verified (20/20 passing) |
| 2 | **Go Transaction Processing Engine** (Backend Authorization & Ledger Engine) | [`Go-Transaction-Engine/`](./Go-Transaction-Engine/) | Go 1.27.4 (Standard Library only: `net/http`, `encoding/json`, `crypto/sha256`, `crypto/subtle`, `sync`, `time`) | Implemented & Verified (`go test`, `go vet`, `go build` passing) |
| 3 | **Infrastructure & DevOps** (Linux Hardening, Nginx, Monitoring, Troubleshooting, `healthcheck.sh`, Docker) | [`Infra-DevOps/`](./Infra-DevOps/) | Ubuntu Linux, SSH, UFW, Nginx, Node Exporter, Prometheus, Grafana (bonus), Bash, Docker | Implementation Package Prepared — Runtime Execution & Screenshots Pending |

## Navigation & Documentation

- **Assessment 1 — Java Banking POC**
  - Project README: [`Java/README.md`](./Java/README.md)
  - Full Assessment Walkthrough & Screenshots (10 embedded figures): [`Java/docs/Java based Paytabs POC Dashboard documentation.docx`](./Java/docs/Java%20based%20Paytabs%20POC%20Dashboard%20documentation.docx)
  - Automated Testing Report: [`Java/docs/testing-report.md`](./Java/docs/testing-report.md)
  - Future Enhancement Proposals (out of POC scope): [`Java/docs/future-enhancements/README.md`](./Java/docs/future-enhancements/README.md)

- **Assessment 2 — Go Transaction Processing Engine**
  - Project README (Setup, API Reference, cURL, Postman, Tests): [`Go-Transaction-Engine/README.md`](./Go-Transaction-Engine/README.md)
  - Entrypoint: [`Go-Transaction-Engine/cmd/server/main.go`](./Go-Transaction-Engine/cmd/server/main.go)
  - Automated Test Suite: [`Go-Transaction-Engine/tests/transaction_test.go`](./Go-Transaction-Engine/tests/transaction_test.go)
  - Live API Testing Report: [`Go-Transaction-Engine/docs/api-testing.md`](./Go-Transaction-Engine/docs/api-testing.md)
  - Automated Test & Build Results: [`Go-Transaction-Engine/docs/test-results.md`](./Go-Transaction-Engine/docs/test-results.md)
  - Postman Collection: [`Go-Transaction-Engine/docs/PayTabs-Golang-Transaction-Engine.postman_collection.json`](./Go-Transaction-Engine/docs/PayTabs-Golang-Transaction-Engine.postman_collection.json)

- **Assessment 3 — Infrastructure & DevOps**
  - Project README: [`Infra-DevOps/README.md`](./Infra-DevOps/README.md)
  - Implementation Guide & Architecture: [`Infra-DevOps/docs/implementation-guide.md`](./Infra-DevOps/docs/implementation-guide.md), [`Infra-DevOps/docs/architecture.md`](./Infra-DevOps/docs/architecture.md)
  - Troubleshooting Exercise & Status Tracker: [`Infra-DevOps/docs/troubleshooting-exercise.md`](./Infra-DevOps/docs/troubleshooting-exercise.md), [`Infra-DevOps/docs/assessment-status.md`](./Infra-DevOps/docs/assessment-status.md)
  - Automation & Configs: [`Infra-DevOps/scripts/`](./Infra-DevOps/scripts/), [`Infra-DevOps/configs/`](./Infra-DevOps/configs/), [`Infra-DevOps/screenshots/`](./Infra-DevOps/screenshots/)

## Repository Structure

```text
PayTabs-Internship-Assessment/
├── .gitignore
├── README.md
├── Java/
│   ├── .mvn/
│   ├── docs/
│   ├── src/
│   ├── mvnw
│   ├── mvnw.cmd
│   ├── pom.xml
│   └── README.md
├── Go-Transaction-Engine/
│   ├── cmd/server/main.go
│   ├── internal/{handlers,models,services,storage}/
│   ├── tests/transaction_test.go
│   ├── go.mod
│   └── README.md
└── Infra-DevOps/
    ├── configs/
    ├── docs/
    ├── screenshots/
    ├── scripts/
    └── README.md
```

## Quick Verification

Each assessment folder is self-contained and can be verified independently:

- **Java:**
  ```powershell
  cd Java
  .\mvnw.cmd test
  ```
- **Go Transaction Engine:**
  ```powershell
  cd Go-Transaction-Engine
  go test -v ./...
  go vet ./...
  go build ./cmd/server
  ```
- **Infra-DevOps:** See [`Infra-DevOps/docs/assessment-status.md`](./Infra-DevOps/docs/assessment-status.md) for pending server provisioning, script execution, and screenshot capture steps.
# PaytabsAssessment

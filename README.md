# PayTabs Internship Hiring 2027 — Technical Assessments

This repository consolidates all three technical assessments for the **PayTabs Internship Hiring 2027** process into a single, structured repository with independent project folders, source code, documentation, and verification evidence.

## Assessments Overview

| # | Assessment | Folder | Technology Stack | Current Status |
|---|---|---|---|---|
| 1 | **Java Banking POC** (Simplified Banking System with Two Connected Systems) | [`Java/`](./Java/) | Java 17, Spring Boot 4.0.0, Spring Security, Spring Data JPA, H2 Database, Thymeleaf, Maven Wrapper, JUnit 5 / Mockito / MockMvc | Implemented & Automated Tests Verified (20/20 passing) |
| 2 | **Go Transaction Processing Engine** (Backend Authorization & Ledger Engine) | [`Golang/`](./Golang/) | Go 1.27.4 (Standard Library only: `net/http`, `encoding/json`, `crypto/sha256`, `crypto/subtle`, `sync`, `time`) | Implemented & Verified (`go test`, `go vet`, `go build` passing) |
| 3 | **Infrastructure & DevOps** (Linux Hardening, Nginx, Monitoring, Troubleshooting, `healthcheck.sh`, Docker) | [`Infra-DevOps/`](./Infra-DevOps/) | Ubuntu Linux, SSH, UFW, Nginx, Node Exporter, Prometheus, Grafana (bonus), Bash, Docker | Structure Ready — Implementation & Execution Evidence Pending |

## Navigation & Documentation

- **Assessment 1 — Java Banking POC**
  - Project README: [`Java/README.md`](./Java/README.md)
  - Full Assessment Walkthrough & Screenshots (10 embedded figures): [`Java/docs/Java based Paytabs POC Dashboard documentation.docx`](./Java/docs/Java%20based%20Paytabs%20POC%20Dashboard%20documentation.docx)
  - Automated Testing Report: [`Java/docs/testing-report.md`](./Java/docs/testing-report.md)
  - Future Enhancement Proposals (out of POC scope): [`Java/docs/future-enhancements/README.md`](./Java/docs/future-enhancements/README.md)

- **Assessment 2 — Go Transaction Processing Engine**
  - Project README (Setup, API Reference, cURL, Postman, Tests): [`Golang/README.md`](./Golang/README.md)
  - Entrypoint: [`Golang/cmd/server/main.go`](./Golang/cmd/server/main.go)
  - Automated Test Suite: [`Golang/tests/transaction_test.go`](./Golang/tests/transaction_test.go)
  - Live API Testing Report: [`Golang/docs/api-testing.md`](./Golang/docs/api-testing.md)
  - Automated Test & Build Results: [`Golang/docs/test-results.md`](./Golang/docs/test-results.md)
  - Postman Collection: [`Golang/docs/PayTabs-Golang-Transaction-Engine.postman_collection.json`](./Golang/docs/PayTabs-Golang-Transaction-Engine.postman_collection.json)

- **Assessment 3 — Infrastructure & DevOps**
  - Project README: [`Infra-DevOps/README.md`](./Infra-DevOps/README.md)
  - Pending Deliverables & Status Tracker: [`Infra-DevOps/docs/assessment-status.md`](./Infra-DevOps/docs/assessment-status.md)
  - Target Directories: [`Infra-DevOps/scripts/`](./Infra-DevOps/scripts/), [`Infra-DevOps/configs/`](./Infra-DevOps/configs/), [`Infra-DevOps/screenshots/`](./Infra-DevOps/screenshots/), [`Infra-DevOps/docs/`](./Infra-DevOps/docs/)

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
├── Golang/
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
- **Golang:**
  ```powershell
  cd Golang
  go test -v ./...
  go vet ./...
  go build ./cmd/server
  ```
- **Infra-DevOps:** See [`Infra-DevOps/docs/assessment-status.md`](./Infra-DevOps/docs/assessment-status.md) for pending server provisioning, script execution, and screenshot capture steps.

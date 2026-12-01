# Assessment Testing Report

**Test date:** 2026-12-01  
**Java:** JDK 17  
**Build:** Maven Wrapper  
**Application:** PayTabs Java Banking POC

## 1. Project testing overview

The project was tested as a Spring Boot 4 application using JUnit 5, Mockito, Spring Security test support, and MockMvc. The test work covered transaction processing, routing, PIN hashing, application startup, and dashboard role restrictions.

Synthetic balances and fixture values were used. Account names, passwords, PINs, card numbers, hashes, and database credentials are intentionally omitted from this report.

## 2. Test scenarios covered

### Transaction processing

- Successful withdrawal
- Successful top-up
- Invalid or non-existent card
- Incorrect PIN
- Insufficient balance
- Blocked card
- Invalid transaction type
- Zero transaction amount
- Negative transaction amount
- Unsupported card range
- Failed operations preserving the opening balance
- Transaction records being saved for successful and failed processing paths

### Dashboard and role access

- Admin access to the admin dashboard
- Admin visibility of all transaction records
- Customer access to the customer dashboard
- Customer balance and history model data
- Customer top-up request delegation to the routing service
- Admin access denial on the customer dashboard
- Customer access denial on the admin dashboard
- Anonymous access redirection for protected dashboards

### Application startup

- Spring Boot application context loading
- H2/JPA repository initialization
- Public login page response over HTTP

### Runtime browser checks

- Credentialed admin dashboard sign-in
- Credentialed customer dashboard sign-in
- Customer top-up through the rendered dashboard
- Transaction-history rendering in a live browser session
- Balance update rendering in a live browser session

## 3. Test results

| Test area | Result |
|---|---|
| Dashboard and role security | PASS - 6 tests |
| Application context | PASS - 1 test |
| PIN hashing | PASS - 2 tests |
| Transaction processing | PASS - 9 tests |
| Transaction routing | PASS - 2 tests |
| Clean Maven test suite | PASS - 20 tests, 0 failures, 0 errors |
| Login page HTTP check | PASS - HTTP 200 |
| Credentialed admin browser sign-in | NOT RUN |
| Credentialed customer browser sign-in | NOT RUN |
| Live rendered customer top-up and balance update | NOT RUN |
| Live rendered transaction history | NOT RUN |

The complete Maven command `clean test` was executed successfully with JDK 17. Surefire reported 20 tests executed with no failures or errors.

## 4. Synthetic balance verification

The transaction processing tests used synthetic balances only.

| Scenario | Opening balance | Operation | Resulting balance | Outcome |
|---|---:|---:|---:|---|
| Withdrawal | 100.00 | 50.00 | 50.00 | PASS |
| Top-up | 100.00 | 25.50 | 125.50 | PASS |
| Insufficient funds | 10.00 | 11.00 | 10.00 | PASS - unchanged |
| Blocked card | 100.00 | 10.00 | 100.00 | PASS - unchanged |
| Incorrect PIN | 100.00 | 10.00 | 100.00 | PASS - unchanged |
| Invalid transaction type | 100.00 | 10.00 | 100.00 | PASS - unchanged |
| Zero amount | 100.00 | 0.00 | 100.00 | PASS - unchanged |
| Negative amount | 100.00 | negative 1.00 | 100.00 | PASS - unchanged |

## 5. Dashboard and role verification

MockMvc security tests confirmed that:

- Admin users can view the admin dashboard and all transaction records.
- Customer users cannot access the admin dashboard.
- Customer users can access customer dashboard data.
- Admin users cannot access the customer dashboard.
- MockMvc top-up request delegation is redirected to the customer dashboard.
- Protected dashboard requests from an anonymous session are redirected.

These checks used MockMvc and synthetic identities. They did not perform a credentialed live-browser login or verify a real account's balance.

## 6. Application startup verification

The Spring Boot application started with JDK 17 and initialized the H2 database and JPA repositories. The public login endpoint at `/login` returned HTTP 200 and contained the expected login heading.

A credentialed browser login was not performed in this test session. Instead, role authorization was verified using Spring Security's MockMvc test identities.

## 7. Issues discovered

### Test compilation compatibility

The clean suite initially could not compile because the dashboard test used an older Spring MVC test annotation package. The test was corrected to use the Spring Boot 4 package. This affected test code only; production application code was not changed for the issue.

### Login page disclosure

The login template previously displayed demo account credentials. It now shows a neutral demo-environment notice. This is a security and sensitive-data handling improvement.

### Direct API authorization

The routing and card API endpoints are currently permitted without authentication by the security configuration. Direct card balance and history requests may therefore not enforce customer ownership. This is an existing design concern, not an assessment-test failure, and should be reviewed before using the POC beyond an academic demonstration.

### PIN hashing

The application continues to use SHA-256 as required for the assessment. The implementation is unsalted and should not be described as production-grade password or PIN security.

### Open-view session behavior

Spring logged that JPA open-in-view is enabled by default. It did not cause a test failure, but a production implementation could disable it and keep repository access within service boundaries.

## 8. Minimal recommended fixes

- Add authentication and card-ownership checks for direct balance and transaction-history API calls.
- Add explicit concurrency and idempotency handling if the POC is expanded beyond its current scope.
- Keep database and account credentials outside source code for any deployment beyond the local demonstration.
- Consider a salt or stronger PIN protection only as a separate future design, while preserving the current SHA-256 assessment requirement.

No production-code correction was necessary for the mandatory scenarios exercised by this report.

## 9. Final assessment-readiness summary

**Assessment-ready status: PARTIALLY VERIFIED / LIVE RUNTIME CHECKS NOT RUN.**

The application context starts, the login page responds, automated transaction scenarios pass, and Maven reports 20 passing tests. The credentialed browser sign-in, live dashboard top-up, rendered balance update, and rendered transaction-history checks were not run and must remain `NOT RUN` until a developer performs them.

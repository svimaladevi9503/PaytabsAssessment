# Transaction Reliability and Failure Handling

**Status:** Proposed for a future iteration  
**Current assessment scope:** Not implemented

## Overview

A payment request can be interrupted after the processing system has changed the account balance but before the customer receives a response. Retried requests can also be submitted more than once.

The current POC does not have an external payment processor or settlement system. It therefore keeps the transaction flow simple and does not claim to provide complete failure recovery. The following areas would need separate design and testing in a later version.

## Reliability concerns

### Duplicate requests

A customer may submit a transaction twice, or a client may retry after a slow response. Both cases could otherwise result in repeated withdrawals or top-ups.

A future implementation could accept an idempotency key for each financial operation and store the original result against that key. Retrying with the same key and the same request should return the original outcome rather than execute another operation.

The design should also define the behavior for:

- Simultaneous requests using the same key.
- Reusing a key with different transaction details.
- Retrying a request that is still being processed.
- Expiring or rotating idempotency keys.

### Atomic balance and history updates

The account balance and transaction history should change together. If the balance update succeeds but the history insert fails, the system will have an unexplained account change.

The future implementation should use a database transaction so that both updates commit successfully or roll back together.

### Lost responses

It is possible for the server to complete a transaction while the client loses its response. A timeout should not automatically be shown as a failed payment when the result is unknown.

A status lookup, idempotency key, and a pending or uncertain state would give the customer a reliable way to confirm the final result.

### Concurrent withdrawals

Two withdrawals may arrive at the same time and read the same balance. A check followed by an update is not sufficient protection because both requests may pass the balance check.

Future work should use a database lock or an atomic conditional update and include concurrent-request tests.

### Reconciliation

A reconciliation process would compare internal transaction records with an external processor or settlement source. It could identify missing, duplicate, or mismatched outcomes for investigation.

This is not applicable to the current POC because no external settlement source is connected.

## Possible data additions

A later implementation may introduce fields such as:

- `idempotencyKey`
- `updatedAt`
- `failureReason`
- `PENDING` as part of a broader transaction lifecycle

These additions should be made only when the supporting workflow is implemented. They are not needed by the assessed POC.

## Suggested test cases

- The same idempotency key is submitted twice.
- The same key is submitted concurrently.
- A key is reused with a different request payload.
- A database operation fails while persisting a transaction.
- A client timeout occurs after the server has completed the transaction.
- Two withdrawals are submitted concurrently against the same account.
- Transaction status can be looked up after an uncertain response.

## Recommended priority

If future work is approved, atomic balance and history updates, idempotency, status lookup, and concurrent-withdrawal protection should take priority. Reconciliation should come later when an authoritative external source exists.

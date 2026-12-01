# Customer Grievance and Dispute Management

**Status:** Proposed for a future iteration  
**Current assessment scope:** Not implemented

## Overview

Customers can review transaction history in the POC, but they do not have a structured way to report a payment issue or attach supporting evidence. A grievance module would give customers and support staff a consistent process for recording and investigating such cases.

This proposal does not add AI chat, automated refunds, or direct integration with a PayTabs support system.

## Customer experience

A later dashboard could allow a customer to:

- Select a transaction from their own history.
- Choose a grievance category.
- Describe the issue.
- Attach a screenshot or image.
- Submit the complaint and receive a ticket reference.
- Review the status and acknowledgement for their own tickets.

Suitable complaint categories could include a deducted payment that did not complete, a duplicate transaction, an incorrect balance, or a transaction that remains pending.

## Admin experience

A support or admin interface could provide:

- A list of submitted grievances.
- The associated customer and transaction details.
- The customer's description and attached evidence.
- Ticket status updates.
- Internal investigation notes.
- An acknowledgement when the matter is resolved.

Grievance status is separate from transaction status. A resolved grievance does not automatically reverse or refund a transaction.

## Suggested workflow

```text
Customer reviews transaction history
        |
        v
Customer reports a problem
        |
        v
System records category and description
        |
        v
Customer optionally adds evidence
        |
        v
Support receives a ticket reference
        |
        v
Admin reviews and updates the ticket
        |
        v
Customer views the current status
```

## Proposed data

A future `Grievance` record could contain:

- `ticketId`
- `customerId`
- `transactionId`
- `category`
- `description`
- `attachmentReference`
- `status`
- `priority`
- `createdAt`
- `updatedAt`
- `assignedTo`
- `resolutionNotes`

Possible ticket statuses are `OPEN`, `ASSIGNED`, `INVESTIGATING`, `RESOLVED`, and `REJECTED`.

## File handling

If image attachments are added, they should be stored outside public static resources and retrieved only through an authorized endpoint. The implementation should validate file content and file size, use a server-generated filename, and reject unsupported or oversized uploads.

A small first version could limit customers to one image of up to 5 MB. An uploaded image is supporting evidence and should not be treated as proof of a payment outcome without review.

## API shape

A later implementation could expose endpoints such as:

- `POST /api/grievances`
- `GET /api/grievances/my`
- `GET /api/grievances/{ticketId}`
- `GET /api/admin/grievances`
- `PATCH /api/admin/grievances/{ticketId}/status`

These endpoints are proposals only and are not part of the current API contract.

## Access control

- Customers may submit grievances for their own transactions.
- Customers may view only their own tickets and evidence.
- Support users may view and update tickets they are authorized to handle.
- Internal notes must not be returned to customers.
- All customer descriptions and uploaded files must be treated as untrusted input.

## Suggested test cases

- A customer submits a grievance for an owned transaction.
- A customer cannot submit a grievance for another customer's transaction.
- A customer cannot view another customer's ticket or attachment.
- An unauthorized user cannot access the admin list.
- Unsupported file types are rejected.
- Oversized or invalid file content is rejected.
- Each ticket receives a unique reference.
- An admin status update appears in the customer's ticket view.
- Internal resolution notes are not exposed through customer APIs.

## Scope

Customer grievance management is intentionally outside the supplied assessment. It would require separate approval, implementation, authorization, storage, and testing before it can be included in this project.

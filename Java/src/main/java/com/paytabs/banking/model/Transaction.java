package com.paytabs.banking.model;

import java.math.BigDecimal;
import java.time.LocalDateTime;
import com.paytabs.banking.enums.*;
import jakarta.persistence.*;

@Entity
@Table(name = "transactions")
public class Transaction {
    @Id
    private String transactionId;
    private String cardNumber;
    @Enumerated(EnumType.STRING)
    private TransactionType type;
    @Column(precision = 19, scale = 2)
    private BigDecimal amount;
    @Enumerated(EnumType.STRING)
    private TransactionStatus status;
    private LocalDateTime timestamp;

    public Transaction() {}
    public Transaction(String transactionId, String cardNumber, TransactionType type, BigDecimal amount, TransactionStatus status, LocalDateTime timestamp) {
        this.transactionId = transactionId; this.cardNumber = cardNumber; this.type = type; this.amount = amount; this.status = status; this.timestamp = timestamp;
    }
    public String getTransactionId() { return transactionId; }
    public String getCardNumber() { return cardNumber; }
    public TransactionType getType() { return type; }
    public BigDecimal getAmount() { return amount; }
    public TransactionStatus getStatus() { return status; }
    public LocalDateTime getTimestamp() { return timestamp; }
}

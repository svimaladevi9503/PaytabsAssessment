package com.paytabs.banking.model;

import java.math.BigDecimal;
import com.paytabs.banking.enums.CardStatus;
import jakarta.persistence.*;

@Entity
@Table(name = "cards")
public class Card {
    @Id
    private String cardNumber;
    private String cardHolder;
    private String pinHash;
    @Column(precision = 19, scale = 2)
    private BigDecimal balance;
    @Enumerated(EnumType.STRING)
    private CardStatus status;

    public Card() {}
    public Card(String cardNumber, String cardHolder, String pinHash, BigDecimal balance, CardStatus status) {
        this.cardNumber = cardNumber; this.cardHolder = cardHolder; this.pinHash = pinHash; this.balance = balance; this.status = status;
    }
    public String getCardNumber() { return cardNumber; }
    public void setCardNumber(String cardNumber) { this.cardNumber = cardNumber; }
    public String getCardHolder() { return cardHolder; }
    public void setCardHolder(String cardHolder) { this.cardHolder = cardHolder; }
    public String getPinHash() { return pinHash; }
    public void setPinHash(String pinHash) { this.pinHash = pinHash; }
    public BigDecimal getBalance() { return balance; }
    public void setBalance(BigDecimal balance) { this.balance = balance; }
    public CardStatus getStatus() { return status; }
    public void setStatus(CardStatus status) { this.status = status; }
}

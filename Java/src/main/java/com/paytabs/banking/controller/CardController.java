package com.paytabs.banking.controller;

import java.util.*;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.*;
import com.paytabs.banking.model.*;
import com.paytabs.banking.repository.*;

@RestController
@RequestMapping("/api/card")
public class CardController {
    private final CardRepository cards;
    private final TransactionRepository transactions;
    public CardController(CardRepository cards, TransactionRepository transactions) { this.cards = cards; this.transactions = transactions; }

    @GetMapping("/balance/{cardNumber}")
    public ResponseEntity<?> balance(@PathVariable String cardNumber) {
        return cards.findById(cardNumber).map(card -> ResponseEntity.ok(Map.of("cardNumber", cardNumber, "balance", card.getBalance())))
                .orElse(ResponseEntity.status(404).body(Map.of("message", "Invalid card")));
    }

    @GetMapping("/transactions/{cardNumber}")
    public List<Transaction> history(@PathVariable String cardNumber) {
        return transactions.findByCardNumberOrderByTimestampDesc(cardNumber);
    }
}

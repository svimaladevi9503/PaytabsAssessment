package com.paytabs.banking.service;

import java.math.BigDecimal;
import java.time.LocalDateTime;
import java.util.UUID;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;
import com.paytabs.banking.dto.*;
import com.paytabs.banking.enums.*;
import com.paytabs.banking.model.*;
import com.paytabs.banking.repository.*;

@Service
public class TransactionProcessingService {
    private final CardRepository cards;
    private final TransactionRepository transactions;
    private final PinHashService pinHash;

    public TransactionProcessingService(CardRepository cards, TransactionRepository transactions, PinHashService pinHash) {
        this.cards = cards; this.transactions = transactions; this.pinHash = pinHash;
    }

    @Transactional
    public TransactionResponse process(TransactionRequest request) {
        Card card = cards.findById(request.getCardNumber()).orElse(null);
        if (card == null) return failed(request, "05", "Invalid card", null);
        if (card.getStatus() != CardStatus.ACTIVE) return failed(request, "07", "Card is blocked", card.getBalance());
        if (!pinHash.matches(request.getPin(), card.getPinHash())) return failed(request, "06", "Invalid PIN", card.getBalance());

        TransactionType type;
        try { type = TransactionType.valueOf(request.getType().toUpperCase()); }
        catch (Exception e) { return failed(request, "03", "Unsupported transaction type", card.getBalance()); }

        if (request.getAmount() == null || request.getAmount().compareTo(BigDecimal.ZERO) <= 0)
            return failed(request, "04", "Amount must be greater than zero", card.getBalance());

        if (type == TransactionType.WITHDRAW && card.getBalance().compareTo(request.getAmount()) < 0)
            return failed(request, "99", "Insufficient balance", card.getBalance());

        if (type == TransactionType.WITHDRAW) card.setBalance(card.getBalance().subtract(request.getAmount()));
        else card.setBalance(card.getBalance().add(request.getAmount()));
        cards.save(card);
        transactions.save(new Transaction(UUID.randomUUID().toString(), card.getCardNumber(), type, request.getAmount(), TransactionStatus.SUCCESS, LocalDateTime.now()));
        return new TransactionResponse("SUCCESS", "00", "Transaction processed", card.getBalance());
    }

    private TransactionResponse failed(TransactionRequest request, String code, String message, BigDecimal balance) {
        if (request.getType() != null) {
            try {
                TransactionType type = TransactionType.valueOf(request.getType().toUpperCase());
                transactions.save(new Transaction(UUID.randomUUID().toString(), request.getCardNumber(), type,
                        request.getAmount(), TransactionStatus.FAILED, LocalDateTime.now()));
            } catch (Exception ignored) { }
        }
        return new TransactionResponse("FAILED", code, message, balance);
    }
}

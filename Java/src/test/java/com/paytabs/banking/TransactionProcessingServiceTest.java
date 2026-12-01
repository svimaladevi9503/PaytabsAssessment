package com.paytabs.banking;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.mockito.ArgumentMatchers.any;
import static org.mockito.Mockito.never;
import static org.mockito.Mockito.verify;
import static org.mockito.Mockito.when;

import java.math.BigDecimal;
import java.util.Optional;

import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.extension.ExtendWith;
import org.mockito.Mock;
import org.mockito.junit.jupiter.MockitoExtension;

import com.paytabs.banking.dto.TransactionRequest;
import com.paytabs.banking.dto.TransactionResponse;
import com.paytabs.banking.enums.CardStatus;
import com.paytabs.banking.model.Card;
import com.paytabs.banking.model.Transaction;
import com.paytabs.banking.repository.CardRepository;
import com.paytabs.banking.repository.TransactionRepository;
import com.paytabs.banking.service.PinHashService;
import com.paytabs.banking.service.TransactionProcessingService;

@ExtendWith(MockitoExtension.class)
class TransactionProcessingServiceTest {

    @Mock CardRepository cards;
    @Mock TransactionRepository transactions;

    private PinHashService pins;
    private TransactionProcessingService processing;

    @BeforeEach
    void setUp() {
        pins = new PinHashService();
        processing = new TransactionProcessingService(cards, transactions, pins);
    }

    @Test void successfulWithdrawalUpdatesBalanceAndCreatesRecord() {
        Card card = activeCard(new BigDecimal("100.00"));
        when(cards.findById(card.getCardNumber())).thenReturn(Optional.of(card));

        TransactionResponse response = processing.process(request(card.getCardNumber(), "WITHDRAW", "50.00"));

        assertEquals("SUCCESS", response.getStatus());
        assertEquals(new BigDecimal("50.00"), response.getBalance());
        assertEquals(new BigDecimal("50.00"), card.getBalance());
        verify(cards).save(card);
        verify(transactions).save(any(Transaction.class));
    }

    @Test void successfulTopupUpdatesBalanceAndCreatesRecord() {
        Card card = activeCard(new BigDecimal("100.00"));
        when(cards.findById(card.getCardNumber())).thenReturn(Optional.of(card));

        TransactionResponse response = processing.process(request(card.getCardNumber(), "TOPUP", "25.50"));

        assertEquals("SUCCESS", response.getStatus());
        assertEquals(new BigDecimal("125.50"), response.getBalance());
        assertEquals(new BigDecimal("125.50"), card.getBalance());
        verify(cards).save(card);
        verify(transactions).save(any(Transaction.class));
    }

    @Test void invalidCardDoesNotChangeBalanceOrCreateSuccessRecord() {
        when(cards.findById("9999999999999999")).thenReturn(Optional.empty());

        TransactionResponse response = processing.process(request("9999999999999999", "WITHDRAW", "10.00"));

        assertEquals("FAILED", response.getStatus());
        verify(cards, never()).save(any(Card.class));
        verify(transactions).save(any(Transaction.class));
    }

    @Test void incorrectPinDoesNotChangeBalance() {
        Card card = activeCard(new BigDecimal("100.00"));
        when(cards.findById(card.getCardNumber())).thenReturn(Optional.of(card));

        TransactionResponse response = processing.process(request(card.getCardNumber(), "WITHDRAW", "10.00", "incorrect-synthetic-pin"));

        assertEquals("FAILED", response.getStatus());
        assertEquals(new BigDecimal("100.00"), card.getBalance());
        verify(cards, never()).save(card);
        verify(transactions).save(any(Transaction.class));
    }

    @Test void insufficientBalanceDoesNotChangeBalance() {
        Card card = activeCard(new BigDecimal("10.00"));
        when(cards.findById(card.getCardNumber())).thenReturn(Optional.of(card));

        TransactionResponse response = processing.process(request(card.getCardNumber(), "WITHDRAW", "11.00"));

        assertEquals("FAILED", response.getStatus());
        assertEquals(new BigDecimal("10.00"), card.getBalance());
        verify(cards, never()).save(card);
        verify(transactions).save(any(Transaction.class));
    }

    @Test void blockedCardDoesNotChangeBalance() {
        Card card = activeCard(new BigDecimal("100.00"));
        card.setStatus(CardStatus.BLOCKED);
        when(cards.findById(card.getCardNumber())).thenReturn(Optional.of(card));

        TransactionResponse response = processing.process(request(card.getCardNumber(), "WITHDRAW", "10.00"));

        assertEquals("FAILED", response.getStatus());
        assertEquals(new BigDecimal("100.00"), card.getBalance());
        verify(cards, never()).save(card);
        verify(transactions).save(any(Transaction.class));
    }

    @Test void invalidTransactionTypeDoesNotChangeBalance() {
        Card card = activeCard(new BigDecimal("100.00"));
        when(cards.findById(card.getCardNumber())).thenReturn(Optional.of(card));

        TransactionResponse response = processing.process(request(card.getCardNumber(), "REFUND", "10.00"));

        assertEquals("FAILED", response.getStatus());
        assertEquals(new BigDecimal("100.00"), card.getBalance());
        verify(cards, never()).save(card);
    }

    @Test void zeroAmountDoesNotChangeBalance() {
        Card card = activeCard(new BigDecimal("100.00"));
        when(cards.findById(card.getCardNumber())).thenReturn(Optional.of(card));

        TransactionResponse response = processing.process(request(card.getCardNumber(), "TOPUP", "0.00"));

        assertEquals("FAILED", response.getStatus());
        assertEquals(new BigDecimal("100.00"), card.getBalance());
        verify(cards, never()).save(card);
    }

    @Test void negativeAmountDoesNotChangeBalance() {
        Card card = activeCard(new BigDecimal("100.00"));
        when(cards.findById(card.getCardNumber())).thenReturn(Optional.of(card));

        TransactionResponse response = processing.process(request(card.getCardNumber(), "TOPUP", "-1.00"));

        assertEquals("FAILED", response.getStatus());
        assertEquals(new BigDecimal("100.00"), card.getBalance());
        verify(cards, never()).save(card);
    }

    private Card activeCard(BigDecimal balance) {
        String cardNumber = "4000000000000001";
        return new Card(cardNumber, "Synthetic Customer", pins.hash("synthetic-pin-a"), balance, CardStatus.ACTIVE);
    }

    private TransactionRequest request(String cardNumber, String type, String amount) {
        return request(cardNumber, type, amount, "synthetic-pin-a");
    }

    private TransactionRequest request(String cardNumber, String type, String amount, String pin) {
        TransactionRequest request = new TransactionRequest();
        request.setCardNumber(cardNumber);
        request.setPin(pin);
        request.setType(type);
        request.setAmount(new BigDecimal(amount));
        return request;
    }
}

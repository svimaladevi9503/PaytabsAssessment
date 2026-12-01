package com.paytabs.banking.service;

import java.math.BigDecimal;
import org.springframework.stereotype.Service;
import com.paytabs.banking.dto.*;

@Service
public class TransactionRoutingService {
    private final TransactionProcessingService processor;

    public TransactionRoutingService(TransactionProcessingService processor) { this.processor = processor; }

    public TransactionResponse route(TransactionRequest request) {
        if (request.getCardNumber() == null || request.getCardNumber().isBlank())
            return new TransactionResponse("FAILED", "01", "Card number is required", null);
        if (request.getPin() == null || request.getPin().isBlank())
            return new TransactionResponse("FAILED", "02", "PIN is required", null);
        if (request.getAmount() == null || request.getAmount().compareTo(BigDecimal.ZERO) <= 0)
            return new TransactionResponse("FAILED", "04", "Amount must be greater than zero", null);
        if (request.getType() == null || !(request.getType().equalsIgnoreCase("withdraw") || request.getType().equalsIgnoreCase("topup")))
            return new TransactionResponse("FAILED", "03", "Unsupported transaction type", null);
        if (!request.getCardNumber().startsWith("4"))
            return new TransactionResponse("FAILED", "08", "Card range not supported", null);
        return processor.process(request);
    }
}

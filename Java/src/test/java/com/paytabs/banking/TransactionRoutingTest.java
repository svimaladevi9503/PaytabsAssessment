package com.paytabs.banking;

import java.math.BigDecimal;
import org.junit.jupiter.api.Test;
import static org.junit.jupiter.api.Assertions.*;
import com.paytabs.banking.dto.*;
import com.paytabs.banking.service.*;

class TransactionRoutingTest {
    @Test void rejectsUnsupportedCardRange() {
        TransactionRoutingService routing = new TransactionRoutingService(null);
        TransactionRequest request = new TransactionRequest();
        request.setCardNumber("5000000000000001"); request.setPin("synthetic-pin");
        request.setType("withdraw"); request.setAmount(new BigDecimal("100"));
        TransactionResponse response = routing.route(request);
        assertEquals("FAILED", response.getStatus());
        assertEquals("Card range not supported", response.getMessage());
    }

    @Test void rejectsInvalidAmount() {
        TransactionRoutingService routing = new TransactionRoutingService(null);
        TransactionRequest request = new TransactionRequest();
        request.setCardNumber("4000000000000001"); request.setPin("synthetic-pin");
        request.setType("topup"); request.setAmount(BigDecimal.ZERO);
        assertEquals("Amount must be greater than zero", routing.route(request).getMessage());
    }
}

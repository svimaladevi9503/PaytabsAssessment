package com.paytabs.banking;

import org.junit.jupiter.api.Test;
import com.paytabs.banking.service.PinHashService;
import static org.junit.jupiter.api.Assertions.*;

class PinHashServiceTest {
    private final PinHashService service = new PinHashService();

    @Test void hashesPinConsistently() {
        assertEquals(service.hash("synthetic-test-pin-a"), service.hash("synthetic-test-pin-a"));
        assertNotEquals("synthetic-test-pin-a", service.hash("synthetic-test-pin-a"));
    }

    @Test void verifiesAndRejectsPins() {
        String hash = service.hash("synthetic-test-pin-a");
        assertTrue(service.matches("synthetic-test-pin-a", hash));
        assertFalse(service.matches("synthetic-test-pin-b", hash));
    }
}

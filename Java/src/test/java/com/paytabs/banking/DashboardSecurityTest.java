package com.paytabs.banking;

import static org.mockito.ArgumentMatchers.any;
import static org.mockito.ArgumentMatchers.anyString;
import static org.mockito.Mockito.verify;
import static org.mockito.Mockito.when;
import static org.springframework.security.test.web.servlet.request.SecurityMockMvcRequestPostProcessors.csrf;
import static org.springframework.security.test.web.servlet.request.SecurityMockMvcRequestPostProcessors.user;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.get;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.post;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.model;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.redirectedUrl;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.status;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.view;

import java.math.BigDecimal;
import java.time.LocalDateTime;
import java.util.List;
import java.util.Optional;

import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.webmvc.test.autoconfigure.WebMvcTest;
import org.springframework.context.annotation.Import;
import org.springframework.test.context.bean.override.mockito.MockitoBean;
import org.springframework.test.web.servlet.MockMvc;

import com.paytabs.banking.config.SecurityConfig;
import com.paytabs.banking.controller.DashboardController;
import com.paytabs.banking.dto.TransactionResponse;
import com.paytabs.banking.enums.CardStatus;
import com.paytabs.banking.enums.TransactionStatus;
import com.paytabs.banking.enums.TransactionType;
import com.paytabs.banking.model.Card;
import com.paytabs.banking.model.Transaction;
import com.paytabs.banking.repository.CardRepository;
import com.paytabs.banking.repository.TransactionRepository;
import com.paytabs.banking.service.PinHashService;
import com.paytabs.banking.service.TransactionRoutingService;

@WebMvcTest(DashboardController.class)
@Import(SecurityConfig.class)
class DashboardSecurityTest {

    @Autowired MockMvc mockMvc;

    @MockitoBean CardRepository cards;
    @MockitoBean TransactionRepository transactions;
    @MockitoBean TransactionRoutingService routing;

    private Card syntheticCard;
    private List<Transaction> syntheticHistory;

    @BeforeEach
    void setUp() {
        syntheticCard = new Card("synthetic-card-a", "Synthetic Customer",
                new PinHashService().hash("synthetic-pin-a"), new BigDecimal("100.00"), CardStatus.ACTIVE);
        syntheticHistory = List.of(new Transaction("synthetic-tx-a", "synthetic-card-a",
                TransactionType.TOPUP, new BigDecimal("25.00"), TransactionStatus.SUCCESS, LocalDateTime.now()));
    }

    @Test void adminCanAccessAdminDashboardAndViewAllRecords() throws Exception {
        when(transactions.findAllByOrderByTimestampDesc()).thenReturn(syntheticHistory);

        mockMvc.perform(get("/admin").with(user("synthetic-admin").roles("ADMIN")))
                .andExpect(status().isOk())
                .andExpect(view().name("admin-dashboard"))
                .andExpect(model().attribute("transactions", syntheticHistory));

        verify(transactions).findAllByOrderByTimestampDesc();
    }

    @Test void customerCannotAccessAdminDashboard() throws Exception {
        mockMvc.perform(get("/admin").with(user("synthetic-customer").roles("CUSTOMER")))
                .andExpect(status().isForbidden());
    }

    @Test void customerCanAccessOwnDashboardData() throws Exception {
        when(cards.findById(anyString())).thenReturn(Optional.of(syntheticCard));
        when(transactions.findByCardNumberOrderByTimestampDesc(anyString())).thenReturn(syntheticHistory);

        mockMvc.perform(get("/customer").with(user("synthetic-customer").roles("CUSTOMER")))
                .andExpect(status().isOk())
                .andExpect(view().name("customer-dashboard"))
                .andExpect(model().attribute("card", syntheticCard))
                .andExpect(model().attribute("transactions", syntheticHistory));

        verify(cards).findById(anyString());
        verify(transactions).findByCardNumberOrderByTimestampDesc(anyString());
    }

    @Test void adminCannotAccessCustomerDashboard() throws Exception {
        mockMvc.perform(get("/customer").with(user("synthetic-admin").roles("ADMIN")))
                .andExpect(status().isForbidden());
    }

    @Test void customerCanInitiateTopupAndIsRedirected() throws Exception {
        when(routing.route(any())).thenReturn(
                new TransactionResponse("SUCCESS", "00", "Transaction processed", new BigDecimal("125.00")));

        mockMvc.perform(post("/customer/topup")
                        .with(csrf())
                        .with(user("synthetic-customer").roles("CUSTOMER"))
                        .param("amount", "25.00"))
                .andExpect(status().is3xxRedirection())
                .andExpect(redirectedUrl("/customer"));

        verify(routing).route(any());
    }

    @Test void anonymousUserCannotAccessProtectedDashboards() throws Exception {
        mockMvc.perform(get("/admin")).andExpect(status().is3xxRedirection());
        mockMvc.perform(get("/customer")).andExpect(status().is3xxRedirection());
    }
}

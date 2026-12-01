package com.paytabs.banking.controller;

import java.math.BigDecimal;
import org.springframework.security.core.Authentication;
import org.springframework.stereotype.Controller;
import org.springframework.ui.Model;
import org.springframework.web.bind.annotation.*;
import com.paytabs.banking.dto.TransactionRequest;
import com.paytabs.banking.repository.*;
import com.paytabs.banking.service.TransactionRoutingService;

@Controller
public class DashboardController {
    private final CardRepository cards;
    private final TransactionRepository transactions;
    private final TransactionRoutingService routing;

    public DashboardController(CardRepository cards, TransactionRepository transactions, TransactionRoutingService routing) {
        this.cards = cards; this.transactions = transactions; this.routing = routing;
    }

    @GetMapping("/login")
    public String login() { return "login"; }

    @GetMapping("/dashboard")
    public String dashboard(Authentication auth) {
        if (auth.getAuthorities().stream().anyMatch(a -> a.getAuthority().equals("ROLE_ADMIN"))) return "redirect:/admin";
        return "redirect:/customer";
    }

    @GetMapping("/admin")
    public String admin(Model model) {
        model.addAttribute("transactions", transactions.findAllByOrderByTimestampDesc());
        return "admin-dashboard";
    }

    @GetMapping("/customer")
    public String customer(Authentication auth, Model model) {
        String cardNumber = cardFor(auth.getName());
        model.addAttribute("card", cards.findById(cardNumber).orElse(null));
        model.addAttribute("transactions", transactions.findByCardNumberOrderByTimestampDesc(cardNumber));
        return "customer-dashboard";
    }

    @PostMapping("/customer/topup")
    public String topup(Authentication auth, @RequestParam BigDecimal amount) {
        String cardNumber = cardFor(auth.getName());
        TransactionRequest request = new TransactionRequest();
        request.setCardNumber(cardNumber);
        request.setPin(pinFor(auth.getName()));
        request.setType("topup");
        request.setAmount(amount);
        routing.route(request);
        return "redirect:/customer";
    }

    private String cardFor(String username) { return username.equals("jane") ? "4234567890123456" : "4123456789012345"; }
    private String pinFor(String username) { return username.equals("jane") ? "5678" : "1234"; }
}

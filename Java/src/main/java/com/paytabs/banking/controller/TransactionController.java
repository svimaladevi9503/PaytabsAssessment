package com.paytabs.banking.controller;

import org.springframework.web.bind.annotation.*;
import com.paytabs.banking.dto.*;
import com.paytabs.banking.service.TransactionRoutingService;

@RestController
public class TransactionController {
    private final TransactionRoutingService routing;
    public TransactionController(TransactionRoutingService routing) { this.routing = routing; }

    @PostMapping("/transaction")
    public TransactionResponse transaction(@RequestBody TransactionRequest request) {
        return routing.route(request);
    }
}

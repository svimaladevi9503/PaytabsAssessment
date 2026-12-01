package com.paytabs.banking.controller;

import org.springframework.web.bind.annotation.*;
import com.paytabs.banking.dto.*;
import com.paytabs.banking.service.TransactionProcessingService;

@RestController
public class ProcessingController {
    private final TransactionProcessingService processing;
    public ProcessingController(TransactionProcessingService processing) { this.processing = processing; }

    @PostMapping("/process")
    public TransactionResponse process(@RequestBody TransactionRequest request) { return processing.process(request); }
}

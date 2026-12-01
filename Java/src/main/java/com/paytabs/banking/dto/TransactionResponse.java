package com.paytabs.banking.dto;

import java.math.BigDecimal;

public class TransactionResponse {
    private String status;
    private String respCode;
    private String message;
    private BigDecimal balance;

    public TransactionResponse(String status, String respCode, String message, BigDecimal balance) {
        this.status = status;
        this.respCode = respCode;
        this.message = message;
        this.balance = balance;
    }

    public String getStatus() { return status; }
    public String getRespCode() { return respCode; }
    public String getMessage() { return message; }
    public BigDecimal getBalance() { return balance; }
}

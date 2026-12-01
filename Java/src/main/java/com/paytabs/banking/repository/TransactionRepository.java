package com.paytabs.banking.repository;
import java.util.List;
import org.springframework.data.jpa.repository.JpaRepository;
import com.paytabs.banking.model.Transaction;
public interface TransactionRepository extends JpaRepository<Transaction, String> {
    List<Transaction> findByCardNumberOrderByTimestampDesc(String cardNumber);
    List<Transaction> findAllByOrderByTimestampDesc();
}

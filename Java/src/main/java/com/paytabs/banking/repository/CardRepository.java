package com.paytabs.banking.repository;
import org.springframework.data.jpa.repository.JpaRepository;
import com.paytabs.banking.model.Card;
public interface CardRepository extends JpaRepository<Card, String> {}

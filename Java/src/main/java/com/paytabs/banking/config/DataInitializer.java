package com.paytabs.banking.config;

import java.math.BigDecimal;
import org.springframework.boot.CommandLineRunner;
import org.springframework.context.annotation.Bean;
import org.springframework.context.annotation.Configuration;
import com.paytabs.banking.enums.CardStatus;
import com.paytabs.banking.model.Card;
import com.paytabs.banking.repository.CardRepository;
import com.paytabs.banking.service.PinHashService;

@Configuration
public class DataInitializer {
    @Bean
    CommandLineRunner initCards(CardRepository repository, PinHashService pins) {
        return args -> {
            if (repository.count() == 0) {
                repository.save(new Card("4123456789012345", "John Doe", pins.hash("1234"), new BigDecimal("1000.00"), CardStatus.ACTIVE));
                repository.save(new Card("4234567890123456", "Jane Doe", pins.hash("5678"), new BigDecimal("2500.00"), CardStatus.ACTIVE));
                repository.save(new Card("5123456789012345", "Alex Smith", pins.hash("1234"), new BigDecimal("1500.00"), CardStatus.ACTIVE));
            }
        };
    }
}

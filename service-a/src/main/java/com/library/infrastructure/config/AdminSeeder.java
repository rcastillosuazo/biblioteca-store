package com.library.infrastructure.config;

import com.library.domain.User;
import com.library.domain.UserRepository;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.boot.CommandLineRunner;
import org.springframework.security.crypto.password.PasswordEncoder;
import org.springframework.stereotype.Component;

@Component
public class AdminSeeder implements CommandLineRunner {

    private static final Logger log = LoggerFactory.getLogger(AdminSeeder.class);

    private final UserRepository userRepository;
    private final PasswordEncoder passwordEncoder;

    public AdminSeeder(UserRepository userRepository, PasswordEncoder passwordEncoder) {
        this.userRepository = userRepository;
        this.passwordEncoder = passwordEncoder;
    }

    @Override
    public void run(String... args) {
        if (!userRepository.existsByEmail("admin@library.com")) {
            var admin = new User(
                    "Admin",
                    "admin@library.com",
                    passwordEncoder.encode("admin123"),
                    User.Role.ADMIN
            );
            userRepository.save(admin);
            log.info("Admin user created (email: admin@library.com, password: admin123)");
        }
    }
}

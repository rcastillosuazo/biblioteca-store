package com.library.application;

import com.library.domain.User;
import com.library.domain.UserRepository;
import org.springframework.security.crypto.password.PasswordEncoder;
import org.springframework.stereotype.Service;

@Service
public class AuthUseCase {

    private final UserRepository userRepository;
    private final PasswordEncoder passwordEncoder;
    private final JwtService jwtService;

    public AuthUseCase(UserRepository userRepository, PasswordEncoder passwordEncoder, JwtService jwtService) {
        this.userRepository = userRepository;
        this.passwordEncoder = passwordEncoder;
        this.jwtService = jwtService;
    }

    public record RegisterRequest(String name, String email, String password) {}
    public record LoginRequest(String email, String password) {}
    public record AuthResponse(String token, String userId, String role) {}

    public AuthResponse register(RegisterRequest request) {
        if (userRepository.existsByEmail(request.email())) {
            throw new IllegalArgumentException("Email already registered");
        }
        var user = new User(
                request.name(),
                request.email(),
                passwordEncoder.encode(request.password()),
                User.Role.USER
        );
        userRepository.save(user);
        var token = jwtService.generateToken(user.getId(), user.getRole().name());
        return new AuthResponse(token, user.getId().toString(), user.getRole().name());
    }

    public AuthResponse login(LoginRequest request) {
        var user = userRepository.findByEmail(request.email())
                .orElseThrow(() -> new IllegalArgumentException("Invalid email or password"));
        if (!passwordEncoder.matches(request.password(), user.getPassword())) {
            throw new IllegalArgumentException("Invalid email or password");
        }
        var token = jwtService.generateToken(user.getId(), user.getRole().name());
        return new AuthResponse(token, user.getId().toString(), user.getRole().name());
    }
}

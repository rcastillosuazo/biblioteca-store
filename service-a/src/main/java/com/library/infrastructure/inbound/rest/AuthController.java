package com.library.infrastructure.inbound.rest;

import com.library.application.AuthUseCase;
import jakarta.validation.Valid;
import jakarta.validation.constraints.Email;
import jakarta.validation.constraints.NotBlank;
import org.springframework.http.HttpStatus;
import org.springframework.web.bind.annotation.*;

@RestController
@RequestMapping("/api/auth")
public class AuthController {

    private final AuthUseCase authUseCase;

    public AuthController(AuthUseCase authUseCase) {
        this.authUseCase = authUseCase;
    }

    public record RegisterRequest(
            @NotBlank String name,
            @Email @NotBlank String email,
            @NotBlank String password) {}

    public record LoginRequest(
            @Email @NotBlank String email,
            @NotBlank String password) {}

    @PostMapping("/register")
    @ResponseStatus(HttpStatus.CREATED)
    public AuthUseCase.AuthResponse register(@Valid @RequestBody RegisterRequest request) {
        return authUseCase.register(new AuthUseCase.RegisterRequest(request.name(), request.email(), request.password()));
    }

    @PostMapping("/login")
    public AuthUseCase.AuthResponse login(@Valid @RequestBody LoginRequest request) {
        return authUseCase.login(new AuthUseCase.LoginRequest(request.email(), request.password()));
    }
}

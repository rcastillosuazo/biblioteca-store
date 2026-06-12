package com.library.application;

import com.library.domain.User;
import com.library.domain.UserRepository;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.extension.ExtendWith;
import org.mockito.InjectMocks;
import org.mockito.Mock;
import org.mockito.junit.jupiter.MockitoExtension;
import org.springframework.security.crypto.password.PasswordEncoder;

import java.util.Optional;
import java.util.UUID;

import static org.junit.jupiter.api.Assertions.*;
import static org.mockito.ArgumentMatchers.any;
import static org.mockito.Mockito.*;

@ExtendWith(MockitoExtension.class)
class AuthUseCaseTest {

    @Mock
    private UserRepository userRepository;

    @Mock
    private PasswordEncoder passwordEncoder;

    @Mock
    private JwtService jwtService;

    @InjectMocks
    private AuthUseCase authUseCase;

    private UUID userId;
    private User testUser;

    @BeforeEach
    void setUp() {
        userId = UUID.randomUUID();
        testUser = new User("Test User", "test@example.com", "hashedPassword", User.Role.USER);
        try {
            var idField = User.class.getDeclaredField("id");
            idField.setAccessible(true);
            idField.set(testUser, userId);
        } catch (Exception e) {
            // ignore for testing
        }
    }

    @Test
    void register_Success_ReturnsTokenAndUserInfo() {
        when(userRepository.existsByEmail("test@example.com")).thenReturn(false);
        when(passwordEncoder.encode("password123")).thenReturn("hashedPassword");
        when(userRepository.save(any(User.class))).thenAnswer(invocation -> {
            User user = invocation.getArgument(0);
            try {
                var idField = User.class.getDeclaredField("id");
                idField.setAccessible(true);
                idField.set(user, userId);
            } catch (Exception e) {
                // ignore for testing
            }
            return user;
        });
        when(jwtService.generateToken(any(UUID.class), eq("USER"))).thenReturn("jwt-token");

        AuthUseCase.AuthResponse response = authUseCase.register(
                new AuthUseCase.RegisterRequest("Test User", "test@example.com", "password123"));

        assertNotNull(response);
        assertEquals("jwt-token", response.token());
        assertEquals("USER", response.role());
        verify(userRepository).save(any(User.class));
    }

    @Test
    void register_EmailAlreadyExists_ThrowsIllegalArgumentException() {
        when(userRepository.existsByEmail("test@example.com")).thenReturn(true);

        IllegalArgumentException exception = assertThrows(
                IllegalArgumentException.class,
                () -> authUseCase.register(
                        new AuthUseCase.RegisterRequest("Test User", "test@example.com", "password123"))
        );

        assertEquals("Email already registered", exception.getMessage());
        verify(userRepository, never()).save(any(User.class));
    }

    @Test
    void login_Success_ReturnsTokenAndUserInfo() {
        when(userRepository.findByEmail("test@example.com")).thenReturn(Optional.of(testUser));
        when(passwordEncoder.matches("password123", "hashedPassword")).thenReturn(true);
        when(jwtService.generateToken(testUser.getId(), "USER")).thenReturn("jwt-token");

        AuthUseCase.AuthResponse response = authUseCase.login(
                new AuthUseCase.LoginRequest("test@example.com", "password123"));

        assertNotNull(response);
        assertEquals("jwt-token", response.token());
        assertEquals("USER", response.role());
    }

    @Test
    void login_InvalidEmail_ThrowsIllegalArgumentException() {
        when(userRepository.findByEmail("nonexistent@example.com")).thenReturn(Optional.empty());

        IllegalArgumentException exception = assertThrows(
                IllegalArgumentException.class,
                () -> authUseCase.login(
                        new AuthUseCase.LoginRequest("nonexistent@example.com", "password123"))
        );

        assertEquals("Invalid email or password", exception.getMessage());
    }

    @Test
    void login_InvalidPassword_ThrowsIllegalArgumentException() {
        when(userRepository.findByEmail("test@example.com")).thenReturn(Optional.of(testUser));
        when(passwordEncoder.matches("wrongpassword", "hashedPassword")).thenReturn(false);

        IllegalArgumentException exception = assertThrows(
                IllegalArgumentException.class,
                () -> authUseCase.login(
                        new AuthUseCase.LoginRequest("test@example.com", "wrongpassword"))
        );

        assertEquals("Invalid email or password", exception.getMessage());
    }
}
package com.library.application;

import io.jsonwebtoken.Claims;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;

import java.util.UUID;

import static org.junit.jupiter.api.Assertions.*;

class JwtServiceTest {

    private JwtService jwtService;
    private static final String TEST_SECRET = "this-is-a-very-long-secret-key-for-testing-purposes-only-1234567890";
    private static final long TEST_EXPIRATION_MS = 3600000;

    @BeforeEach
    void setUp() {
        jwtService = new JwtService(TEST_SECRET, TEST_EXPIRATION_MS);
    }

    @Test
    void generateToken_ValidInput_ReturnsToken() {
        UUID userId = UUID.randomUUID();
        String role = "USER";

        String token = jwtService.generateToken(userId, role);

        assertNotNull(token);
        assertFalse(token.isEmpty());
    }

    @Test
    void validateToken_ValidToken_ReturnsClaims() {
        UUID userId = UUID.randomUUID();
        String role = "USER";
        String token = jwtService.generateToken(userId, role);

        Claims claims = jwtService.validateToken(token);

        assertNotNull(claims);
        assertEquals(userId.toString(), claims.getSubject());
        assertEquals(role, claims.get("role", String.class));
    }

    @Test
    void validateToken_ExpiredToken_ThrowsException() {
        JwtService expiredJwtService = new JwtService(TEST_SECRET, -1000);
        UUID userId = UUID.randomUUID();
        String token = expiredJwtService.generateToken(userId, "USER");

        assertThrows(Exception.class, () -> jwtService.validateToken(token));
    }

    @Test
    void validateToken_InvalidSignature_ThrowsException() {
        JwtService otherJwtService = new JwtService("different-secret-key-that-is-long-enough-for-hs256-1234567890", TEST_EXPIRATION_MS);
        UUID userId = UUID.randomUUID();
        String token = otherJwtService.generateToken(userId, "USER");

        assertThrows(Exception.class, () -> jwtService.validateToken(token));
    }

    @Test
    void validateToken_TamperedToken_ThrowsException() {
        UUID userId = UUID.randomUUID();
        String token = jwtService.generateToken(userId, "USER");
        String tamperedToken = token.substring(0, token.length() - 5) + "XXXXX";

        assertThrows(Exception.class, () -> jwtService.validateToken(tamperedToken));
    }

    @Test
    void generateToken_AdminRole_ReturnsTokenWithRole() {
        UUID userId = UUID.randomUUID();
        String role = "ADMIN";

        String token = jwtService.generateToken(userId, role);
        Claims claims = jwtService.validateToken(token);

        assertEquals("ADMIN", claims.get("role", String.class));
    }
}
package com.library.domain.exception;

import java.util.UUID;

public class UserNotFoundException extends RuntimeException {
    private final UUID userId;

    public UserNotFoundException(UUID userId) {
        super(String.format("User with id '%s' not found", userId));
        this.userId = userId;
    }

    public UUID getUserId() {
        return userId;
    }
}
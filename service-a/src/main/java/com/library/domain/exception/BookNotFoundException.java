package com.library.domain.exception;

import java.util.UUID;

public class BookNotFoundException extends RuntimeException {
    private final UUID bookId;

    public BookNotFoundException(UUID bookId) {
        super(String.format("Book with id '%s' not found", bookId));
        this.bookId = bookId;
    }

    public UUID getBookId() {
        return bookId;
    }
}
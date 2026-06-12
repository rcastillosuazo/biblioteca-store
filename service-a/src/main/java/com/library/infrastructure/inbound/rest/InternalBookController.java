package com.library.infrastructure.inbound.rest;

import com.library.application.BookUseCase;
import org.springframework.http.HttpStatus;
import org.springframework.web.bind.annotation.*;

import java.util.UUID;

@RestController
@RequestMapping("/internal/books")
public class InternalBookController {

    private final BookUseCase bookUseCase;

    public InternalBookController(BookUseCase bookUseCase) {
        this.bookUseCase = bookUseCase;
    }

    @GetMapping("/{id}/validate")
    @ResponseStatus(HttpStatus.OK)
    public BookUseCase.BookValidationResponse validateBook(@PathVariable UUID id) {
        return bookUseCase.validateBook(id);
    }

    @PatchMapping("/{id}/increment")
    @ResponseStatus(HttpStatus.OK)
    public BookUseCase.BookMutationResponse incrementCopies(@PathVariable UUID id) {
        return bookUseCase.incrementCopies(id);
    }

    @PatchMapping("/{id}/decrement")
    @ResponseStatus(HttpStatus.OK)
    public BookUseCase.BookMutationResponse decrementCopies(@PathVariable UUID id) {
        return bookUseCase.decrementCopies(id);
    }
}
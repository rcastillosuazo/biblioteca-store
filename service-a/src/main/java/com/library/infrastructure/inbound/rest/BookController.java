package com.library.infrastructure.inbound.rest;

import com.library.application.BookUseCase;
import jakarta.validation.Valid;
import jakarta.validation.constraints.Min;
import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.NotNull;
import org.springframework.data.domain.Page;
import org.springframework.data.domain.Pageable;
import org.springframework.http.HttpStatus;
import org.springframework.web.bind.annotation.*;

import java.util.UUID;

@RestController
@RequestMapping("/api/books")
public class BookController {

    private final BookUseCase bookUseCase;

    public BookController(BookUseCase bookUseCase) {
        this.bookUseCase = bookUseCase;
    }

    public record CreateBookRequest(
            @NotBlank String title,
            @NotBlank String author,
            @NotBlank String isbn,
            @NotNull Integer year,
            @NotBlank String genre,
            @NotNull @Min(0) Integer copies) {}

    public record UpdateBookRequest(
            @NotBlank String title,
            @NotBlank String author,
            @NotBlank String isbn,
            @NotNull Integer year,
            @NotBlank String genre,
            @NotNull @Min(0) Integer copies) {}

    @GetMapping
    public Page<BookUseCase.BookResponse> listBooks(
            @RequestParam(required = false) String author,
            @RequestParam(required = false) String genre,
            @RequestParam(required = false) Boolean available,
            Pageable pageable) {
        return bookUseCase.listBooks(author, genre, available, pageable);
    }

    @GetMapping("/{id}")
    public BookUseCase.BookResponse getBook(@PathVariable UUID id) {
        return bookUseCase.getBook(id);
    }

    @PostMapping
    @ResponseStatus(HttpStatus.CREATED)
    public BookUseCase.BookResponse createBook(@Valid @RequestBody CreateBookRequest request) {
        return bookUseCase.createBook(new BookUseCase.CreateBookRequest(
                request.title(), request.author(), request.isbn(),
                request.year(), request.genre(), request.copies()));
    }

    @PutMapping("/{id}")
    public BookUseCase.BookResponse updateBook(@PathVariable UUID id, @Valid @RequestBody UpdateBookRequest request) {
        return bookUseCase.updateBook(id, new BookUseCase.UpdateBookRequest(
                request.title(), request.author(), request.isbn(),
                request.year(), request.genre(), request.copies()));
    }

    @DeleteMapping("/{id}")
    @ResponseStatus(HttpStatus.NO_CONTENT)
    public void deleteBook(@PathVariable UUID id) {
        bookUseCase.deleteBook(id);
    }
}

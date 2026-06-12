package com.library.application;

import com.library.domain.Book;
import com.library.domain.BookRepository;
import com.library.domain.exception.BookNotFoundException;
import jakarta.persistence.criteria.Predicate;
import org.springframework.data.domain.Page;
import org.springframework.data.domain.Pageable;
import org.springframework.data.jpa.domain.Specification;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

import java.util.ArrayList;
import java.util.List;
import java.util.UUID;

@Service
@Transactional(readOnly = true)
public class BookUseCase {

    private final BookRepository bookRepository;

    public BookUseCase(BookRepository bookRepository) {
        this.bookRepository = bookRepository;
    }

    public record CreateBookRequest(String title, String author, String isbn, Integer year, String genre, Integer copies) {}
    public record UpdateBookRequest(String title, String author, String isbn, Integer year, String genre, Integer copies) {}

    public record BookResponse(
            UUID id, String title, String author, String isbn,
            Integer year, String genre, Integer copies) {
        static BookResponse from(Book b) {
            return new BookResponse(b.getId(), b.getTitle(), b.getAuthor(), b.getIsbn(),
                    b.getYear(), b.getGenre(), b.getCopies());
        }
    }

    public record BookValidationResponse(boolean exists, int availableCopies, String message) {}
    public record BookMutationResponse(boolean success, int availableCopies, String message) {}

    public Page<BookResponse> listBooks(String author, String genre, Boolean available, Pageable pageable) {
        Specification<Book> spec = (root, query, cb) -> {
            List<Predicate> predicates = new ArrayList<>();
            if (author != null && !author.isBlank()) {
                predicates.add(cb.like(cb.lower(root.get("author")), "%" + author.toLowerCase() + "%"));
            }
            if (genre != null && !genre.isBlank()) {
                predicates.add(cb.like(cb.lower(root.get("genre")), "%" + genre.toLowerCase() + "%"));
            }
            if (Boolean.TRUE.equals(available)) {
                predicates.add(cb.greaterThan(root.get("copies"), 0));
            }
            return cb.and(predicates.toArray(new Predicate[0]));
        };
        return bookRepository.findAll(spec, pageable).map(BookResponse::from);
    }

    public BookResponse getBook(UUID id) {
        return bookRepository.findById(id)
                .map(BookResponse::from)
                .orElseThrow(() -> new BookNotFoundException(id));
    }

    @Transactional
    public BookResponse createBook(CreateBookRequest request) {
        if (bookRepository.findByIsbn(request.isbn()).isPresent()) {
            throw new IllegalArgumentException("ISBN already exists");
        }
        var book = new Book(request.title(), request.author(), request.isbn(),
                request.year(), request.genre(), request.copies());
        bookRepository.save(book);
        return BookResponse.from(book);
    }

    @Transactional
    public BookResponse updateBook(UUID id, UpdateBookRequest request) {
        var book = bookRepository.findById(id)
                .orElseThrow(() -> new BookNotFoundException(id));
        book.setTitle(request.title());
        book.setAuthor(request.author());
        book.setIsbn(request.isbn());
        book.setYear(request.year());
        book.setGenre(request.genre());
        book.setCopies(request.copies());
        bookRepository.save(book);
        return BookResponse.from(book);
    }

    @Transactional
    public void deleteBook(UUID id) {
        if (!bookRepository.existsById(id)) {
            throw new BookNotFoundException(id);
        }
        bookRepository.deleteById(id);
    }

    public BookValidationResponse validateBook(UUID id) {
        return bookRepository.findById(id)
                .map(book -> new BookValidationResponse(true, book.getCopies(), null))
                .orElseThrow(() -> new BookNotFoundException(id));
    }

    @Transactional
    public BookMutationResponse incrementCopies(UUID id) {
        int rowsAffected = bookRepository.incrementCopies(id);
        if (rowsAffected == 0) {
            throw new BookNotFoundException(id);
        }
        Book book = bookRepository.findById(id).orElseThrow(() -> new BookNotFoundException(id));
        return new BookMutationResponse(true, book.getCopies(), null);
    }

    @Transactional
    public BookMutationResponse decrementCopies(UUID id) {
        int rowsAffected = bookRepository.decrementCopiesIfAvailable(id);
        if (rowsAffected == 0) {
            if (!bookRepository.existsById(id)) {
                throw new BookNotFoundException(id);
            }
            return new BookMutationResponse(false, 0, "No copies available");
        }
        Book book = bookRepository.findById(id).orElseThrow(() -> new BookNotFoundException(id));
        return new BookMutationResponse(true, book.getCopies(), null);
    }
}

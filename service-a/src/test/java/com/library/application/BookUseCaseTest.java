package com.library.application;

import com.library.domain.Book;
import com.library.domain.BookRepository;
import com.library.domain.exception.BookNotFoundException;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.extension.ExtendWith;
import org.mockito.InjectMocks;
import org.mockito.Mock;
import org.mockito.junit.jupiter.MockitoExtension;
import org.springframework.data.domain.Page;
import org.springframework.data.domain.PageImpl;
import org.springframework.data.domain.PageRequest;
import org.springframework.data.domain.Pageable;
import org.springframework.data.jpa.domain.Specification;

import java.util.List;
import java.util.Optional;
import java.util.UUID;

import static org.junit.jupiter.api.Assertions.*;
import static org.mockito.ArgumentMatchers.any;
import static org.mockito.Mockito.*;

@ExtendWith(MockitoExtension.class)
class BookUseCaseTest {

    @Mock
    private BookRepository bookRepository;

    @InjectMocks
    private BookUseCase bookUseCase;

    private UUID bookId;
    private Book testBook;

    @BeforeEach
    void setUp() {
        bookId = UUID.randomUUID();
        testBook = new Book("Test Book", "Author Name", "978-0-13-468599-1", 2024, "Fiction", 5);
    }

    @Test
    void getBook_Exists_ReturnsBookResponse() {
        when(bookRepository.findById(bookId)).thenReturn(Optional.of(testBook));

        BookUseCase.BookResponse response = bookUseCase.getBook(bookId);

        assertNotNull(response);
        assertEquals("Test Book", response.title());
        assertEquals("Author Name", response.author());
        assertEquals(5, response.copies());
    }

    @Test
    void getBook_NotExists_ThrowsBookNotFoundException() {
        when(bookRepository.findById(bookId)).thenReturn(Optional.empty());

        BookNotFoundException exception = assertThrows(
                BookNotFoundException.class,
                () -> bookUseCase.getBook(bookId)
        );

        assertEquals(bookId, exception.getBookId());
        assertTrue(exception.getMessage().contains(bookId.toString()));
    }

    @Test
    void createBook_NewISBN_Success() {
        when(bookRepository.findByIsbn("978-0-13-468599-1")).thenReturn(Optional.empty());
        when(bookRepository.save(any(Book.class))).thenAnswer(invocation -> invocation.getArgument(0));

        BookUseCase.BookResponse response = bookUseCase.createBook(
                new BookUseCase.CreateBookRequest("Test Book", "Author Name", "978-0-13-468599-1", 2024, "Fiction", 5));

        assertNotNull(response);
        assertEquals("Test Book", response.title());
        verify(bookRepository).save(any(Book.class));
    }

    @Test
    void createBook_DuplicateISBN_ThrowsIllegalArgumentException() {
        when(bookRepository.findByIsbn("978-0-13-468599-1")).thenReturn(Optional.of(testBook));

        IllegalArgumentException exception = assertThrows(
                IllegalArgumentException.class,
                () -> bookUseCase.createBook(
                        new BookUseCase.CreateBookRequest("Test Book", "Author Name", "978-0-13-468599-1", 2024, "Fiction", 5))
        );

        assertEquals("ISBN already exists", exception.getMessage());
        verify(bookRepository, never()).save(any(Book.class));
    }

    @Test
    void listBooks_WithFilters_ReturnsPagedResults() {
        Page<Book> bookPage = new PageImpl<>(List.of(testBook));
        when(bookRepository.findAll(any(Specification.class), any(Pageable.class))).thenReturn(bookPage);

        Page<BookUseCase.BookResponse> result = bookUseCase.listBooks("Author", "Fiction", true, PageRequest.of(0, 10));

        assertNotNull(result);
        assertEquals(1, result.getTotalElements());
        assertEquals("Test Book", result.getContent().get(0).title());
    }

    @Test
    void updateBook_Exists_Success() {
        when(bookRepository.findById(bookId)).thenReturn(Optional.of(testBook));
        when(bookRepository.save(any(Book.class))).thenAnswer(invocation -> invocation.getArgument(0));

        BookUseCase.BookResponse response = bookUseCase.updateBook(bookId,
                new BookUseCase.UpdateBookRequest("Updated Title", "Author Name", "978-0-13-468599-1", 2025, "Fiction", 3));

        assertNotNull(response);
        assertEquals("Updated Title", response.title());
        assertEquals(3, response.copies());
    }

    @Test
    void updateBook_NotExists_ThrowsBookNotFoundException() {
        when(bookRepository.findById(bookId)).thenReturn(Optional.empty());

        assertThrows(BookNotFoundException.class,
                () -> bookUseCase.updateBook(bookId,
                        new BookUseCase.UpdateBookRequest("Updated Title", "Author Name", "978-0-13-468599-1", 2025, "Fiction", 3)));
    }

    @Test
    void deleteBook_Exists_Success() {
        when(bookRepository.existsById(bookId)).thenReturn(true);

        assertDoesNotThrow(() -> bookUseCase.deleteBook(bookId));
        verify(bookRepository).deleteById(bookId);
    }

    @Test
    void deleteBook_NotExists_ThrowsBookNotFoundException() {
        when(bookRepository.existsById(bookId)).thenReturn(false);

        assertThrows(BookNotFoundException.class,
                () -> bookUseCase.deleteBook(bookId));
        verify(bookRepository, never()).deleteById(any());
    }

    @Test
    void validateBook_Exists_ReturnsValidationResponse() {
        when(bookRepository.findById(bookId)).thenReturn(Optional.of(testBook));

        BookUseCase.BookValidationResponse response = bookUseCase.validateBook(bookId);

        assertNotNull(response);
        assertTrue(response.exists());
        assertEquals(5, response.availableCopies());
    }

    @Test
    void validateBook_NotExists_ThrowsBookNotFoundException() {
        when(bookRepository.findById(bookId)).thenReturn(Optional.empty());

        assertThrows(BookNotFoundException.class,
                () -> bookUseCase.validateBook(bookId));
    }

    @Test
    void decrementCopies_Success() {
        when(bookRepository.decrementCopiesIfAvailable(bookId)).thenReturn(1);
        when(bookRepository.findById(bookId)).thenReturn(Optional.of(testBook));

        BookUseCase.BookMutationResponse response = bookUseCase.decrementCopies(bookId);

        assertTrue(response.success());
        assertEquals(5, response.availableCopies());
    }

    @Test
    void decrementCopies_NoCopiesAvailable_ReturnsFailure() {
        when(bookRepository.decrementCopiesIfAvailable(bookId)).thenReturn(0);
        when(bookRepository.existsById(bookId)).thenReturn(true);

        BookUseCase.BookMutationResponse response = bookUseCase.decrementCopies(bookId);

        assertFalse(response.success());
        assertEquals("No copies available", response.message());
    }

    @Test
    void decrementCopies_BookNotFound_ThrowsException() {
        when(bookRepository.decrementCopiesIfAvailable(bookId)).thenReturn(0);
        when(bookRepository.existsById(bookId)).thenReturn(false);

        assertThrows(BookNotFoundException.class,
                () -> bookUseCase.decrementCopies(bookId));
    }

    @Test
    void incrementCopies_Success() {
        when(bookRepository.incrementCopies(bookId)).thenReturn(1);
        when(bookRepository.findById(bookId)).thenReturn(Optional.of(testBook));

        BookUseCase.BookMutationResponse response = bookUseCase.incrementCopies(bookId);

        assertTrue(response.success());
        assertEquals(5, response.availableCopies());
    }

    @Test
    void incrementCopies_BookNotFound_ThrowsException() {
        when(bookRepository.incrementCopies(bookId)).thenReturn(0);

        assertThrows(BookNotFoundException.class,
                () -> bookUseCase.incrementCopies(bookId));
    }
}
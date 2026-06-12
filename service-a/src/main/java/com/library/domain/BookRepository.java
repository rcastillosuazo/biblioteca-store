package com.library.domain;

import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.data.jpa.repository.JpaSpecificationExecutor;
import org.springframework.data.jpa.repository.Modifying;
import org.springframework.data.jpa.repository.Query;
import org.springframework.data.repository.query.Param;

import java.util.Optional;
import java.util.UUID;

public interface BookRepository extends JpaRepository<Book, UUID>, JpaSpecificationExecutor<Book> {
    Optional<Book> findByIsbn(String isbn);

    @Modifying
    @Query("UPDATE Book b SET b.copies = b.copies - 1, b.version = b.version + 1 " +
           "WHERE b.id = :id AND b.copies > 0")
    int decrementCopiesIfAvailable(@Param("id") UUID id);

    @Modifying
    @Query("UPDATE Book b SET b.copies = b.copies + 1, b.version = b.version + 1 " +
           "WHERE b.id = :id")
    int incrementCopies(@Param("id") UUID id);
}

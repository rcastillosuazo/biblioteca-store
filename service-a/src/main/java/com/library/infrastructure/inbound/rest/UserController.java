package com.library.infrastructure.inbound.rest;

import com.library.application.UserUseCase;
import jakarta.validation.Valid;
import jakarta.validation.constraints.Email;
import jakarta.validation.constraints.NotBlank;
import org.springframework.http.HttpStatus;
import org.springframework.web.bind.annotation.*;

import java.util.List;
import java.util.UUID;

@RestController
@RequestMapping("/api/users")
public class UserController {

    private final UserUseCase userUseCase;

    public UserController(UserUseCase userUseCase) {
        this.userUseCase = userUseCase;
    }

    public record CreateUserRequest(
            @NotBlank String name,
            @Email @NotBlank String email,
            @NotBlank String password,
            @NotBlank String role) {}

    public record UpdateUserRequest(
            @NotBlank String name,
            @Email @NotBlank String email,
            String password,
            @NotBlank String role) {}

    @GetMapping
    public List<UserUseCase.UserResponse> listUsers() {
        return userUseCase.listUsers();
    }

    @GetMapping("/{id}")
    public UserUseCase.UserResponse getUser(@PathVariable UUID id) {
        return userUseCase.getUser(id);
    }

    @PostMapping
    @ResponseStatus(HttpStatus.CREATED)
    public UserUseCase.UserResponse createUser(@Valid @RequestBody CreateUserRequest request) {
        return userUseCase.createUser(new UserUseCase.CreateUserRequest(
                request.name(), request.email(), request.password(), request.role()));
    }

    @PutMapping("/{id}")
    public UserUseCase.UserResponse updateUser(@PathVariable UUID id, @Valid @RequestBody UpdateUserRequest request) {
        return userUseCase.updateUser(id, new UserUseCase.UpdateUserRequest(
                request.name(), request.email(), request.password(), request.role()));
    }
}

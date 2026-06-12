# Checklist de Implementación

## 📦 Infraestructura

- [x] Crear `docker-compose.yml` con postgres-a, postgres-b, service-a, service-b
- [x] Crear `.env.example` con variables
- [x] Crear carpetas `service-a/` y `service-b/`
- [x] Configurar networks y healthchecks en docker-compose

---

## 🟢 Service A — Java / Spring Boot 3+

### Proyecto base
- [x] Inicializar proyecto con Spring Initializr (Spring Web, Spring Data JPA, Spring Security, Validation, Flyway, PostgreSQL Driver)
- [x] Configurar `application.yml` (datasource, flyway, jwt.secret, server.port=8080)
- [x] Configurar `Dockerfile` (multi-stage build)

### Dominio (domain/)
- [x] Crear `Book` (UUID id, title, author, isbn, year, genre, copies, timestamps)
- [x] Crear `User` (UUID id, name, email, password bcrypt, role ADMIN/USER, timestamps)
- [x] Crear `BookRepository` (interfaz — port outbound)
- [x] Crear `UserRepository` (interfaz — port outbound)

### Casos de uso (application/)
- [x] `AuthUseCase`: login (validar credenciales → JWT), register
- [x] `BookUseCase`: CRUD + listar con filtros (author, genre, available) + paginación
- [x] `UserUseCase`: CRUD (solo admin)
- [x] `JwtService`: generar y validar JWT (HMAC-SHA256, claims: sub, role, iat, exp)

### Adaptadores inbound (infrastructure/inbound/rest/)
- [x] `AuthController`: POST /api/auth/login, POST /api/auth/register
- [x] `BookController`: GET/POST/PUT/DELETE /api/books (con paginación y filtros)
- [x] `UserController`: GET/POST/PUT /api/users
- [x] `HealthController`: GET /health

### Adaptadores outbound (infrastructure/outbound/)
- [x] `JpaBookRepository` implements BookRepository (Spring Data JPA)
- [x] `JpaUserRepository` implements UserRepository (Spring Data JPA)

### Endpoints internos (para Service B)
- [x] `InternalAuthController`: GET /internal/auth/validate
- [x] `InternalBookController`: GET /internal/books/{id}/validate
- [x] `InternalBookController`: PATCH /internal/books/{id}/decrement
- [x] `InternalBookController`: PATCH /internal/books/{id}/increment

### Seguridad
- [x] `JwtAuthFilter` (OncePerRequestFilter)
- [x] `SecurityConfig` (SecurityFilterChain)
- [x] `PasswordEncoder` bean (BCrypt)
- [x] `AdminSeeder` (CommandLineRunner: crea admin en startup)
- [x] `GlobalExceptionHandler` (manejo centralizado de errores RFC 7807)

### Migraciones Flyway
- [x] `V1__create_users_table.sql`
- [x] `V2__create_books_table.sql`
- [~] `V3__seed_admin_user.sql` → reemplazado por `AdminSeeder.java`

### Tests
- [ ] `AuthServiceTest`: login success, invalid credentials, expired token
- [ ] `BookServiceTest`: CRUD, pagination, filters
- [ ] `JwtServiceTest`: generate + validate, expired, invalid signature
- [ ] `InternalBookValidationTest`: validate exists, no copies

---

## 🔵 Service B — Go / Chi + pgx

### Proyecto base
- [x] `go mod init` con dependencias (chi v5, lib/pq)
- [x] Crear estructura de carpetas (cmd/, internal/)
- [x] Configurar `Dockerfile` (multi-stage: golang build → alpine runtime)
- [x] Crear `cmd/server/main.go` (carga config, conecta DB, migraciones, servidor Chi, graceful shutdown)

### Dominio (internal/domain/)
- [x] `Loan` struct (ID, UserID, BookID, Status, BorrowedAt, ReturnedAt, CreatedAt)
- [x] `LoanRepository` interface (Save, FindByID, FindActiveByUserID, FindHistoryByUserID)
- [x] `BookValidator` interface (Validate, DecrementCopies)
- [x] `AuthValidator` interface (ValidateToken)

### Casos de uso (internal/application/)
- [x] `LoanUseCase`: RegisterLoan, ReturnLoan, ListActiveLoans, ListLoanHistory
- [x] Errores domain: ErrBookNotExists, ErrNoCopiesAvailable, ErrLoanNotFound, ErrLoanAlreadyReturned

### Adaptadores inbound (internal/adapters/inbound/http/)
- [x] `LoanHandler`: POST /api/loans, POST /api/loans/{id}/return, GET /api/loans/active, GET /api/loans/history
- [x] `AuthMiddleware`: extrae JWT, llama a AuthValidator, inyecta userID/role en context
- [x] Router Chi configurado en main.go con middleware (Logger, Recoverer, RequestID, Timeout)

### Adaptadores outbound (internal/adapters/outbound/)
- [x] `PostgresLoanRepository` (database/sql + lib/pq)
- [x] `BookHTTPValidator`: llama a Service A `/internal/books/{id}/validate` y `/decrement`
- [x] `AuthHTTPValidator`: llama a Service A `/internal/auth/validate`
- [x] Migraciones SQL inline en main.go (CREATE TABLE loans, índices)

### Configuración
- [x] Cargar config desde variables de entorno (SERVER_PORT, DATABASE_URL, SERVICE_A_URL)
- [x] Graceful shutdown con signal.Notify (SIGINT, SIGTERM)

### Tests
- [ ] `RegisterLoan_Success`
- [ ] `RegisterLoan_BookNotExists`
- [ ] `RegisterLoan_NoCopies`
- [ ] `ReturnLoan_Success`
- [ ] `ReturnLoan_AlreadyReturned`
- [ ] `ListActiveLoans`
- [x] `ListLoanHistory`

---

## 🔗 Integración

- [x] Verificar `docker compose up` levanta todo
- [x] Verificar healthchecks
- [x] Probar flujo completo manual (Postman collection)
- [x] Probar casos borde (JWT inválido, libro inexistente, sin copias)

---

## 📄 Documentación

- [x] `README.md` (arquitectura, decisiones técnicas justificadas, trade-offs, flujo completo, instrucciones)
- [x] `CHECKLIST.md` (este archivo)
- [x] Postman collection (`postman_collection.json` — 12 requests)
- [ ] BONUS: gRPC + adaptadores

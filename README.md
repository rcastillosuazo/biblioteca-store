# Library Management System

Prueba técnica — Sistema de gestión de biblioteca compuesto por dos microservicios independientes.

## Arquitectura

```
CLIENTE
  │
  ├── :8080 → Service A (Spring Boot 3+)
  │              ├── /api/auth/*        → registro, login, JWT
  │              ├── /api/books/*       → CRUD libros con filtros y paginación
  │              ├── /api/users/*       → CRUD usuarios (solo admin)
   │              └── /internal/*        → endpoints solo para Service B
   │                      ├── auth/validate       → validar JWT
   │                      ├── books/{id}/validate → validar libro y copias
   │                      ├── books/{id}/decrement → descontar copia
   │                      └── books/{id}/increment → reponer copia
  │
  └── :8081 → Service B (Go + Chi + pgx)
                 └── /api/loans/*       → gestión de préstamos
                        ├── POST /             → registrar préstamo
                        ├── POST /{id}/return  → devolver libro
                        ├── GET /active        → préstamos activos (paginado)
                        └── GET /history       → histórico de devueltos (paginado)
```

### Comunicación entre servicios

La única comunicación es de **Service B → Service A**:

| Llamada | Propósito |
|---------|-----------|
| `A: GET /internal/auth/validate` | B valida JWT delegando en A |
| `A: GET /internal/books/{id}/validate` | B verifica que el libro existe y tiene copias |
| `A: PATCH /internal/books/{id}/decrement` | B descuenta una copia disponible |

Service A **nunca** llama a Service B. Cada servicio es dueño absoluto de su dominio.

---

## Decisiones Técnicas

### Java + Spring Boot 3+ (Service A)

**Elección:** Spring Boot 3.4 con Java 21 sobre NestJS.

**Razones:**
- Spring Boot 3.4 ofrece un ecosistema maduro para hex architecture: inyección de dependencias nativa, soporte para `application.yml` con profiles, y facilidad para implementar ports & adapters via interfaces + `@Component`
- JPA/Hibernate integrado con Spring Data elimina boilerplate de repositorios
- Spring Security + JWT Filter permite una separación limpia entre auth y lógica de negocio
- Soporte nativo para RFC 7807 (ProblemDetail) para errores consistentes
- Flyway para migraciones versionadas — la BD es tratada como artefacto del código

### Go + Chi + database/sql + pgx (Service B)

**Elección:** Chi sobre Gin/Echo/Fiber.

**Razones:**
- Chi es el framework más **idiomático de Go** — trabaja directamente con `http.Handler` y `context.Context` del stdlib, sin capas de abstracción. La evaluación explícitamente pide que el código en Go "se vea idiomático y no como Java o Node escrito con sintaxis de Go"
- Gin/Echo usan contextos custom (gin.Context, echo.Context), lo que rompe con la filosofía de Go de depender del stdlib
- Fiber es controversial en la comunidad Go por no ser idiomático
- Para 4 endpoints, Chi es liviano y suficiente

**database/sql + pgx sobre GORM:**
- El dominio de préstamos es simple — no justifica la magia de un ORM
- GORM oculta queries, puede generar N+1 y tiene errores opacos
- `database/sql` + pgx da control explícito sobre cada query y transacción
- El manejo de errores explícito (`err != nil`) es la forma idiomática de Go — la evaluación valora "manejo de errores idiomático de Go (errores como valores, no panics)"

### JWT Delegado a Service A

Ambos servicios comparten la misma `JWT_SECRET` vía `.env`. Service B **no tiene lógica de JWT** — delega la validación completa a Service A:

1. B recibe request con `Authorization: Bearer <token>`
2. B extrae el token y llama a `GET /internal/auth/validate`
3. A verifica firma HMAC-SHA256, expiración, y extrae claims
4. A devuelve `{valid, userId, role}`
5. B usa `userId` y `role` para la lógica del préstamo

**Por qué no validar JWT en B:**
- A es la única fuente de verdad para auth — si se rota la clave o se migra a OAuth2, solo cambia A
- B no necesita conocer el algoritmo ni el secreto — es pura delegación
- Si en el futuro se agregan más servicios, todos validan contra A (patrón "Auth Service")

### PostgreSQL Separados

Cada servicio tiene su propia instancia PostgreSQL:

| Servicio | Base de datos | Esquema |
|----------|--------------|---------|
| Service A | `library_db` | `books`, `users` |
| Service B | `loans_db` | `loans` |

**Razones:**
- Cada servicio es dueño absoluto de sus datos. Si B necesita cambiar su schema de préstamos, no coordina con A
- Sin shared database = sin acoplamiento a nivel de BD
- Escalamiento independiente: B puede tener replicación sin afectar a A
- Si un servicio corrompe datos, no afecta al otro

**Contraparte:** no hay FK entre `loans.book_id` y `books.id`. La consistencia entre servicios es **eventual** — ver Trade-offs.

### Sin Proxy / API Gateway

Los servicios exponen puertos directos (8080, 8081). Esto es intencional:

- Transparencia total para depuración
- Sin middleboxes que añadan latencia o complejidad operativa
- Si se necesita unificar en el futuro, agregar nginx en Docker Compose requiere **cero cambios en el código** — solo se ajustan los puertos expuestos

---

## Flujo Completo: Préstamo

```
1. Cliente → A: POST /api/auth/login
   A: valida credenciales, genera JWT
   A → Cliente: { token, userId }

2. Cliente → A: GET /api/books?available=true
   A: consulta BD, filtra, paginación
   A → Cliente: { content: [...], page, size, totalElements }

3. Cliente → B: POST /api/loans  (Authorization: Bearer JWT, body: { bookId })
   B: extrae token → GET A/internal/auth/validate → { valid, userId }
   B: GET A/internal/books/{bookId}/validate → { exists, availableCopies }
   B: si válido, INSERT en loans_db
   B: PATCH A/internal/books/{bookId}/decrement → { remainingCopies }
   B → Cliente: 201 Created { loan }

4. Cliente → B: GET /api/loans/active?page=1&limit=20 (JWT)
   B: valida token con A → consulta loans activos del user → respuesta paginada

5. Cliente → B: POST /api/loans/{loanId}/return (JWT)
   B: valida token con A → UPDATE status=RETURNED → response
```

---

## Instrucciones de Levantamiento

```bash
# 1. Clonar el repositorio
git clone <url>
cd grupo-mariposa

# 2. Copiar y configurar variables de entorno
cp .env.example .env
# Editar .env si es necesario (los valores por defecto funcionan para desarrollo local)

# 3. Iniciar todo con Docker Compose
docker compose up --build

# 4. Verificar que los servicios están corriendo
curl http://localhost:8080/health
curl http://localhost:8081/health

# 5. Probar el flujo completo
#   - Importar postman_collection.json en Postman
#   - Ejecutar en orden: 1→2→3→4→...→12
```

### Puertos

| Servicio | Puerto |
|----------|--------|
| Service A (Spring Boot) | `:8080` |
| Service B (Go) | `:8081` |
| Postgres A | `:5432` (solo interno Docker) |
| Postgres B | `:5432` (solo interno Docker) |

---

## Tests

### Service A (Java — JUnit 5 + Mockito)

| Test | Tipo | Propósito |
|------|------|-----------|
| `AuthServiceTest` | Unitario | Login exitoso, credenciales inválidas, token expirado |
| `BookServiceTest` | Unitario | CRUD, paginación, filtros por autor/género/disponibilidad |
| `JwtServiceTest` | Unitario | Generar y validar token, firma inválida, expiración |
| `InternalBookValidationTest` | Integración | Validar libro existe/sin copias (mock repository) |

```bash
cd service-a
./mvnw test
```

### Service B (Go — testing + httptest)

| Test | Propósito |
|------|-----------|
| `RegisterLoan_Success` | Book existe con copias → loan creado |
| `RegisterLoan_BookNotExists` | Book no existe en A → 422 |
| `RegisterLoan_NoCopies` | Book existe sin copias → 422 |
| `ReturnLoan_Success` | Loan activo → devuelto |
| `ReturnLoan_AlreadyReturned` | Loan ya devuelto → 422 |
| `ListActiveLoans` | Préstamos activos paginados |
| `ListLoanHistory` | Historial paginado de préstamos devueltos |

```bash
cd service-b
go test ./...
```

---

## Trade-offs y Consistencia

### Ventana de Inconsistencia

El flujo de préstamo tiene una ventana de inconsistencia entre el momento en que B registra el préstamo y A descuenta la copia:

```
1. B registra loan en loans_db  → OK
2. B → PATCH decrement en A     → ❌ FALLA (network, crash)
```

En este escenario, el préstamo queda registrado en B pero la copia no se descuenta en A.

**Mitigación en este proyecto:** la probabilidad es baja (misma red Docker, petición síncrona). Para producción se implementaría:

- **Saga compensatoria:** si el decrement falla, B revierte el préstamo (DELETE en loans_db)
- **Worker de reconciliación:** job periódico que compara préstamos activos con copias disponibles y corrige

---

## Estructura del Repositorio

```
/
├── docker-compose.yml        # Infraestructura completa
├── .env.example              # Variables de entorno
├── CHECkLIST.md              # Checklist granular de implementación
├── README.md                 # Esta documentación
├── postman_collection.json   # Colección Postman para pruebas
│
├── service-a/                # Spring Boot 3+ (Java 21)
│   ├── Dockerfile
│   ├── pom.xml
│   └── src/main/java/com/library/
│       ├── LibraryApplication.java
│       ├── domain/           # Entidades y repositorios (ports)
│       ├── application/      # Casos de uso
│       └── infrastructure/
│           ├── inbound/rest/ # REST controllers (adapters)
│           └── config/       # Security, error handling
│
└── service-b/                # Go 1.24 + Chi + pgx
    ├── Dockerfile
    ├── go.mod
    ├── cmd/server/main.go
    └── internal/
        ├── domain/           # Entidades e interfaces (ports)
        ├── application/      # Casos de uso
        └── adapters/
            ├── inbound/http/ # HTTP handlers
            └── outbound/     # Persistencia y validators
```

## Bonus (no implementado — próximo milestone)

- [ ] **gRPC:** proto compartido + adaptadores gRPC en ambos servicios (Strategy Pattern para elegir HTTP vs gRPC en runtime)
- [ ] **Rate limiting** con Resilience4j (Service A) y middleware custom (Service B)
- [ ] **OpenAPI/Swagger** documentación en Service A (springdoc-openapi)
- [ ] **GitHub Actions** CI corriendo tests de ambos servicios

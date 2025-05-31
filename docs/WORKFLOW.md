# Go User API Workflow Documentation

## Overview

This document describes the primary workflows and conceptual diagrams of the Go User Management API. It provides a visual understanding of how different components interact within the application, following Clean Architecture principles.

## Architectural Layers

The application is structured into distinct layers, each with specific responsibilities. This separation promotes modularity, testability, and maintainability.

```mermaid
graph TD
    A[Presentation Layer<br/>internal/presentation/http<br/>(Handlers, Middleware, Routes)] --> B(Application Layer<br/>internal/application<br/>(UserService, Validation));
    B --> C(Domain Layer<br/>internal/domain/user<br/>(Entities, Interfaces, DTOs));
    B --> D(Infrastructure Layer<br/>internal/infrastructure<br/>(Database, Repositories, Logger));
    D -.-> C; 
    
    subgraph External Systems
        E(PostgreSQL Database)
    end
    D --> E;

    style A fill:#f9f,stroke:#333,stroke-width:2px
    style B fill:#ccf,stroke:#333,stroke-width:2px
    style C fill:#cfc,stroke:#333,stroke-width:2px
    style D fill:#ffc,stroke:#333,stroke-width:2px
    style E fill:#eee,stroke:#333,stroke-width:2px
```

### Layer Descriptions:

* **Presentation Layer (`internal/presentation/`)**
  - HTTP Handlers: Process incoming requests and format responses
  - Middleware: Handles cross-cutting concerns (logging, CORS, error handling)
  - Routes: Defines API endpoints and their corresponding handlers

* **Application Layer (`internal/application/`)**
  - UserService: Implements core business logic and use cases
  - Validation: Handles request validation using validator
  - Orchestrates operations between domain entities and infrastructure

* **Domain Layer (`internal/domain/`)**
  - User Entity: Core business entity with validation rules
  - DTOs: Request/response structures (CreateUserRequest, UpdateUserRequest)
  - Interfaces: Defines contracts for infrastructure components

* **Infrastructure Layer (`internal/infrastructure/`)**
  - Database: PostgreSQL connection and migrations
  - Repositories: Implements data access logic
  - Logger: Centralized logging implementation

## Request-Response Flow

```mermaid
sequenceDiagram
    participant Client
    participant MW as Middleware
    participant H as HTTP Handler
    participant S as UserService
    participant R as UserRepository
    participant DB as PostgreSQL

    Client->>+MW: HTTP Request
    MW->>MW: Apply CORS, Logging
    MW->>+H: Forward Request
    
    alt GET /api/v1/users/:id
        H->>+S: GetUserByID(ctx, id)
        S->>+R: GetByID(ctx, id)
        R->>+DB: SELECT * FROM users WHERE id = ?
        DB-->>-R: User data
        R-->>-S: User entity
        S-->>-H: User or error
        
        alt User found
            H-->>MW: 200 OK + User JSON
        else User not found
            H-->>MW: 404 Not Found
        end
    
    else POST /api/v1/users
        H->>+S: CreateUser(ctx, createReq)
        S->>S: Validate request
        S->>+R: ExistsByEmail(ctx, email)
        R->>+DB: SELECT 1 FROM users WHERE email = ?
        DB-->>-R: 0 rows
        R-->>-S: false
        
        S->>S: Create new User entity
        S->>+R: Create(ctx, user)
        R->>+DB: INSERT INTO users (...)
        DB-->>-R: User created
        R-->>-S: User created
        S-->>-H: Created user
        H-->>MW: 201 Created + User JSON
    end
    
    MW-->>-Client: HTTP Response

    Note over Client,DB: Error handling at each layer
    Note over S: Business logic and validation
    Note over R: Data access and mapping

This layered approach ensures that each part of the application has a distinct responsibility, making the system easier to understand, develop, and maintain.

## User Workflows

### 1. User Registration/Creation

```mermaid
sequenceDiagram
    participant C as Client
    participant H as HTTP Handler
    participant S as UserService
    participant R as UserRepository
    participant DB as Database

    C->>+H: POST /api/v1/users
    Note right of C: {<br/>  "first_name": "John",<br/>  "last_name": "Doe",<br/>  "email": "john.doe@example.com",<br/>  "phone": "1234567890",<br/>  "age": 30<br/>}
    
    H->>+S: CreateUser(ctx, userReq)
    S->>S: Validate input data
    S->>+R: ExistsByEmail(ctx, email)
    R->>+DB: SELECT COUNT(*) FROM users WHERE email = ?
    DB-->>-R: 0
    R-->>-S: false
    
    S->>S: Create new User entity
    S->>+R: Create(ctx, user)
    R->>+DB: INSERT INTO users (...)
    DB-->>-R: User created
    R-->>-S: User created
    S-->>-H: User entity
    
    H-->>-C: 201 Created
    Note right of C: {<br/>  "id": "550e8400-e29b-41d4-a716-446655440000",<br/>  "first_name": "John",<br/>  ...<br/>}
```

### 2. Retrieve User by ID

```mermaid
sequenceDiagram
    participant C as Client
    participant H as HTTP Handler
    participant S as UserService
    participant R as UserRepository
    participant DB as Database

    C->>+H: GET /api/v1/users/550e8400-e29b-41d4-a716-446655440000
    
    H->>+S: GetUserByID(ctx, userID)
    S->>+R: GetByID(ctx, userID)
    R->>+DB: SELECT * FROM users WHERE id = ?
    DB-->>-R: User data
    R-->>-S: User entity
    
    alt User found
        S-->>-H: User entity
        H-->>-C: 200 OK
        Note right of C: {<br/>  "id": "550e8400-...",<br/>  "first_name": "John",<br/>  ...<br/>}
    else User not found
        S-->>-H: Error: user not found
        H-->>-C: 404 Not Found
    end
```

### 3. Update User

```mermaid
sequenceDiagram
    participant C as Client
    participant H as HTTP Handler
    participant S as UserService
    participant R as UserRepository
    participant DB as Database

    C->>+H: PUT /api/v1/users/550e8400-e29b-41d4-a716-446655440000
    Note right of C: {<br/>  "first_name": "John Updated",<br/>  "age": 31<br/>}
    
    H->>+S: UpdateUser(ctx, userID, updateReq)
    S->>+R: GetByID(ctx, userID)
    R->>+DB: SELECT * FROM users WHERE id = ?
    DB-->>-R: User data
    R-->>-S: User entity
    
    S->>S: Apply updates to user entity
    S->>+R: Update(ctx, user)
    R->>+DB: UPDATE users SET ... WHERE id = ?
    DB-->>-R: User updated
    R-->>-S: User updated
    
    S-->>-H: Updated user entity
    H-->>-C: 200 OK
    Note right of C: {<br/>  "id": "550e8400-...",<br/>  "first_name": "John Updated",<br/>  "age": 31,<br/>  ...<br/>}
```

### 4. Delete User

```mermaid
sequenceDiagram
    participant C as Client
    participant H as HTTP Handler
    participant S as UserService
    participant R as UserRepository
    participant DB as Database

    C->>+H: DELETE /api/v1/users/550e8400-e29b-41d4-a716-446655440000
    
    H->>+S: DeleteUser(ctx, userID)
    S->>+R: Delete(ctx, userID)
    R->>+DB: DELETE FROM users WHERE id = ?
    DB-->>-R: 1 row affected
    R-->>-S: Deleted successfully
    
    S-->>-H: Success
    H-->>-C: 200 OK
    Note right of C: {<br/>  "message": "User deleted successfully"<br/>}
```

### 5. List Users with Pagination

```mermaid
sequenceDiagram
    participant C as Client
    participant H as HTTP Handler
    participant S as UserService
    participant R as UserRepository
    participant DB as Database

    C->>+H: GET /api/v1/users?limit=10&offset=0
    
    H->>+S: GetAllUsers(ctx, 10, 0)
    S->>+R: GetAll(ctx, 10, 0)
    R->>+DB: SELECT COUNT(*) FROM users
    DB-->>-R: Total count
    R->>+DB: SELECT * FROM users LIMIT 10 OFFSET 0
    DB-->>-R: User records
    R-->>-S: []User, totalCount
    
    S-->>-H: Users and pagination info
    H-->>-C: 200 OK
    Note right of C: {<br/>  "users": [...],<br/>  "total": 42,<br/>  "limit": 10,<br/>  "offset": 0<br/>}
```

### Error Handling

The application handles various error scenarios:

1. **Validation Errors** (400 Bad Request)
   - Missing required fields
   - Invalid email format
   - Invalid age range
   - Invalid phone number format

2. **Not Found** (404 Not Found)
   - User with specified ID doesn't exist

3. **Conflict** (409 Conflict)
   - Email already exists (on create/update)

4. **Server Errors** (500 Internal Server Error)
   - Database connection issues
   - Other unexpected errors

Each error response includes:
- HTTP status code
- Error message
- Error details (in development/staging environments)

### Authentication & Authorization

Note: The current implementation doesn't include authentication/authorization. If added, the workflows would include:
1. JWT token validation in middleware
2. Role-based access control
3. Password hashing for user creation/authentication

### Performance Considerations

1. **Pagination**: All list endpoints support pagination to handle large datasets efficiently.
2. **Caching**: Currently not implemented, but could be added for frequently accessed user data.
3. **Database Indexes**: Ensure proper indexing on frequently queried fields (id, email).
4. **Connection Pooling**: Database connection pooling is handled by the GORM ORM.

### Monitoring and Logging

Key operations are logged with appropriate log levels:
- INFO: Successful operations (create, update, delete)
- WARN: Non-critical issues (e.g., user not found)
- ERROR: Critical failures (database errors, validation failures)

Logs include relevant context like user IDs, timestamps, and operation details.

## Advanced System Architecture and Workflows

### 1. High-Level System Architecture

```mermaid
graph TD
    subgraph Client
        A[Web Browser] 
        B[Mobile App]
        C[Third-party Services]
    end

    subgraph Load Balancer
        D[NGINX/HAProxy]
    end

    subgraph API Gateway
        E[Rate Limiting]
        F[Authentication]
        G[Request Routing]
    end

    subgraph Application Cluster
        H[API Service 1]
        I[API Service 2]
        J[API Service N]
    end

    subgraph Data Layer
        K[(Primary DB)]
        L[(Read Replica)]
        M[(Cache)]
        N[(Message Queue)]
    end

    A --> D
    B --> D
    C --> D
    D --> E
    E --> F
    F --> G
    G --> H & I & J
    H <--> K
    I <--> L & M
    J <--> N
    K <--> L
```

### 2. Detailed Request Flow with Components

```mermaid
sequenceDiagram
    participant C as Client
    participant LB as Load Balancer
    participant AG as API Gateway
    participant MW as Middleware
    participant RT as Router
    participant HD as Handler
    participant SV as Service
    participant RP as Repository
    participant DB as Database
    participant CH as Cache
    participant MQ as Message Queue

    C->>+LB: HTTP Request
    LB->>+AG: Forward Request
    
    AG->>+MW: Process Request
    MW->>MW: 1. Rate Limiting
    MW->>MW: 2. Authentication
    MW->>MW: 3. Request Logging
    
    MW->>+RT: Route to Handler
    RT->>+HD: Invoke Handler
    
    HD->>HD: 1. Validate Input
    HD->>+SV: Call Service Method
    
    alt Cached Data Available
        SV->>+CH: Get Cached Data
        CH-->>-SV: Return Cached Data
    else No Cache
        SV->>+RP: Repository Call
        RP->>+DB: Execute Query
        DB-->>-RP: Return Data
        RP-->>-SV: Return Domain Model
        SV->>+CH: Cache Result
        CH-->>-SV: Acknowledge
    end
    
    SV-->>-HD: Return DTO
    HD-->>-RT: Format Response
    RT-->>-MW: Return Response
    MW-->>-AG: Add Headers
    AG-->>-LB: Forward Response
    LB-->>-C: HTTP Response
    
    loop Async Processing
        SV->>+MQ: Publish Event
        MQ-->>SV: Acknowledge
        MQ->>+Worker: Consume Event
        Worker->>Worker: Process Background Job
        Worker->>DB: Update Status
    end
```

### 3. Database Schema and Relationships

```mermaid
erDiagram
    USER ||--o{ SESSION : has
    USER ||--o{ ORDER : places
    USER ||--o{ ADDRESS : has
    ORDER ||--|{ ORDER_ITEM : contains
    PRODUCT ||--o{ ORDER_ITEM : appears_in
    CATEGORY ||--o{ PRODUCT : contains

    USER {
        uuid id PK
        string email
        string password_hash
        string first_name
        string last_name
        datetime created_at
        datetime updated_at
        bool is_active
    }
    
    SESSION {
        uuid id PK
        uuid user_id FK
        string token
        datetime expires_at
        string ip_address
        string user_agent
    }
    
    ORDER {
        uuid id PK
        uuid user_id FK
        string status
        decimal total
        datetime created_at
        datetime updated_at
    }
```

### 4. State Machine: User Authentication Flow

```mermaid
stateDiagram-v2
    [*] --> Unauthenticated
    
    state Unauthenticated {
        [*] --> ShowLoginForm
        ShowLoginForm --> ProcessCredentials: Submit Form
        ProcessCredentials --> Authenticated: Valid Credentials
        ProcessCredentials --> ShowLoginForm: Invalid Credentials
        Authenticated --> [*]
    }
    
    state Authenticated {
        [*] --> CheckSession
        CheckSession --> ValidSession: Session Valid
        CheckSession --> RefreshToken: Refresh Token Exists
        CheckTokenRefresh {
            [*] --> ValidateRefreshToken
            ValidateRefreshToken --> IssueNewTokens: Token Valid
            ValidateRefreshToken --> ShowLoginForm: Token Invalid
            IssueNewTokens --> [*]
        }
        ValidSession --> [*]
    }
    
    state ErrorStates {
        [*] --> RateLimited
        [*] --> AccountLocked
        [*] --> MFARequired
        RateLimited --> [*] after 3000
        AccountLocked --> [*] after 5000
        MFARequired --> [*] after 2000
    }
```

### 5. Deployment Architecture

```mermaid
flowchart TD
    subgraph Cloud Provider[AWS Cloud]
        subgraph VPC[VPC - 10.0.0.0/16]
            subgraph PublicSubnet[Public Subnet]
                ELB[Application Load Balancer]
                NAT[NAT Gateway]
            end
            
            subgraph PrivateSubnet[Private Subnet]
                subgraph ECS[ECS Cluster]
                    subgraph Service1[API Service]
                        Task1[Container 1]
                        Task2[Container 2]
                    end
                    
                    subgraph Service2[Worker Service]
                        Worker1[Worker 1]
                        Worker2[Worker 2]
                    end
                end
                
                subgraph RDS[Aurora PostgreSQL]
                    Primary[Primary]
                    Replica1[Replica 1]
                    Replica2[Replica 2]
                end
                
                subgraph Elasticache[ElastiCache]
                    Redis[Redis Cluster]
                end
            end
            
            subgraph Monitoring[Monitoring]
                CloudWatch[CloudWatch]
                XRay[X-Ray]
                Prometheus[Prometheus]
                Grafana[Grafana]
            end
        end
    end
    
    Internet -->|HTTPS| ELB
    ELB -->|Route Traffic| Service1
    Service1 --> RDS
    Service1 --> Elasticache
    Service1 -->|Async Jobs| SQS[SQS Queue]
    SQS --> Service2
    
    Service1 -->|Metrics| CloudWatch
    Service1 -->|Traces| XRay
    Service1 -->|Metrics| Prometheus
    Grafana -->|Query| Prometheus
```

### 6. CQRS Pattern Implementation

```mermaid
flowchart LR
    subgraph WriteModel[Write Model]
        A[Command API] --> B[Command Handler]
        B --> C[Aggregate Root]
        C --> D[Domain Events]
        D --> E[Event Store]
    end
    
    subgraph ReadModel[Read Model]
        D --> F[Event Handlers]
        F --> G[Projections]
        G --> H[Read Model DB]
        H --> I[Query API]
    end
    
    subgraph Clients[Clients]
        J[Web App]
        K[Mobile App]
        L[Admin Dashboard]
    end
    
    J & K -->|Commands| A
    J & K & L -->|Queries| I
    
    style WriteModel fill:#f9f,stroke:#333,stroke-width:2px
    style ReadModel fill:#9f9,stroke:#333,stroke-width:2px
    style Clients fill:#99f,stroke:#333,stroke-width:2px
```

### 7. Event-Driven Architecture

```mermaid
flowchart TD
    A[API Service] -->|Publishes| B[Event Bus]
    B -->|Subscribes| C[Email Service]
    B -->|Subscribes| D[Notification Service]
    B -->|Subscribes| E[Analytics Service]
    B -->|Subscribes| F[Audit Log Service]
    
    subgraph Event Types
        B --> UserCreated
        B --> OrderPlaced
        B --> PaymentProcessed
        B --> AccountUpdated
    end
    
    subgraph Event Processors
        C -->|Sends| G((Email))
        D -->|Sends| H((Push Notifications))
        E -->|Stores| I[(Analytics DB)]
        F -->|Logs| J[(Audit Logs)]
    end
    
    style Event Types fill:#f9f,stroke:#333,stroke-width:1px
    style Event Processors fill:#9f9,stroke:#333,stroke-width:1px
```

### 8. Security Architecture

```mermaid
graph TD
    subgraph External
        A[Client] -->|HTTPS| B[API Gateway]
        A -->|OAuth2| C[Identity Provider]
    end
    
    subgraph VPC
        B --> D[WAF]
        D --> E[API Services]
        
        subgraph Private Network
            E --> F[Service Mesh]
            F --> G[Microservices]
            
            subgraph Data Layer
                H[(Encrypted DB)]
                I[(Key Management)]
                J[Secrets Manager]
            end
            
            subgraph Monitoring
                K[SIEM]
                L[IDS/IPS]
                M[Vulnerability Scanner]
            end
        end
    end
    
    G -->|Encrypted| H
    G -->|Key Access| I
    G -->|Secrets| J
    
    style External fill:#ddf,stroke:#333,stroke-width:1px
    style VPC fill:#fdd,stroke:#333,stroke-width:1px
    style Private Network fill:#dfd,stroke:#333,stroke-width:1px
```

## Developer Workflow: Request Flow

This section explains how a typical HTTP request flows through the application's architecture, from the HTTP handler to the database and back.

### Application Architecture Overview

```mermaid
graph TD
    A[Client] -->|HTTP Request| B[Router]
    B -->|Route Match| C[Middleware]
    C -->|Next| D[HTTP Handler]
    D -->|Call| E[Service Layer]
    E -->|Use| F[Repository Interface]
    F -->|Implement| G[GORM Repository]
    G -->|Query| H[(Database)]
    H -->|Results| G
    G -->|Domain Model| F
    F -->|Domain Model| E
    E -->|DTO/Model| D
    D -->|JSON Response| C
    C -->|Response| B
    B -->|HTTP Response| A
```

### Detailed Request Flow

1. **HTTP Request**
   - Request enters the application through the router
   - Matches a route defined in `internal/presentation/http/routes/routes.go`

2. **Middleware Processing**
   - CORS Middleware: Handles Cross-Origin Resource Sharing
   - Logging Middleware: Logs request details
   - Error Handling Middleware: Catches and processes panics

3. **HTTP Handler** (`internal/presentation/http/handler/user_handler.go`)
   - Binds request data to DTOs (Data Transfer Objects)
   - Validates input
   - Calls appropriate service method
   - Handles errors and formats responses

4. **Service Layer** (`internal/application/service/user_service.go`)
   - Implements business logic
   - Validates business rules
   - Orchestrates domain objects
   - Calls repository methods
   - Handles transactions if needed

5. **Repository Layer** (`internal/infrastructure/repository/user_repository.go`)
   - Implements domain repository interfaces
   - Handles data access logic
   - Maps between domain models and database models
   - Executes database queries using GORM

6. **Database**
   - Executes SQL queries
   - Returns result sets

7. **Response Flow**
   - Repository returns domain models to Service
   - Service returns DTOs to Handler
   - Handler formats JSON response
   - Middleware processes response
   - Client receives HTTP response

### Code Organization

```
.
├── cmd/api/                   # Application entry point
│   └── main.go                # Main application setup
├── internal/
│   ├── application/           # Business logic layer
│   │   └── service/           # Application services
│   │       └── user_service.go
│   ├── domain/                # Domain layer
│   │   └── user/              # User domain
│   │       ├── entity.go      # Domain models
│   │       ├── repository.go  # Repository interfaces
│   │       └── service.go     # Service interfaces
│   ├── infrastructure/        # Infrastructure layer
│   │   ├── config/           # Configuration
│   │   ├── database/         # Database setup
│   │   ├── logger/           # Logging
│   │   └── repository/       # Repository implementations
│   │       └── user_repository.go
│   └── presentation/         # Presentation layer
│       └── http/             # HTTP handlers
│           ├── handler/      # Request handlers
│           │   └── user_handler.go
│           ├── middleware/   # HTTP middleware
│           └── routes/       # Route definitions
└── pkg/                      # Reusable packages
```

### Example: Create User Flow

```mermaid
sequenceDiagram
    participant C as Client
    participant R as Router
    participant MW as Middleware
    participant H as UserHandler
    participant S as UserService
    participant RP as UserRepository
    participant DB as Database

    C->>R: POST /api/v1/users
    R->>MW: Process request
    MW->>H: Forward to handler
    
    H->>H: Bind JSON to CreateUserRequest
    H->>S: CreateUser(ctx, req)
    
    S->>S: Validate input
    S->>RP: ExistsByEmail(ctx, email)
    RP->>DB: SELECT COUNT(*) FROM users WHERE email = ?
    DB-->>RP: 0
    RP-->>S: false
    
    S->>S: Create User entity
    S->>RP: Create(ctx, user)
    RP->>DB: INSERT INTO users (...)
    DB-->>RP: User created
    RP-->>S: User entity
    S-->>H: User DTO
    
    H-->>MW: 201 Created
    MW-->>R: Add response headers
    R-->>C: HTTP 201 + User JSON
```

### Key Design Patterns

1. **Dependency Injection**
   - Dependencies are injected through constructors
   - Makes testing easier and dependencies explicit

2. **Repository Pattern**
   - Abstracts data access logic
   - Makes it easy to switch database implementations

3. **Service Layer**
   - Contains business logic
   - Orchestrates domain objects and repositories

4. **DTOs (Data Transfer Objects)**
   - Separate models for API requests/responses
   - Decouples API from domain models

### Testing Strategy

1. **Unit Tests**
   - Test handlers with mocked services
   - Test services with mocked repositories
   - Test repository methods with test database

2. **Integration Tests**
   - Test API endpoints with test server
   - Test database operations with test container

3. **E2E Tests**
   - Test complete user flows
   - Test against a staging environment

### Development Workflow

1. **Add New Endpoint**
   - Define route in `routes/routes.go`
   - Create handler method in `handler/user_handler.go`
   - Add service method in `application/service/user_service.go`
   - Add repository method in `domain/user/repository.go`
   - Implement repository in `infrastructure/repository/user_repository.go`

2. **Run Tests**
   ```bash
   make test
   ```

3. **Run Locally**
   ```bash
   make run
   ```

4. **Test API**
   ```bash
   # Create user
   curl -X POST http://localhost:8080/api/v1/users \
     -H "Content-Type: application/json" \
     -d '{"first_name":"John","last_name":"Doe","email":"john.doe@example.com","age":30}'
   ```

### Common Development Tasks

1. **Add New Field to User**
   - Add field to `domain/user/entity.go`
   - Update DTOs in `domain/user/entity.go`
   - Update repository and service layers
   - Run database migrations

2. **Add New Endpoint**
   - Add route in `routes/routes.go`
   - Add handler method
   - Add service method
   - Add repository method if needed

3. **Debugging**
   - Check application logs
   - Use debugger (Delve)
   - Add structured logs

### Performance Considerations

1. **Database Queries**
   - Use indexes on frequently queried fields
   - Implement pagination for list endpoints
   - Use `SELECT` with specific columns

2. **Memory Usage**
   - Use streaming for large responses
   - Implement response compression
   - Set appropriate timeouts

3. **Concurrency**
   - Use connection pooling
   - Implement request timeouts
   - Use context for cancellation

### Monitoring and Observability

1. **Logging**
   - Structured logging with log levels
   - Request IDs for correlation
   - Sensitive data redaction

2. **Metrics**
   - Request duration
   - Error rates
   - Database query performance

3. **Tracing**
   - Distributed tracing
   - Span context propagation
   - Performance analysis

### Security Considerations

1. **Input Validation**
   - Validate all user inputs
   - Use prepared statements
   - Sanitize outputs

2. **Authentication/Authorization**
   - JWT validation
   - Role-based access control
   - Rate limiting

3. **Data Protection**
   - Encrypt sensitive data
   - Implement proper error handling
   - Secure configuration management

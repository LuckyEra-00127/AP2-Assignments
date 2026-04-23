# AP2 Assignment 1 — Clean Architecture Microservices (Order & Payment)

## Architecture Overview

```
┌─────────────────────────────────────────────────────────────┐
│                         CLIENT                              │
└──────────────────────┬──────────────────────────────────────┘
                       │ HTTP
                       ▼
┌──────────────────────────────────┐
│         ORDER SERVICE :8080      │
│  ┌────────────────────────────┐  │
│  │  Transport/HTTP (Handler)  │  │  ← Thin: parse → use case → respond
│  └────────────┬───────────────┘  │
│               │                  │
│  ┌────────────▼───────────────┐  │
│  │      Use Case Layer        │  │  ← ALL business logic lives here
│  └────────────┬───────────────┘  │
│               │                  │
│  ┌────────────▼───────────────┐  │
│  │   Repository (Postgres)    │  │  ← SQL lives here only
│  └────────────────────────────┘  │
│                                  │
│  ┌─────────────────────────────┐ │
│  │  HTTP Payment Client        │ │  ← Timeout: 2s (resilient)
│  └──────────────┬──────────────┘ │
└─────────────────┼────────────────┘
                  │ REST POST /payments
                  ▼
┌──────────────────────────────────┐
│        PAYMENT SERVICE :8081     │
│  ┌────────────────────────────┐  │
│  │  Transport/HTTP (Handler)  │  │
│  └────────────┬───────────────┘  │
│               │                  │
│  ┌────────────▼───────────────┐  │
│  │      Use Case Layer        │  │  ← Payment limit logic here
│  └────────────┬───────────────┘  │
│               │                  │
│  ┌────────────▼───────────────┐  │
│  │   Repository (Postgres)    │  │
│  └────────────────────────────┘  │
└──────────────────────────────────┘

   order_db (PostgreSQL)    payment_db (PostgreSQL)
   ─────────────────────    ───────────────────────
      orders table              payments table
   (SEPARATE DATABASE)       (SEPARATE DATABASE)
```

## Bounded Contexts

| Context | Service | Owns | Does NOT touch |
|---|---|---|---|
| **Order** | order-service | `orders` table in `order_db` | `payments` table |
| **Payment** | payment-service | `payments` table in `payment_db` | `orders` table |

## Clean Architecture Layers (per service)

```
domain/      → Entities only. Zero dependencies on HTTP, SQL, or frameworks.
usecase/     → Business logic + Port interfaces. Depends only on domain.
repository/  → SQL implementations of repository ports.
client/      → HTTP client adapter implementing PaymentClient port.
transport/   → Gin HTTP handlers (thin delivery layer).
app/         → Wires all layers together (called by Composition Root).
cmd/main.go  → Composition Root: reads config, calls app.New(), starts server.
```

## Dependency Inversion

Use cases depend on **interfaces**, not implementations:
- `OrderUseCase` → `repository.OrderRepository` (interface)
- `OrderUseCase` → `usecase.PaymentClient` (interface)
- `PaymentUseCase` → `repository.PaymentRepository` (interface)

The concrete `postgresOrderRepository` and `httpPaymentClient` are wired at the Composition Root in `main.go`.

## Failure Handling

When the Payment Service is **unavailable** (down, timeout, 5xx):

1. The HTTP client has a **2-second timeout** — the order service never hangs.
2. The Order Use Case catches the error and marks the order as **"Failed"**.
3. The handler returns **HTTP 503 Service Unavailable** with the failed order in the body.

**Design decision**: The order is marked **"Failed"** (not left as "Pending") because a Pending order implies it might still be processed — which is misleading if payment has permanently failed. During defence, argue: "Failed" is a terminal state that honestly reflects the outcome.

## Bonus: Idempotency

Send the same `POST /orders` request with the same `Idempotency-Key` header twice — the second call returns the **existing order** without creating a duplicate or charging twice.

```bash
curl -X POST http://localhost:8080/orders \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: my-unique-key-123" \
  -d '{"customer_id":"c1","item_name":"Book","amount":5000}'
```

## API Examples

### Order Service (port 8080)

#### Create Order (success)
```bash
curl -X POST http://localhost:8080/orders \
  -H "Content-Type: application/json" \
  -d '{"customer_id": "customer-1", "item_name": "Laptop", "amount": 50000}'
```
Response `201 Created`:
```json
{
  "ID": "uuid",
  "CustomerID": "customer-1",
  "ItemName": "Laptop",
  "Amount": 50000,
  "Status": "Paid",
  "CreatedAt": "2024-01-01T00:00:00Z"
}
```

#### Create Order (amount > 100000 → Declined → Failed)
```bash
curl -X POST http://localhost:8080/orders \
  -H "Content-Type: application/json" \
  -d '{"customer_id": "customer-1", "item_name": "Yacht", "amount": 200000}'
```
Response `201 Created` with `"Status": "Failed"`

#### Get Order
```bash
curl http://localhost:8080/orders/{id}
```

#### Cancel Order
```bash
curl -X PATCH http://localhost:8080/orders/{id}/cancel
```
Returns `409 Conflict` if order is already "Paid".

### Payment Service (port 8081)

#### Authorize Payment
```bash
curl -X POST http://localhost:8081/payments \
  -H "Content-Type: application/json" \
  -d '{"order_id": "some-order-id", "amount": 5000}'
```

#### Get Payment by Order ID
```bash
curl http://localhost:8081/payments/{order_id}
```

## Business Rules Summary

| Rule | Where enforced |
|---|---|
| Amount must be > 0 | Order Use Case + DB CHECK constraint |
| Amount is `int64` (cents), never `float64` | Domain model + DB BIGINT |
| "Paid" orders cannot be cancelled | Order Use Case |
| Amount > 100000 → Declined | Payment Use Case |
| HTTP client timeout = 2 seconds | HTTP Payment Client |
| 503 on payment service unavailability | Order HTTP Handler |
| Idempotency-Key deduplication | Order Use Case + DB UNIQUE constraint |


# AP2 Assignment 2 — gRPC Migration & Contract-First Development


## Architecture

```mermaid
flowchart LR
    C[Client / Postman / curl] -->|REST| O[Order Service]
    O -->|gRPC unary: ProcessPayment| P[Payment Service]
    S[Streaming Client] -->|gRPC server streaming| O
    O --> OD[(order_db)]
    P --> PD[(payment_db)]


# AP2 Assignment 2 — gRPC Migration & Contract-First Development

## Student Information
- **Name:** Ersultan Makhanbetkhan

## Assignment Overview
This project is the Assignment 2 solution for **Advanced Programming 2**.

In Assignment 1, the microservices communicated through REST.  
In Assignment 2, the communication between **Order Service** and **Payment Service** was migrated to **gRPC**, while the **Order Service** still keeps REST endpoints for the external client.

This solution also follows the **Contract-First** approach using:
- a separate **Proto Repository**
- a separate **Generated Code Repository**
- GitHub Actions for remote protobuf generation

The assignment requires:
- `PaymentService.ProcessPayment`
- `OrderTrackingService.SubscribeToOrderUpdates`
- environment-based gRPC configuration
- real DB-backed server streaming
- separate proto/generated repositories :contentReference[oaicite:0]{index=0}

---

## Repositories

- **Main Repository:** `https://github.com/LuckyEra-00127/AP2-Assignments`
- **Proto Repository:** `https://github.com/LuckyEra-00127/ap2-protos`
- **Generated Code Repository:** `https://github.com/LuckyEra-00127/ap2-generated`

---

## Architecture

### External communication
- Client → **Order Service** via **REST**

### Internal communication
- **Order Service** → **Payment Service** via **gRPC**

### Streaming
- Streaming client → **Order Service** via **gRPC server-side streaming**

### Databases
- **order-service** uses `order_db`
- **payment-service** uses `payment_db`

---

## Services

### 1. Order Service
Responsibilities:
- expose REST API for users
- create orders
- cancel orders
- call Payment Service through gRPC
- host gRPC streaming server for order updates

### 2. Payment Service
Responsibilities:
- expose gRPC server
- process payments
- return payment result to Order Service

---

## Implemented gRPC APIs

### PaymentService
```proto
rpc ProcessPayment(PaymentRequest) returns (PaymentResponse);
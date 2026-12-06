# Architecture

## Component diagram

```mermaid
flowchart LR
    Rider[Rider API caller] --> HTTP[Go net/http handlers]
    Driver[Driver API caller] --> HTTP
    HTTP --> Service[Services and state machine]
    Service --> Repo[PostgreSQL repositories]
    Repo --> PG[(PostgreSQL 16)]
    Service --> Matching[Matching worker pool]
    Matching --> Grid[RWMutex geo grid]
    Grid --> Heap[Heap candidate ranking]
    Matching --> Repo
```

## Request flow

1. Handlers decode JSON and enforce simple header-based identity.
2. Services validate input and orchestrate repository operations.
3. The matching pool searches the in-memory grid and offers trips to ranked drivers.
4. PostgreSQL repositories perform transactional updates and optimistic locking.
5. Trip events preserve state transitions.

## DSA choices

The geo grid partitions drivers into degree-sized buckets. A query checks nearby buckets, then uses a maximum heap of size `k` to retain the nearest candidates. Neighbor lookup is approximately `O(k)` for local candidates and heap maintenance is `O(k log n)`.

Haversine distance is used because no external routing API is in scope.

## Concurrency

The matching pool uses goroutines and channels. Offer responses and cancellation are context-aware. A 15-second timer expires offers and continues to the next candidate. The location store is protected by `sync.RWMutex`.

## Persistence and locking

Trips use a version column for optimistic locking. Assignment locks a candidate driver row with `FOR UPDATE SKIP LOCKED`. State changes and event writes run inside transactions.

## 100x scale trade-offs

- Replace the in-process geo grid with Redis geospatial indexes or another shared geo store.
- Replace in-memory offer channels with Kafka or a durable message broker.
- Partition or shard PostgreSQL by rider/driver geography or tenant.
- Introduce Redis idempotency keys and distributed rate limiting.
- Move matching and trip history to independently scalable workers and replicas.
- Add read replicas and a cache in front of analytical and history queries.

# Unit 3 Clojure Assessment — Functional Data Pipeline & HTTP Service

**ENSP465: New Age Programming Languages Lab**
Divyanshi · Roll No. `2301730198` · Section `AIML-C`

## Features

- **Functional pipeline & transducers**: Filters active orders, applies a 10% discount, rounds values, and aggregates revenue using `comp`, `filter`, `map`, and `reduce`.
- **Java interop**: Uses `Math/round`, `String/format`, and `.toUpperCase`.
- **Embedded H2 persistence**: Initializes `processed_orders` via `clojure.java.jdbc` and persists rows with `MERGE INTO`.
- **HTTP API (Ring + Jetty)**: Serves `/`, `/health`, and `/summary` (EDN response) on port `3000`.

## Prerequisites

- Java 17+ and Clojure CLI (`clj`)

## Run Locally

```bash
clj -M -m pipeline.core
```

Once running, query the summary endpoint:

```bash
curl http://localhost:3000/summary
```

# Unit 1 Go Assessment — Inventory Management Module

**ENSP465: New Age Programming Languages Lab**
Divyanshi · Roll No. `2301730198` · Section `AIML-C`

## Overview

A menu-driven Go inventory management console module built with the Go standard library.

## Features

- `Item` struct with `ID`, `Name`, `Quantity`, and `Price`.
- Slice-backed `Inventory` storage with defensive snapshot copying.
- Add, update, remove, and formatted table display operations.
- Strict field validation with sentinel errors (`ErrInvalidID`, `ErrEmptyName`, `ErrInvalidQuantity`, `ErrInvalidPrice`, `ErrDuplicateID`, `ErrItemNotFound`).
- Concurrent summary calculation (`ComputeSummaryAsync`) using a goroutine and channel.
- Automated unit tests covering CRUD operations, validation, immutability, and concurrency.

## Build, Run & Test

```bash
# Run interactive CLI
go run .

# Run unit tests with race detector
go test -v -race ./...

# Build binary
go build .
```

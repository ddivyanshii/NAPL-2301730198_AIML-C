# Unit 4 Kotlin Assessment — Course Registration Domain Model, Extensions & DSL

**ENSP465: New Age Programming Languages Lab**
Divyanshi · Roll No. `2301730198` · Section `AIML-C`

## Features

- **Domain Model**: `data class` definitions for `Student`, `Course`, and `Registration` with nullable fields (`email?`, `mentor?`, `marks?`).
- **Null Safety**: Uses Elvis (`?:`) and safe handling for missing emails, unassigned mentors, and pending marks.
- **Extension Functions**: `Student.formatProfile()`, `Registration.hasPassed()`, and `Registration.statusLabel()`.
- **Functional Transformations**: Demonstrates `map`, `filter`, `reduce`, and `groupBy`.
- **Kotlin DSL**: Type-safe `registrationReport { ... }` builder with lambda receiver to render formatted registration reports.

## Compile & Run

```bash
kotlinc Main.kt -include-runtime -d Main.jar
java -jar Main.jar
```

# Unit 2 F# Assessment — Domain Model with SQLite Data Persistence

**ENSP465: New Age Programming Languages Lab**
Divyanshi · Roll No. `2301730198` · Section `AIML-C`

## Requirements Covered

1. **Domain Model**: `Student` F# record (`Id`, `Name`, `Department`, `Age`).
2. **Higher-Order Functions**: `List.filter` to filter students by department and `List.map` to build formatted display labels.
3. **Pattern Matching**: `classifyAge` categorizes each student (`Minor`, `Young Adult`, `Adult`).
4. **Persistence & CRUD**: Parameterized SQLite storage (`Microsoft.Data.Sqlite`) supporting Create, Read, Update, and Delete.
5. **Asynchronous Workflow**: `computeAsyncSummary` uses `async { ... }` to load records and calculate total count and average age.

## Prerequisites

- .NET SDK 11 (or adjust `<TargetFramework>` in `Unit2Assessment.fsproj` to match your installed .NET SDK)
- Internet access on first run for NuGet restore

## Run Locally

```bash
dotnet restore
dotnet build
dotnet run
```

The runtime SQLite database file (`unit2_students.db`) is created automatically in the working directory and excluded from Git.

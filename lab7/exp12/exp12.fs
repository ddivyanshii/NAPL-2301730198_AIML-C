module Exp12

open System

let runJob (name: string) (delayMs: int) =
    async {
        printfn "[%s] started (simulated work: %dms)" name delayMs
        do! Async.Sleep delayMs
        printfn "[%s] completed" name
        return sprintf "%s finished after %dms" name delayMs
    }

[<EntryPoint>]
let main (_argv: string[]) =
    printfn "=== Lab 7 Exp 12: Asynchronous Workflows in F# ===\n"

    let workflows =
        [ runJob "Task-A" 2500
          runJob "Task-B" 800
          runJob "Task-C" 1500 ]

    let results =
        workflows
        |> Async.Parallel
        |> Async.RunSynchronously

    printfn "\n--- Collected Results ---"
    results
    |> Array.iter (printfn " -> %s")

    printfn "\nAll asynchronous workflows finished."
    0

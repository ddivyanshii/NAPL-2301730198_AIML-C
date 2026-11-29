module Exp13

let demonstrateListOps (label: string) (numbers: int list) =
    let squared = List.map (fun x -> x * x) numbers
    let evens = List.filter (fun x -> x % 2 = 0) numbers
    let totalSum = List.fold (fun acc x -> acc + x) 0 numbers
    let totalProduct = List.fold (fun acc x -> acc * x) 1 numbers

    printfn "\n--- %s ---" label
    printfn "Original      : %A" numbers
    printfn "List.map (^2) : %A" squared
    printfn "List.filter   : %A (even elements)" evens
    printfn "List.fold (+) : %d" totalSum
    printfn "List.fold (*) : %d" totalProduct

[<EntryPoint>]
let main (_argv: string[]) =
    printfn "=== Lab 7 Exp 13: Higher-Order List Functions in F# ==="

    let dataset1 = [ 1; 2; 3; 4; 5; 6 ]
    let dataset2 = [ 10; 13; 16; 19; 22 ]

    demonstrateListOps "Dataset 1" dataset1
    demonstrateListOps "Dataset 2" dataset2

    0

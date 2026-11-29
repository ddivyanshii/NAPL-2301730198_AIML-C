module Exp10

open System

let isPrime (n: int) =
    let rec hasNoDivisor (d: int) =
        if d * d > n then true
        elif n % d = 0 then false
        else hasNoDivisor (d + 1)

    if n <= 1 then false
    else hasNoDivisor 2

let rec readInteger (prompt: string) =
    printf "%s" prompt
    match Int32.TryParse(Console.ReadLine()) with
    | true, value -> value
    | _ ->
        printfn "Invalid integer. Please try again."
        readInteger prompt

[<EntryPoint>]
let main (_argv: string[]) =
    printfn "=== Lab 6 Exp 10: Recursive Prime Number Checker ===\n"

    for i in 1 .. 3 do
        let value = readInteger (sprintf "Enter integer #%d: " i)
        if isPrime value then
            printfn "%d is a Prime Number.\n" value
        else
            printfn "%d is NOT a Prime Number.\n" value

    0

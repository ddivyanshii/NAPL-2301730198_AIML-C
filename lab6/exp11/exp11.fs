module Exp11

open System
open System.Text.RegularExpressions

let reverseString (s: string) =
    s.ToCharArray() |> Array.rev |> String

let isPalindrome (s: string) =
    let normalized = s.Trim().ToLowerInvariant()
    normalized = reverseString normalized

let transformString (s: string) =
    if String.IsNullOrEmpty(s) then
        s
    elif s |> Seq.forall Char.IsLetter then
        s.ToUpperInvariant()
    elif s |> Seq.forall Char.IsDigit then
        s + s
    else
        s

let isValidEmail (email: string) =
    let pattern = @"^[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}$"
    Regex.IsMatch(email, pattern)

[<EntryPoint>]
let main (_argv: string[]) =
    printfn "=== Lab 6 Exp 11: String Processing in F# ==="

    printfn "\n--- Task 1: Reverse & Palindrome Check ---"
    for sample in [ "computer"; "Divyanshi"; "level"; "madam" ] do
        let reversed = reverseString sample
        printfn "String: %-10s | Reversed: %-10s | Palindrome: %b" sample reversed (isPalindrome sample)

    printfn "\n--- Task 2: Conditional String Transformation ---"
    for sample in [ "fsharp"; "2026"; "aiml2301" ] do
        printfn "Original: %-10s -> Transformed: %s" sample (transformString sample)

    printfn "\n--- Task 3: Email Address Validation ---"
    for email in [ "divyanshi@krmangalam.edu.in"; "student2301@gmail.com"; "invalid-email@" ] do
        let status = if isValidEmail email then "Valid Email" else "Invalid Email"
        printfn "%-30s : %s" email status

    0

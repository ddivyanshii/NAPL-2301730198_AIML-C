module Exp9

open System

let classifyDivision (percentage: float) =
    match percentage with
    | p when p >= 60.0 -> "First Division"
    | p when p >= 50.0 -> "Second Division"
    | p when p >= 40.0 -> "Third Division"
    | _ -> "Fail"

let rec readSubjectMarks (subjectNumber: int) =
    printf "Enter marks for Subject %d (0-100): " subjectNumber
    match Double.TryParse(Console.ReadLine()) with
    | true, value when value >= 0.0 && value <= 100.0 -> value
    | _ ->
        printfn "Invalid marks. Please enter a number between 0 and 100."
        readSubjectMarks subjectNumber

[<EntryPoint>]
let main (_argv: string[]) =
    printfn "=== Lab 6 Exp 9: Division Calculator (Pattern Matching) ===\n"

    let marks = [ for i in 1 .. 4 -> readSubjectMarks i ]
    let total = List.sum marks
    let percentage = total / float marks.Length
    let division = classifyDivision percentage

    printfn "\n--- Result Summary ---"
    printfn "Total Marks : %.2f / 400.00" total
    printfn "Percentage  : %.2f%%" percentage
    printfn "Division    : %s" division

    0

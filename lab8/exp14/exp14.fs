module Exp14

open System

[<AbstractClass>]
type Shape() =
    abstract member Label: string
    abstract member Area: unit -> float

type Circle(radius: float) =
    inherit Shape()

    override _.Label = sprintf "Circle (radius = %.2f)" radius
    override _.Area() = Math.PI * radius * radius

type Rectangle(length: float, width: float) =
    inherit Shape()

    override _.Label = sprintf "Rectangle (%.2f x %.2f)" length width
    override _.Area() = length * width

[<EntryPoint>]
let main (_argv: string[]) =
    printfn "=== Lab 8 Exp 14: OOP & Polymorphism in F# ===\n"

    let circle = Circle(6.0)
    let rectangle = Rectangle(12.0, 5.5)

    let shapes: Shape list =
        [ circle :> Shape
          rectangle :> Shape ]

    printfn "--- Polymorphic Dispatch ---"
    for shape in shapes do
        printfn "%-30s -> Area = %.2f" shape.Label (shape.Area())

    printfn "\n--- Direct Instance Calls ---"
    printfn "Circle Area    : %.2f" (circle.Area())
    printfn "Rectangle Area : %.2f" (rectangle.Area())

    0

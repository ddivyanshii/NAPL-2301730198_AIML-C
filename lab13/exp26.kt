fun formatMember(
    name: String = "Guest",
    role: String = "Student",
    level: Int = 1
): String = "Member: $name | Role: $role | Level: $level"

fun printNumbers(vararg values: Int) {
    println("Received ${values.size} value(s): ${values.joinToString(", ")}")
}

fun applyOperation(numbers: List<Int>, transform: (Int) -> Int): List<Int> {
    return numbers.map(transform)
}

fun main() {
    println("=== Lab 13 Exp 26: Functions & Lambdas in Kotlin ===")

    println("\n--- 1. Default Parameters ---")
    println(formatMember())
    println(formatMember("Divyanshi"))
    println(formatMember("Divyanshi", "AIML Lead", 4))

    println("\n--- 2. Named Arguments (Out of Order) ---")
    println(formatMember(level = 3, role = "Research Intern", name = "Ananya"))

    println("\n--- 3. Vararg Function ---")
    printNumbers(5, 10, 15, 20, 25)
    printNumbers(100, 200)

    println("\n--- 4. Higher-Order Function with Lambdas ---")
    val base = listOf(2, 4, 6, 8, 10)
    val squared = applyOperation(base) { n -> n * n }
    val shifted = applyOperation(base) { it + 5 }

    println("Original : $base")
    println("Squared  : $squared")
    println("Plus 5   : $shifted")
}

import java.util.Scanner
import kotlin.math.abs

fun calculateBonus(deptCode: String, yearsExp: Int, baseSalary: Double): Double {
    val rate = when {
        deptCode.equals("IT", ignoreCase = true) && yearsExp > 5 -> 0.20
        deptCode.equals("FIN", ignoreCase = true) && yearsExp > 4 -> 0.18
        deptCode.equals("HR", ignoreCase = true) && yearsExp > 3 -> 0.15
        else -> 0.10
    }
    return baseSalary * rate
}

fun averageOfDigits(number: Int): Double {
    var value = abs(number.toLong())
    if (value == 0L) return 0.0

    var sum = 0L
    var count = 0
    while (value > 0L) {
        sum += value % 10L
        count++
        value /= 10L
    }
    return sum.toDouble() / count
}

fun main() {
    println("Hello, Kotlin! (ENSP465 Lab 13 - Exp 25)")

    val scanner = Scanner(System.`in`)

    println("\n--- Employee Bonus Calculator ---")
    print("Enter department code (IT, HR, FIN, SALES): ")
    val dept = scanner.next().trim()
    print("Enter years of experience: ")
    val years = scanner.nextInt()
    print("Enter base salary: ")
    val salary = scanner.nextDouble()

    val bonus = calculateBonus(dept, years, salary)
    println("Computed Bonus for $dept ($years yrs): Rs. ${"%.2f".format(bonus)}")

    println("\n--- Digit Average Calculator ---")
    print("Enter an integer: ")
    val inputNum = scanner.nextInt()
    val avg = averageOfDigits(inputNum)
    println("Average of digits in $inputNum: ${"%.2f".format(avg)}")
}

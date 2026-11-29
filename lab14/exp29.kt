data class StudentRecord(
    val rollNo: Int,
    val name: String,
    val branch: String,
    val percentage: Double
)

fun main() {
    println("=== Lab 14 Exp 29: Kotlin Collections & Functional Ops ===")

    println("\n--- 1. Read-Only & Mutable Collections ---")
    val roList = listOf("Go", "F#", "Clojure", "Kotlin")
    val roSet = setOf(10, 20, 30, 40)
    val roMap = mapOf("AIML" to "AI & Machine Learning", "CSE" to "Computer Science")

    println("Read-only List : $roList | index 3 = ${roList[3]} | contains 'Go' = ${"Go" in roList}")
    println("Read-only Set  : $roSet | contains 30 = ${roSet.contains(30)}")
    println("Read-only Map  : $roMap | get 'AIML' = ${roMap["AIML"]}")

    val mutList = mutableListOf("exp25.kt", "exp26.kt")
    mutList.add("exp27.kt")
    println("\nMutable List after add    : $mutList | get(2) = ${mutList[2]}")
    mutList.remove("exp26.kt")
    println("Mutable List after remove : $mutList | contains 'exp26.kt' = ${mutList.contains("exp26.kt")}")

    val mutSet = mutableSetOf("Divyanshi", "Ananya", "Meera")
    mutSet.add("Raghav")
    println("\nMutable Set after add     : $mutSet | contains 'Raghav' = ${"Raghav" in mutSet}")
    mutSet.remove("Meera")
    println("Mutable Set after remove  : $mutSet")

    val mutMap = mutableMapOf(101 to 91.5, 102 to 85.0)
    mutMap[103] = 89.4
    println("\nMutable Map after put 103 : $mutMap | get(103) = ${mutMap[103]}")
    mutMap.remove(102)
    println("Mutable Map after remove  : $mutMap | containsKey(102) = ${mutMap.containsKey(102)}")

    println("\n--- 2. map, filter, and reduce ---")
    val rawScores = listOf(48, 66, 74, 83, 91, 59, 77)
    val curvedScores = rawScores.map { it + 4 }
    val highScores = curvedScores.filter { it >= 75 }
    val sumHighScores = highScores.reduce { acc, score -> acc + score }

    println("Raw scores           : $rawScores")
    println("After map (+4)       : $curvedScores")
    println("After filter (>= 75) : $highScores")
    println("After reduce (sum)   : $sumHighScores")

    println("\n--- 3. Sorting & groupBy on StudentRecord ---")
    val students = listOf(
        StudentRecord(1, "Divyanshi", "AIML", 93.2),
        StudentRecord(2, "Ananya", "CSE", 87.5),
        StudentRecord(3, "Raghav", "AIML", 81.4),
        StudentRecord(4, "Meera", "DS", 90.0),
        StudentRecord(5, "Siddharth", "CSE", 79.8)
    )

    println("Sorted by percentage (descending):")
    students.sortedByDescending { it.percentage }.forEach { s ->
        println("  ${s.name} (${s.branch}) -> ${s.percentage}%")
    }

    println("\nGrouped by branch:")
    students.groupBy { it.branch }.forEach { (branch, members) ->
        val summary = members.map { "${it.name} (${it.percentage}%)" }
        println("  $branch -> $summary")
    }
}

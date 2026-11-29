import java.util.Scanner

class Student(
    val rollNo: Int,
    var name: String,
    var course: String,
    private var percentage: Double
) {
    fun updateFromInput(scanner: Scanner) {
        print("Enter new name for Roll No $rollNo (leave blank to keep '$name'): ")
        val newName = scanner.nextLine().trim()
        if (newName.isNotEmpty()) {
            name = newName
        }

        print("Enter new course (leave blank to keep '$course'): ")
        val newCourse = scanner.nextLine().trim()
        if (newCourse.isNotEmpty()) {
            course = newCourse
        }

        print("Enter new percentage (leave blank to keep ${"%.2f".format(percentage)}): ")
        val pctInput = scanner.nextLine().trim()
        val parsed = pctInput.toDoubleOrNull()
        if (parsed != null && parsed in 0.0..100.0) {
            percentage = parsed
        } else if (pctInput.isNotEmpty()) {
            println("Invalid percentage entered; keeping previous value.")
        }
    }

    fun displayDetails() {
        println("----------------------------------------")
        println("Roll No    : $rollNo")
        println("Name       : $name")
        println("Course     : $course")
        println("Percentage : ${"%.2f".format(percentage)}%")
        println("----------------------------------------")
    }
}

fun main() {
    val scanner = Scanner(System.`in`)

    val student1 = Student(101, "Divyanshi", "B.Tech CSE (AIML)", 91.5)
    val student2 = Student(102, "Meera", "B.Tech CSE", 86.0)

    println("=== Lab 13 Exp 27: Classes & Objects in Kotlin ===")
    println("\n--- Initial Student Details ---")
    student1.displayDetails()
    student2.displayDetails()

    println("\n--- Update Student 1 ---")
    student1.updateFromInput(scanner)
    student1.displayDetails()

    println("\n--- Update Student 2 ---")
    student2.updateFromInput(scanner)
    student2.displayDetails()
}

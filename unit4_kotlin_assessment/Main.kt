data class Student(
    val rollNo: Int,
    val name: String,
    val email: String?
)

data class Course(
    val courseId: Int,
    val title: String,
    val fee: Double,
    val mentor: String?
)

data class Registration(
    val student: Student,
    val course: Course,
    val marks: Int?
)

fun Student.formatProfile(): String {
    val contact = email ?: "Not Provided"
    return "Roll No: $rollNo | Name: $name | Email: $contact"
}

fun Registration.hasPassed(passMarks: Int = 40): Boolean {
    return (marks ?: 0) >= passMarks
}

fun Registration.statusLabel(): String = when {
    marks == null -> "Pending Evaluation"
    hasPassed() -> "Passed ($marks marks)"
    else -> "Failed ($marks marks)"
}

class RegistrationReportBuilder {
    var title: String = "Course Registration Report"
    var includeStudents: Boolean = true
    var includePassStatus: Boolean = true
    var includeFeeTotal: Boolean = true

    fun render(registrations: List<Registration>): String {
        val sb = StringBuilder()
        sb.appendLine("==========================================")
        sb.appendLine("  $title")
        sb.appendLine("==========================================")

        if (includeStudents) {
            sb.appendLine("\nRegistered Students:")
            registrations
                .map { it.student }
                .distinctBy { it.rollNo }
                .forEach { student -> sb.appendLine("  - ${student.formatProfile()}") }
        }

        if (includePassStatus) {
            sb.appendLine("\nCourse Enrollments:")
            registrations.forEach { reg ->
                val mentorName = reg.course.mentor ?: "TBA"
                sb.appendLine("  - ${reg.student.name} -> ${reg.course.title} (Mentor: $mentorName) | ${reg.statusLabel()}")
            }
        }

        if (includeFeeTotal) {
            val totalFee = if (registrations.isEmpty()) {
                0.0
            } else {
                registrations.map { it.course.fee }.reduce { acc, fee -> acc + fee }
            }
            sb.appendLine("\nTotal Collected Fees: Rs. ${"%.2f".format(totalFee)}")
        }

        return sb.toString()
    }
}

fun registrationReport(configure: RegistrationReportBuilder.() -> Unit): RegistrationReportBuilder {
    return RegistrationReportBuilder().apply(configure)
}

fun main() {
    val s1 = Student(101, "Divyanshi", "divyanshi@example.com")
    val s2 = Student(102, "Raghav", null)
    val s3 = Student(103, "Ananya", "ananya@example.com")

    val c1 = Course(1, "Kotlin Development", 5500.0, "Dr. Hemraj Kumawat")
    val c2 = Course(2, "Functional Programming", 4500.0, null)
    val c3 = Course(3, "Applied Machine Learning", 6500.0, "Prof. Meenakshi")

    val registrations = listOf(
        Registration(s1, c1, 92),
        Registration(s2, c2, 34),
        Registration(s3, c1, 81),
        Registration(s1, c3, null)
    )

    println("=== UNIT 4: KOTLIN COURSE REGISTRATION SYSTEM ===")

    println("\n--- Course Mentors (Elvis Operator) ---")
    registrations.forEach { reg ->
        println("${reg.course.title} -> Mentor: ${reg.course.mentor ?: "Not Assigned"}")
    }

    println("\n--- map: Enrolled Student Names ---")
    val names = registrations.map { it.student.name }
    println(names)

    println("\n--- filter: Passed Registrations ---")
    registrations.filter { it.hasPassed() }.forEach { reg ->
        println("${reg.student.name} passed ${reg.course.title} with ${reg.marks} marks")
    }

    println("\n--- reduce: Total Course Fees ---")
    val totalFees = registrations.map { it.course.fee }.reduce { sum, fee -> sum + fee }
    println("Total Fees: Rs. ${"%.2f".format(totalFees)}")

    println("\n--- groupBy: Registrations per Course ---")
    registrations.groupBy { it.course.title }.forEach { (courseTitle, entries) ->
        println("$courseTitle: ${entries.size} registration(s)")
    }

    println("\n--- Extension Function Output ---")
    println(s1.formatProfile())
    println(s2.formatProfile())

    println("\n--- Generated DSL Report ---")
    val report = registrationReport {
        title = "ENSP465 Student Course Registration Report"
        includeStudents = true
        includePassStatus = true
        includeFeeTotal = true
    }
    print(report.render(registrations))
}

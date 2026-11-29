fun main() {
    println("=== Lab 14 Exp 28: Null Safety in Kotlin ===")

    println("\n--- 1. Non-Nullable (String) vs Nullable (String?) ---")
    val studentName: String = "Divyanshi"
    var elective: String? = "Deep Learning"

    println("Non-nullable studentName : $studentName (length = ${studentName.length})")
    println("Nullable elective        : $elective")
    elective = null
    println("Nullable elective (null) : $elective")

    println("\n--- 2. Safe Call Operator (?.) ---")
    val activeTitle: String? = "Kotlin Null Safety"
    val missingTitle: String? = null
    println("activeTitle?.uppercase()  : ${activeTitle?.uppercase()}")
    println("missingTitle?.uppercase() : ${missingTitle?.uppercase()}")

    println("\n--- 3. Elvis Operator (?:) ---")
    val displayActive = activeTitle ?: "Untitled Module"
    val displayMissing = missingTitle ?: "Untitled Module"
    val missingLength = missingTitle?.length ?: -1
    println("Resolved activeTitle      : $displayActive")
    println("Resolved missingTitle     : $displayMissing")
    println("Safe call + Elvis length  : $missingLength")

    println("\n--- 4. Force Unwrap (!!) & NullPointerException Handling ---")
    val emptyRef: String? = null
    try {
        println("Invoking emptyRef!!.length ...")
        val len = emptyRef!!.length
        println("Length: $len")
    } catch (ex: NullPointerException) {
        println("Caught NullPointerException: ${ex.message ?: "attempted !! on null reference"}")
    }
}

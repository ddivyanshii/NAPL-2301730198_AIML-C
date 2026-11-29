module Unit2Assessment

open System
open Microsoft.Data.Sqlite

type Student =
    { Id: int
      Name: string
      Department: string
      Age: int }

let private connectionString = "Data Source=unit2_students.db"

let private openConnection () =
    let conn = new SqliteConnection(connectionString)
    conn.Open()
    conn

let initDatabase () =
    use conn = openConnection ()
    use cmd = conn.CreateCommand()
    cmd.CommandText <-
        """
        CREATE TABLE IF NOT EXISTS Students (
            Id INTEGER PRIMARY KEY,
            Name TEXT NOT NULL,
            Department TEXT NOT NULL,
            Age INTEGER NOT NULL
        );
        """
    cmd.ExecuteNonQuery() |> ignore

let insertStudent (student: Student) =
    use conn = openConnection ()
    use cmd = conn.CreateCommand()
    cmd.CommandText <-
        "INSERT INTO Students (Id, Name, Department, Age) VALUES ($id, $name, $dept, $age)"
    cmd.Parameters.AddWithValue("$id", student.Id) |> ignore
    cmd.Parameters.AddWithValue("$name", student.Name) |> ignore
    cmd.Parameters.AddWithValue("$dept", student.Department) |> ignore
    cmd.Parameters.AddWithValue("$age", student.Age) |> ignore
    cmd.ExecuteNonQuery() = 1

let fetchAllStudents () : Student list =
    use conn = openConnection ()
    use cmd = conn.CreateCommand()
    cmd.CommandText <- "SELECT Id, Name, Department, Age FROM Students ORDER BY Id"
    use reader = cmd.ExecuteReader()

    let rows = ResizeArray<Student>()
    while reader.Read() do
        rows.Add(
            { Id = reader.GetInt32(0)
              Name = reader.GetString(1)
              Department = reader.GetString(2)
              Age = reader.GetInt32(3) }
        )
    Seq.toList rows

let modifyStudent (id: int) (name: string) (department: string) (age: int) =
    use conn = openConnection ()
    use cmd = conn.CreateCommand()
    cmd.CommandText <-
        "UPDATE Students SET Name = $name, Department = $dept, Age = $age WHERE Id = $id"
    cmd.Parameters.AddWithValue("$id", id) |> ignore
    cmd.Parameters.AddWithValue("$name", name) |> ignore
    cmd.Parameters.AddWithValue("$dept", department) |> ignore
    cmd.Parameters.AddWithValue("$age", age) |> ignore
    cmd.ExecuteNonQuery() = 1

let deleteStudent (id: int) =
    use conn = openConnection ()
    use cmd = conn.CreateCommand()
    cmd.CommandText <- "DELETE FROM Students WHERE Id = $id"
    cmd.Parameters.AddWithValue("$id", id) |> ignore
    cmd.ExecuteNonQuery() = 1

let filterByDepartment (department: string) (students: Student list) =
    students
    |> List.filter (fun s -> s.Department.Equals(department, StringComparison.OrdinalIgnoreCase))

let formatStudentLabels (students: Student list) =
    students
    |> List.map (fun s -> sprintf "%s [#%d - %s]" s.Name s.Id s.Department)

let classifyAge (age: int) =
    match age with
    | a when a < 18 -> "Minor"
    | a when a <= 25 -> "Young Adult"
    | _ -> "Adult"

let computeAsyncSummary () =
    async {
        do! Async.Sleep 100
        let students = fetchAllStudents ()
        let total = List.length students
        let avgAge =
            match students with
            | [] -> 0.0
            | items -> items |> List.averageBy (fun s -> float s.Age)
        return total, avgAge
    }

let displayTable (students: Student list) =
    if List.isEmpty students then
        printfn "No student records found."
    else
        printfn "\n%-8s %-22s %-18s %-5s %-14s" "ID" "Name" "Department" "Age" "Category"
        printfn "%s" (String.replicate 72 "-")
        students
        |> List.iter (fun s ->
            printfn "%-8d %-22s %-18s %-5d %-14s"
                s.Id s.Name s.Department s.Age (classifyAge s.Age))

let promptInt (label: string) =
    printf "%s" label
    match Console.ReadLine() with
    | null -> None
    | raw ->
        match Int32.TryParse(raw.Trim()) with
        | true, v -> Some v
        | _ ->
            printfn "Invalid input. Please enter a whole number."
            None

let promptNonEmpty (label: string) =
    printf "%s" label
    match Console.ReadLine() with
    | null -> None
    | raw when String.IsNullOrWhiteSpace(raw) ->
        printfn "This field cannot be empty."
        None
    | raw -> Some(raw.Trim())

let handleAdd () =
    match promptInt "Student ID: ",
          promptNonEmpty "Student Name: ",
          promptNonEmpty "Department: ",
          promptInt "Age: " with
    | Some id, Some name, Some dept, Some age when id > 0 && age > 0 ->
        try
            if insertStudent { Id = id; Name = name; Department = dept; Age = age } then
                printfn "Student added successfully."
            else
                printfn "Failed to add student."
        with
        | :? SqliteException as ex -> printfn "SQLite error: %s" ex.Message
    | Some id, Some _, Some _, Some _ when id <= 0 ->
        printfn "Student ID must be greater than zero."
    | Some _, Some _, Some _, Some _ ->
        printfn "Age must be greater than zero."
    | _ ->
        printfn "Add operation cancelled due to invalid input."

let handleUpdate () =
    match promptInt "Student ID to update: ",
          promptNonEmpty "New Name: ",
          promptNonEmpty "New Department: ",
          promptInt "New Age: " with
    | Some id, Some name, Some dept, Some age when age > 0 ->
        if modifyStudent id name dept age then
            printfn "Student updated successfully."
        else
            printfn "No student found with ID %d." id
    | Some _, Some _, Some _, Some _ ->
        printfn "Age must be greater than zero."
    | _ ->
        printfn "Update cancelled due to invalid input."

let handleDelete () =
    match promptInt "Student ID to delete: " with
    | Some id ->
        if deleteStudent id then
            printfn "Student deleted successfully."
        else
            printfn "No student found with ID %d." id
    | None -> ()

let handleSummary () =
    let total, avgAge = computeAsyncSummary () |> Async.RunSynchronously
    printfn "\n--- Async Student Summary ---"
    printfn "Total Students : %d" total
    printfn "Average Age    : %.2f" avgAge

type MenuInput =
    | Choice of int
    | InvalidChoice
    | EndOfStream

let promptMenuChoice (label: string) =
    printf "%s" label
    match Console.ReadLine() with
    | null -> EndOfStream
    | raw ->
        match Int32.TryParse(raw.Trim()) with
        | true, v -> Choice v
        | _ ->
            printfn "Invalid input. Please enter a whole number."
            InvalidChoice

let rec menuLoop () =
    printfn "\n========== UNIT 2: F# STUDENT MANAGER =========="
    printfn "1. Add Student"
    printfn "2. View All Students"
    printfn "3. Update Student"
    printfn "4. Delete Student"
    printfn "5. Filter by Department (List.filter)"
    printfn "6. Show Formatted Labels (List.map)"
    printfn "7. Run Async Summary"
    printfn "8. Exit"

    match promptMenuChoice "Choose an option (1-8): " with
    | Choice 1 ->
        handleAdd ()
        menuLoop ()
    | Choice 2 ->
        fetchAllStudents () |> displayTable
        menuLoop ()
    | Choice 3 ->
        handleUpdate ()
        menuLoop ()
    | Choice 4 ->
        handleDelete ()
        menuLoop ()
    | Choice 5 ->
        match promptNonEmpty "Enter department name: " with
        | Some dept ->
            fetchAllStudents ()
            |> filterByDepartment dept
            |> displayTable
        | None -> ()
        menuLoop ()
    | Choice 6 ->
        let labels = fetchAllStudents () |> formatStudentLabels
        if List.isEmpty labels then
            printfn "No student records found."
        else
            labels |> List.iter (printfn " - %s")
        menuLoop ()
    | Choice 7 ->
        handleSummary ()
        menuLoop ()
    | Choice 8
    | EndOfStream ->
        printfn "Exiting F# Student Manager."
    | Choice _ ->
        printfn "Please enter a number between 1 and 8."
        menuLoop ()
    | InvalidChoice ->
        menuLoop ()

[<EntryPoint>]
let main (_argv: string[]) =
    try
        initDatabase ()
        printfn "SQLite database initialized (unit2_students.db)."
        menuLoop ()
        0
    with
    | :? SqliteException as ex ->
        printfn "Database error: %s" ex.Message
        1
    | ex ->
        printfn "Unexpected error: %s" ex.Message
        1

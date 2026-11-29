module Exp15

open System
open Microsoft.Data.Sqlite
open MongoDB.Bson
open MongoDB.Driver

let printSqliteStudents (conn: SqliteConnection) =
    use cmd = conn.CreateCommand()
    cmd.CommandText <- "SELECT Id, Name, Age FROM Students ORDER BY Id"
    use reader = cmd.ExecuteReader()

    let mutable count = 0
    while reader.Read() do
        count <- count + 1
        printfn "  ID: %d | Name: %s | Age: %d"
            (reader.GetInt32(0))
            (reader.GetString(1))
            (reader.GetInt32(2))

    if count = 0 then
        printfn "  (no records)"

let runSqliteDemo () =
    printfn "\n--- SQLite CRUD Demo ---"
    use conn = new SqliteConnection("Data Source=lab8_students.db")
    conn.Open()

    use createCmd = conn.CreateCommand()
    createCmd.CommandText <-
        """
        CREATE TABLE IF NOT EXISTS Students (
            Id INTEGER PRIMARY KEY,
            Name TEXT NOT NULL,
            Age INTEGER NOT NULL
        );
        """
    createCmd.ExecuteNonQuery() |> ignore

    use resetCmd = conn.CreateCommand()
    resetCmd.CommandText <- "DELETE FROM Students WHERE Id = $id"
    resetCmd.Parameters.AddWithValue("$id", 101) |> ignore
    resetCmd.ExecuteNonQuery() |> ignore

    use insertCmd = conn.CreateCommand()
    insertCmd.CommandText <- "INSERT INTO Students (Id, Name, Age) VALUES ($id, $name, $age)"
    insertCmd.Parameters.AddWithValue("$id", 101) |> ignore
    insertCmd.Parameters.AddWithValue("$name", "Divyanshi") |> ignore
    insertCmd.Parameters.AddWithValue("$age", 21) |> ignore
    insertCmd.ExecuteNonQuery() |> ignore
    printfn "[CREATE] Inserted student record:"
    printSqliteStudents conn

    printfn "\n[READ] Queried student records:"
    printSqliteStudents conn

    use updateCmd = conn.CreateCommand()
    updateCmd.CommandText <- "UPDATE Students SET Age = $age WHERE Id = $id"
    updateCmd.Parameters.AddWithValue("$age", 22) |> ignore
    updateCmd.Parameters.AddWithValue("$id", 101) |> ignore
    updateCmd.ExecuteNonQuery() |> ignore
    printfn "\n[UPDATE] Updated student age to 22:"
    printSqliteStudents conn

    use deleteCmd = conn.CreateCommand()
    deleteCmd.CommandText <- "DELETE FROM Students WHERE Id = $id"
    deleteCmd.Parameters.AddWithValue("$id", 101) |> ignore
    deleteCmd.ExecuteNonQuery() |> ignore
    printfn "\n[DELETE] Deleted student record:"
    printSqliteStudents conn

let runMongoDemo () =
    printfn "\n--- MongoDB CRUD Demo ---"
    let uri = Environment.GetEnvironmentVariable("MONGODB_URI")

    if String.IsNullOrWhiteSpace(uri) then
        printfn "Skipping MongoDB CRUD: set the MONGODB_URI environment variable to run MongoDB operations."
    else
        let client = MongoClient(uri)
        let db = client.GetDatabase("Lab8Exp15")
        let students = db.GetCollection<BsonDocument>("Students")
        let filter = Builders<BsonDocument>.Filter.Eq("StudentId", BsonInt32(101))

        students.DeleteOne(filter) |> ignore

        let doc = BsonDocument()
        doc.Add("StudentId", BsonInt32(101)) |> ignore
        doc.Add("Name", BsonString("Divyanshi")) |> ignore
        doc.Add("Age", BsonInt32(21)) |> ignore
        students.InsertOne(doc)
        printfn "[CREATE] Inserted document into MongoDB."

        printfn "\n[READ] Matching documents:"
        for item in students.Find(filter).ToList() do
            printfn "  %s" (item.ToJson())

        let update = Builders<BsonDocument>.Update.Set("Age", BsonInt32(22))
        students.UpdateOne(filter, update) |> ignore
        printfn "\n[UPDATE] Updated document age to 22:"
        for item in students.Find(filter).ToList() do
            printfn "  %s" (item.ToJson())

        students.DeleteOne(filter) |> ignore
        let remaining = students.Find(filter).ToList().Count
        printfn "\n[DELETE] Deleted document. Remaining matching count: %d" remaining

[<EntryPoint>]
let main (_argv: string[]) =
    try
        printfn "========================================="
        printfn "  Lab 8 Exp 15: SQLite & MongoDB CRUD"
        printfn "========================================="

        runSqliteDemo ()
        runMongoDemo ()

        printfn "\nAll database operations finished."
        0
    with
    | ex ->
        printfn "\nDatabase error: %s" ex.Message
        1

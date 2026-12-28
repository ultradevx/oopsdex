// Oopsdex example: A Swift variable is put directly into an SQL query
//
// Open this file in VS Code with the Oopsdex extension. The "let sql" line in
// findUser is underlined. Move the mouse over it to read why. A name like
// x' OR '1'='1 changes what the query does.

import SQLite3

final class UserStore {
    private let db: OpaquePointer

    init(db: OpaquePointer) {
        self.db = db
    }

    func findUser(named name: String) -> Bool {
        let sql = "SELECT * FROM users WHERE name = '\(name)'"
        var statement: OpaquePointer?
        guard sqlite3_prepare_v2(db, sql, -1, &statement, nil) == SQLITE_OK else {
            return false
        }
        defer { sqlite3_finalize(statement) }
        return sqlite3_step(statement) == SQLITE_ROW
    }
}

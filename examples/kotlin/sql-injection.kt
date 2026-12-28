// Oopsdex example: A Kotlin variable is put directly into an SQL query
//
// Open this file in VS Code with the Oopsdex extension. The db.rawQuery line
// below is underlined. Move the mouse over it to read why: a name like
// "x' OR '1'='1" changes what the query does.

package com.example.notes

import android.content.Context
import android.database.sqlite.SQLiteDatabase
import android.database.sqlite.SQLiteOpenHelper

class UserStore(context: Context) : SQLiteOpenHelper(context, "users.db", null, 1) {

    override fun onCreate(db: SQLiteDatabase) {
        db.execSQL("CREATE TABLE users (id INTEGER PRIMARY KEY, name TEXT)")
    }

    override fun onUpgrade(db: SQLiteDatabase, oldVersion: Int, newVersion: Int) {}

    fun hasUser(name: String): Boolean {
        val db = readableDatabase
        db.rawQuery("SELECT * FROM users WHERE name = '$name'", null).use { cursor ->
            return cursor.moveToFirst()
        }
    }
}

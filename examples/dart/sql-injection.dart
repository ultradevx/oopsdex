// Oopsdex example: A Dart variable is put directly into an SQL query
//
// Open this file in VS Code with the Oopsdex extension. The db.rawQuery line in
// findUser is underlined. Move the mouse over it to read why. A name like
// x' OR '1'='1 changes what the query does.

import 'package:sqflite/sqflite.dart';

class UserRepository {
  UserRepository(this.db);

  final Database db;

  Future<Map<String, Object?>?> findUser(String name) async {
    final rows = await db.rawQuery("SELECT * FROM users WHERE name = '$name'");
    if (rows.isEmpty) {
      return null;
    }
    return rows.first;
  }
}

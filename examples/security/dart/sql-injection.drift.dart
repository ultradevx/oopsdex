// Oopsdex example: A Dart variable is put directly into an SQL query
//
// Open this file in VS Code with the Oopsdex extension. The customSelect line in
// findUser is underlined. Move the mouse over it to read why. A name like
// x' OR '1'='1 changes what the query does.

import 'package:drift/drift.dart';
import 'package:drift/native.dart';

part 'sql-injection.drift.g.dart';

class Users extends Table {
  IntColumn get id => integer().autoIncrement()();
  TextColumn get name => text()();
}

@DriftDatabase(tables: [Users])
class AppDatabase extends _$AppDatabase {
  AppDatabase() : super(NativeDatabase.memory());
  @override
  int get schemaVersion => 1;
  Future<List<QueryRow>> findUser(String name) {
    return customSelect("SELECT * FROM users WHERE name = '$name'").get();
  }
}

// Oopsdex example: The Flutter app saves a login token without encryption
//
// Open this file in VS Code with the Oopsdex extension. The prefs.setString line
// below is underlined. Move the mouse over it to read why. SharedPreferences is a
// plain file on the phone, so the token can be read from a backup.

import 'package:http/http.dart' as http;
import 'package:shared_preferences/shared_preferences.dart';

class AuthService {
  AuthService(this.client);

  final http.Client client;

  Future<void> signIn(Uri loginUrl, Map<String, String> form) async {
    final response = await client.post(loginUrl, body: form);
    if (response.statusCode != 200) {
      throw Exception('Sign in failed');
    }
    final token = response.body;
    final prefs = await SharedPreferences.getInstance();
    await prefs.setString('token', token);
  }
}

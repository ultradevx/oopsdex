entry=dart/flutter/null-is-not-a-subtype

cause() {
  write lib/page.dart <<'E'
  import 'dart:convert';
  import 'package:material_ui/material_ui.dart';

  class User {
    User.fromJson(Map<String, dynamic> json) : name = json['name'];
    final String name;
  }

  class ProfilePage extends StatelessWidget {
    const ProfilePage({super.key});

    @override
    Widget build(BuildContext context) {
      // What the server sent: this user has no name.
      final user = User.fromJson(jsonDecode('{"id": 1}'));
      return Text('Hello ${user.name}');
    }
  }
E
}

try() {
  visit 'ProfilePage()'
}

fix_2() {
  sed -i -e "s/json\['name'\]/json['name'] as String?/" -e 's/final String name/final String? name/' \
    -e "s/user.name}/user.name ?? 'Guest'}/" lib/page.dart
}

fix_3() {
  sed -i "s/json\['name'\]/json['name'] ?? ''/" lib/page.dart
}

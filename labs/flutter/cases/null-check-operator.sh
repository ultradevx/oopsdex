entry=dart/null-check-operator

cause() {
  write lib/page.dart <<'E'
  import 'package:material_ui/material_ui.dart';

  class User {
    const User({this.name});
    final String? name;
  }

  class ProfilePage extends StatelessWidget {
    const ProfilePage({super.key, this.user = const User()});
    final User user;

    @override
    Widget build(BuildContext context) => Text('Hello ${user.name!}');
  }
E
}

try() {
  visit 'ProfilePage()'
}

fix() {
  sed -i "s/user.name!/user.name ?? 'Guest'/" lib/page.dart
}

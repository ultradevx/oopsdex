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

fix_3() {
  sed -i "s/user.name!/user.name ?? 'Guest'/" lib/page.dart
}

fix_4() {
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
    Widget build(BuildContext context) {
      final name = user.name;
      if (name != null) return Text('Hello $name');
      return const Text('Hello');
    }
  }
E
}

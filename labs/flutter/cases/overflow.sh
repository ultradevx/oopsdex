entry=dart/flutter/overflow

cause() {
  write lib/page.dart <<'E'
  import 'package:material_ui/material_ui.dart';

  class ProductPage extends StatelessWidget {
    const ProductPage({super.key});

    @override
    Widget build(BuildContext context) => const Row(children: [
          Icon(Icons.local_cafe),
          Text('Green tea from the mountains, picked by hand in the first week of spring'),
        ]);
  }
E
}

try() {
  visit 'ProductPage()'
}

fix_1() {
  sed -i "s/Text(\(.*\)),$/Expanded(child: Text(\1)),/" lib/page.dart
}

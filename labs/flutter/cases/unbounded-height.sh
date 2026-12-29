entry=dart/flutter/unbounded-height

cause() {
  write lib/page.dart <<'E'
  import 'package:material_ui/material_ui.dart';

  class ProductsPage extends StatelessWidget {
    const ProductsPage({super.key});

    @override
    Widget build(BuildContext context) => Column(children: [
          const Text('Our products'),
          ListView(children: const [Text('Tea'), Text('Cup')]),
        ]);
  }
E
}

try() {
  visit 'ProductsPage()'
}

fix() {
  sed -i 's/ListView(\(.*\)),$/Expanded(child: ListView(\1)),/' lib/page.dart
}

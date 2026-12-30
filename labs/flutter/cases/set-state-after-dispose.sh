entry=dart/flutter/set-state-after-dispose

cause() {
  write lib/page.dart <<'E'
  import 'package:material_ui/material_ui.dart';

  class OrdersPage extends StatefulWidget {
    const OrdersPage({super.key});

    @override
    State<OrdersPage> createState() => _OrdersPageState();
  }

  class _OrdersPageState extends State<OrdersPage> {
    var orders = 'Loading';

    @override
    void initState() {
      super.initState();
      load();
    }

    Future<void> load() async {
      // The answer of the server comes when the page is already closed.
      await Future<void>.delayed(const Duration(milliseconds: 500));
      setState(() => orders = '3 orders');
    }

    @override
    Widget build(BuildContext context) => Text(orders);
  }
E
}

try() {
  visit 'OrdersPage()'
}

fix_1() {
  sed -i 's/^    setState(/    if (!mounted) return;\n&/' lib/page.dart
}

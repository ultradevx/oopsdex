# setState ran after the page was closed (Flutter)

Tested on 2026-12-30 with Flutter 3.50.4, Dart 3.14.4.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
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
````

## 2. Run the app
````sh
visit 'OrdersPage()'
````

It fails with the real error:
````text
00:00 +0: loading /app/test/visit_test.dart
00:00 +0: open the page
══╡ EXCEPTION CAUGHT BY FLUTTER TEST FRAMEWORK ╞════════════════════════════════════════════════════
The following assertion was thrown running a test:
setState() called after dispose(): _OrdersPageState#37520(lifecycle state: defunct, not mounted)
This error happens if you call setState() on a State object for a widget that no longer appears in
the widget tree (e.g., whose parent widget no longer includes the widget in its build). This error
can occur when code calls setState() from a timer, from an animation callback, or after an
asynchronous operation (such as an awaited network request or other Future) completes after the
widget has been removed from the tree.
The preferred solution is to cancel the timer or stop listening to the animation in the dispose()
callback. Another solution is to check the "mounted" property of this object before calling
setState() to ensure the object is still in the tree.
… (5 more lines) …
#1      State.setState (package:flutter/src/widgets/framework.dart:1202:6)
#2      _OrdersPageState.load (package:shop/page.dart:22:5)
<asynchronous suspension>
The test description was:
  open the page
════════════════════════════════════════════════════════════════════════════════════════════════════
00:00 +0 -1: open the page [E]
  Test failed. See exception logs above.
  The test description was: open the page
00:00 +0 -1: Some tests failed.
Failing tests:
  /app/test/visit_test.dart: open the page
````

## 3. What Oopsdex says
````text
❌ setState ran after the page was closed (Flutter)
   setState() called after dispose(): _OrdersPageState#37520(lifecycle state: defunct, not mounted)
````

## 4. Step 1 of the fix

> 1. After an `await`, check before you update: `if (!mounted) return;`

````sh
sed -i 's/^    setState(/    if (!mounted) return;\n&/' lib/page.dart
````

Ran with Flutter 3.50.4, Dart 3.14.4.
The error is gone:
````text
00:00 +0: loading /app/test/visit_test.dart
00:00 +0: open the page
00:00 +1: All tests passed!
````

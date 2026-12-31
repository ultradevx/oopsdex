# A ListView has no height limit inside a Column (Flutter)

Tested on 2026-12-30 with Flutter 3.50.4, Dart 3.14.4.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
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
````

## 2. Run the app
````sh
visit 'ProductsPage()'
````

It fails with the real error:
````text
00:00 +0: loading /app/test/visit_test.dart
00:00 +0: open the page
══╡ EXCEPTION CAUGHT BY RENDERING LIBRARY ╞═════════════════════════════════════════════════════════
The following assertion was thrown during performResize():
Vertical viewport was given unbounded height.
Viewports expand in the scrolling direction to fill their container. In this case, a vertical
viewport was given an unlimited amount of vertical space in which to expand. This situation
typically happens when a scrollable widget is nested inside another scrollable widget.
If this widget is always nested in a scrollable widget there is no need to use a viewport because
there will always be enough vertical space for the children. In this case, consider using a Column
or Wrap instead. Otherwise, consider using a CustomScrollView to concatenate arbitrary slivers into
a single scrollable.
The relevant error-causing widget was:
… (2218 more lines) …
════════════════════════════════════════════════════════════════════════════════════════════════════
══╡ EXCEPTION CAUGHT BY FLUTTER TEST FRAMEWORK ╞════════════════════════════════════════════════════
The following message was thrown:
Multiple exceptions (15) were detected during the running of the current test, and at least one was
unexpected.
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
❌ A ListView has no height limit inside a Column (Flutter)
   Vertical viewport was given unbounded height.
❌ A value marked with ! was null
   Null check operator used on a null value
````

## 4. Step 1 of the fix

> 1. Wrap the list in `Expanded`, so it fills the room that is left:
>    `Expanded(child: ListView(...))`

````sh
sed -i 's/ListView(\(.*\)),$/Expanded(child: ListView(\1)),/' lib/page.dart
````

Ran with Flutter 3.50.4, Dart 3.14.4.
The error is gone:
````text
00:00 +0: loading /app/test/visit_test.dart
00:00 +0: open the page
00:00 +1: All tests passed!
````

## 5. Step 2 of the fix

> 2. For a short list, `shrinkWrap: true` also works. It is slow for long lists.

````sh
sed -i 's/ListView(/&shrinkWrap: true, /' lib/page.dart
````

Ran with Flutter 3.50.4, Dart 3.14.4.
The error is gone:
````text
00:00 +0: loading /app/test/visit_test.dart
00:00 +0: open the page
00:00 +1: All tests passed!
````

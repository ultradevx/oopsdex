# A Row or Column holds more than fits (Flutter)

Tested on 2026-12-30 with Flutter 3.50.4, Dart 3.14.4.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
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
````

## 2. Run the app
````sh
visit 'ProductPage()'
````

It fails with the real error:
````text
00:00 +0: loading /app/test/visit_test.dart
00:00 +0: open the page
══╡ EXCEPTION CAUGHT BY RENDERING LIBRARY ╞═════════════════════════════════════════════════════════
The following assertion was thrown during layout:
A RenderFlex overflowed by 650 pixels on the right.
The overflowing RenderFlex has an orientation of Axis.horizontal.
The edge of the RenderFlex that is overflowing has been marked in the rendering with a yellow and
black striped pattern. This is usually caused by the contents being too big for the RenderFlex.
Consider applying a flex factor (e.g. using an Expanded widget) to force the children of the
RenderFlex to fit within the available space instead of being sized to their natural size.
This is considered an error condition because it indicates that there is content that cannot be
seen. If the content is legitimately bigger than the available space, consider clipping it with a
ClipRect widget before putting it in the flex, or using a scrollable container rather than a Flex,
… (63 more lines) …
#8      TextTreeRenderer._debugRender (package:flutter/src/foundation/diagnostics.dart:1304:14)
#9      TextTreeRenderer.render (package:flutter/src/foundation/diagnostics.dart:1134:14)
#10     FlutterError.dumpErrorToConsole (package:flutter/src/foundation/assertions.dart:1031:13)
#11     _defaultTestExceptionReporter (package:flutter_test/src/test_exception_reporter.dart:29:16)
#12     TestWidgetsFlutterBinding._createTestCompletionHandler.<anonymous closure> (package:flutter_test/src/binding.dart:1729:28)
<asynchronous suspension>
(elided 6 frames from dart:async and package:stack_trace)
This exception was caught while trying to describe the user-relevant code of another error.
════════════════════════════════════════════════════════════════════════════════════════════════════
00:00 +0 -1: Some tests failed.
Failing tests:
  /app/test/visit_test.dart: open the page
````

## 3. What Oopsdex says
````text
❌ A Row or Column holds more than fits (Flutter)
   A RenderFlex overflowed by 650 pixels on the right.
````

## 4. Step 1 of the fix

> 1. In a `Row`, wrap the wide child in `Expanded` or `Flexible`, so it takes only the room
>    that is left.

````sh
sed -i "s/Text(\(.*\)),$/Expanded(child: Text(\1)),/" lib/page.dart
````

Ran with Flutter 3.50.4, Dart 3.14.4.
The error is gone:
````text
00:00 +0: loading /app/test/visit_test.dart
00:00 +0: open the page
00:00 +1: All tests passed!
````

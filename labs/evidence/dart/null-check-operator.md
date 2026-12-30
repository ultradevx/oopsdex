# A value marked with ! was null

Tested on 2026-12-30 with Flutter 3.50.4, Dart 3.14.4.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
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
````

## 2. Run the app
````sh
visit 'ProfilePage()'
````

It fails with the real error:
````text
00:00 +0: loading /app/test/visit_test.dart
00:00 +0: open the page
══╡ EXCEPTION CAUGHT BY WIDGETS LIBRARY ╞═══════════════════════════════════════════════════════════
The following _TypeError was thrown building ProfilePage(dirty):
Null check operator used on a null value
When the exception was thrown, this was the stack:
#0      ProfilePage.build (package:shop/page.dart:13:64)
#1      StatelessElement.build (package:flutter/src/widgets/framework.dart:5907:49)
#2      ComponentElement.performRebuild (package:flutter/src/widgets/framework.dart:5835:15)
#3      Element.rebuild (package:flutter/src/widgets/framework.dart:5547:7)
#4      ComponentElement._firstBuild (package:flutter/src/widgets/framework.dart:5817:5)
#5      ComponentElement.mount (package:flutter/src/widgets/framework.dart:5811:5)
...     Normal element mounting (25 frames)
… (131 more lines) …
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
❌ A value marked with ! was null
   Null check operator used on a null value
````

## 4. Step 3 of the fix

> 3. Or give a default: `user.name ?? ''`

````sh
sed -i "s/user.name!/user.name ?? 'Guest'/" lib/page.dart
````

Ran with Flutter 3.50.4, Dart 3.14.4.
The error is gone:
````text
00:00 +0: loading /app/test/visit_test.dart
00:00 +0: open the page
00:00 +1: All tests passed!
````

## 5. Step 4 of the fix

> 4. Or check first:
>    `final name = user.name; if (name != null) print(name.length);`

````sh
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
````

Ran with Flutter 3.50.4, Dart 3.14.4.
The error is gone:
````text
00:00 +0: loading /app/test/visit_test.dart
00:00 +0: open the page
00:00 +1: All tests passed!
````

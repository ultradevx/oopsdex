# A value has another type than your Dart code expects

Tested on 2026-12-30 with Flutter 3.50.4, Dart 3.14.4.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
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
type 'Null' is not a subtype of type 'String'
When the exception was thrown, this was the stack:
#0      new User.fromJson (package:shop/page.dart:5:46)
#1      ProfilePage.build (package:shop/page.dart:15:23)
#2      StatelessElement.build (package:flutter/src/widgets/framework.dart:5907:49)
#3      ComponentElement.performRebuild (package:flutter/src/widgets/framework.dart:5835:15)
#4      Element.rebuild (package:flutter/src/widgets/framework.dart:5547:7)
#5      ComponentElement._firstBuild (package:flutter/src/widgets/framework.dart:5817:5)
#6      ComponentElement.mount (package:flutter/src/widgets/framework.dart:5811:5)
… (132 more lines) …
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
❌ A value has another type than your Dart code expects
   type 'Null' is not a subtype of type 'String'
````

## 4. Step 2 of the fix

> 2. If the field may be missing, say so: `json['name'] as String?`

````sh
sed -i -e "s/json\['name'\]/json['name'] as String?/" -e 's/final String name/final String? name/' \
  -e "s/user.name}/user.name ?? 'Guest'}/" lib/page.dart
````

Ran with Flutter 3.50.4, Dart 3.14.4.
The error is gone:
````text
00:00 +0: loading /app/test/visit_test.dart
00:00 +0: open the page
00:00 +1: All tests passed!
````

## 5. Step 3 of the fix

> 3. Or give it a default: `json['name'] ?? ''`

````sh
sed -i "s/json\['name'\]/json['name'] ?? ''/" lib/page.dart
````

Ran with Flutter 3.50.4, Dart 3.14.4.
The error is gone:
````text
00:00 +0: loading /app/test/visit_test.dart
00:00 +0: open the page
00:00 +1: All tests passed!
````

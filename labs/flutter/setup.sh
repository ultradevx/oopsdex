# The newest Flutter, exactly as "flutter create" makes an app. The cases run it with
# "flutter test", so they need no phone and no browser.
export FLUTTER_SUPPRESS_ANALYTICS=true DART_SUPPRESS_ANALYTICS=true

setup() {
  flutter create --empty --platforms web --project-name shop .
}

versions() {
  flutter --version | sed -n 's/^\(Flutter [^ ]*\).*/\1/p; s/.*\(Dart [^ ]*\).*/\1/p'
}

# visit <widget> opens a page of the app in a test, on a screen like the one of a phone, and
# closes it after a second.
visit() {
  write test/visit_test.dart <<E
  import 'package:flutter_test/flutter_test.dart';
  import 'package:material_ui/material_ui.dart';
  import 'package:shop/page.dart';

  void main() {
    testWidgets('open the page', (tester) async {
      tester.view.devicePixelRatio = 1;
      tester.view.physicalSize = const Size(400, 800);
      addTearDown(tester.view.reset);
      await tester.pumpWidget(const MaterialApp(home: Scaffold(body: $1)));
      await tester.pump(const Duration(milliseconds: 100));
      await tester.pumpWidget(const Text('Another page', textDirection: TextDirection.ltr));
      await tester.pump(const Duration(seconds: 1));
    });
  }
E
  flutter test --reporter expanded
}

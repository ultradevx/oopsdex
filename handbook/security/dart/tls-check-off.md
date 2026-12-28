---
title: Dart doesn't check who it is talking to
files: '*.dart'
match: '[bB]adCertificate(Callback)?\s*[=:]\s*\(?\([^)]*\)\s*(=>\s*true\b|\{\s*return\s+true\b)'
unsafe:
  - 'client.badCertificateCallback = (cert, host, port) => true;'
  - '..badCertificateCallback = (X509Certificate cert, String host, int port) => true;'
  - 'client.badCertificateCallback = (cert, host, port) { return true; };'
  - 'SecureSocket.connect(host, 443, onBadCertificate: (_) => true);'
safe:
  - 'final client = HttpClient();'
  - 'final client = HttpClient(context: context);'
  - 'client.badCertificateCallback = (cert, host, port) => false;'
fix:
  title: Don't accept a bad certificate
  replace: '([bB]adCertificate(Callback)?\s*[=:]\s*\(?\([^)]*\)\s*(=>\s*|\{\s*return\s+))true\b'
  with: '${1}false'
  fixed:
    - unsafe: 'client.badCertificateCallback = (cert, host, port) => true;'
      fixed: 'client.badCertificateCallback = (cert, host, port) => false;'
    - unsafe: '..badCertificateCallback = (X509Certificate cert, String host, int port) => true;'
      fixed: '..badCertificateCallback = (X509Certificate cert, String host, int port) => false;'
    - unsafe: 'client.badCertificateCallback = (cert, host, port) { return true; };'
      fixed: 'client.badCertificateCallback = (cert, host, port) { return false; };'
    - unsafe: 'SecureSocket.connect(host, 443, onBadCertificate: (_) => true);'
      fixed: 'SecureSocket.connect(host, 443, onBadCertificate: (_) => false);'
links:
  - https://api.dart.dev/dart-io/HttpClient/badCertificateCallback.html
  - https://api.dart.dev/dart-io/SecurityContext/setTrustedCertificatesBytes.html
---

## Risk
The connection is encrypted, but it could be with anyone. Somebody in the same Wi-Fi can
pretend to be your server, and read or change everything, including passwords.

## Fix
1. Remove the line. If the certificate is out of date, renew it on the server.
2. If the server uses your company's own certificate, trust only that one. Add the file to
   the assets of the app:
   ```dart
   final pem = await rootBundle.load('assets/company-ca.pem');
   final context = SecurityContext(withTrustedRoots: true)
     ..setTrustedCertificatesBytes(pem.buffer.asUint8List());
   final client = HttpClient(context: context);
   ```
3. If it fails only on some old phones, the server may not send its whole certificate
   chain. Correct that on the server.

A check for the name, like `host == 'api.example.com'`, isn't enough. Somebody who
pretends to be your server uses the same name.

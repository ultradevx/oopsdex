// Oopsdex example: Dart doesn't check who it is talking to
//
// Open this file in VS Code with the Oopsdex extension. The badCertificateCallback
// line below is underlined. Move the mouse over it to read why, or press Ctrl+.
// (Cmd+. on a Mac) and choose "Fix it": Oopsdex changes true to false, so bad
// certificates are refused again.

import 'dart:convert';
import 'dart:io';

Future<String> fetchPrices(Uri url) async {
  final client = HttpClient();
  client.badCertificateCallback = (cert, host, port) => true;
  try {
    final request = await client.getUrl(url);
    final response = await request.close();
    return await response.transform(utf8.decoder).join();
  } finally {
    client.close();
  }
}

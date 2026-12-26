---
title: The server answered Dio with an error status
match: 'DioException \[bad response\]'
example: 'DioException [bad response]: This exception was thrown because the response has a status code of 404 and RequestOptions.validateStatus was configured to throw for this status code.'
links: https://pub.dev/packages/dio
---

## Cause
The request reached the server, but it answered with an error status. The number in the
message says which one.

## Fix
1. Catch it and read what the server said:
   `try { await dio.get(url); } on DioException catch (e) { print(e.response?.data); }`
2. For 404, check the address. For 401 or 403, check your login. For 500, look at the
   server's log.

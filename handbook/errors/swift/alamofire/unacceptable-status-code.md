---
title: The server answered your Alamofire request with an error
match:
  - 'Response status code was unacceptable: \d+'
  - 'unacceptableStatusCode\(code: \d+\)'
example:
  - 'Response status code was unacceptable: 404.'
  - 'responseValidationFailed(reason: Alamofire.AFError.ResponseValidationFailureReason.unacceptableStatusCode(code: 404))'
links: https://github.com/Alamofire/Alamofire/blob/master/Documentation/Usage.md#response-validation
---

## Cause
The request arrived, but the server answered with a number outside of 200 to 299.
`.validate()` makes an error of it. That is good: without it, a 404 looks like a success.

## Fix
1. The number says what is wrong:
   - `400` or `422`: the server doesn't like the data that you sent.
   - `401`: the login or token is missing, wrong or too old.
   - `403`: you are logged in, but you may not do this.
   - `404`: the address is wrong, or the thing isn't there anymore.
   - `500` and higher: the mistake is on the server. Look into its log.
2. Read the answer of the server. It often says more, and you still have it:
   ```swift
   print(String(decoding: response.data ?? Data(), as: UTF8.self))
   ```
3. Check the address that was really used: `print(response.request?.url as Any)`
4. Keep `.validate()`. To show your own message, look at `response.response?.statusCode`

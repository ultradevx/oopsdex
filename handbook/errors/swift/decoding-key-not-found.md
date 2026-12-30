---
title: The JSON doesn't have a key that your Swift struct needs
match:
  - 'keyNotFound\(.*stringValue: '
  - 'DecodingError\.keyNotFound: Key '
  - 'No value associated with key '
example:
  - 'keyNotFound(CodingKeys(stringValue: "userName", intValue: nil), Swift.DecodingError.Context(codingPath: [], debugDescription: "No value associated with key CodingKeys(stringValue: \"userName\", intValue: nil) (\"userName\").", underlyingError: nil))'
  - 'DecodingError.keyNotFound: Key ''userName'' not found in keyed decoding container. Path: users[1].'
links: https://developer.apple.com/documentation/foundation/encoding-and-decoding-custom-types
---

## Cause
The names in the JSON and in your `struct` aren't the same, like `user_name` and
`userName`. Or the server left the key out, for example because it sent an error instead.

## Fix
1. Look at what the server really sends: `print(String(decoding: data, as: UTF8.self))`
2. The message has the name of the key, and the path to it: `users[1]` is the second user.
   Print `error` itself, because `error.localizedDescription` doesn't say the name.
3. If all names are written like `user_name`, let Swift change them:
   ```swift
   let decoder = JSONDecoder()
   decoder.keyDecodingStrategy = .convertFromSnakeCase
   ```
4. For other names, write them down inside of the `struct`, with a `case` for each key:
   ```swift
   enum CodingKeys: String, CodingKey {
       case userName = "login"
   }
   ```
5. If the key can be missing, add a `?`: `let userName: String?`

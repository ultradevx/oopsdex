---
title: The JSON looks different than Gson expects
match: 'Expected BEGIN_(?:OBJECT|ARRAY) but was \w+ at line'
example:
  - 'java.lang.IllegalStateException: Expected BEGIN_OBJECT but was STRING at line 1 column 1 path $'
  - 'java.lang.IllegalStateException: Expected BEGIN_OBJECT but was BEGIN_ARRAY at line 1 column 2 path $'
links:
  - https://github.com/google/gson/blob/main/Troubleshooting.md#unexpected-json-structure
  - https://github.com/google/gson/blob/main/UserGuide.md
---

## Cause
Gson wanted `{` (an object) or `[` (a list) at this place, but found something else. The
end of the message says where: `path $` is the very beginning, and `path $.user` is the
field `user`.

## Fix
1. Print the text before you read it. This mostly answers it:
   `System.out.println(json);`
2. If it's a web page (`<html>`) or a sentence, the server sent an error, not JSON. Look
   at the status and the address first. With Retrofit, check `response.isSuccessful()`.
3. If it says `but was BEGIN_ARRAY`, the JSON is a list. Read a list:
   `User[] users = gson.fromJson(json, User[].class);`
   With Retrofit, use `Call<List<User>>` and not `Call<User>`.
4. If it says `Expected BEGIN_ARRAY but was BEGIN_OBJECT`, it's the other way round. Often
   the list is inside: `{"users": [...]}`. Then make a class with a field `users`.
5. If the path has a name, the type of this field in your class is wrong. Some servers
   send `""` or `[]` when there is nothing. Then it's best to fix the server.

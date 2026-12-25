---
title: A value has another type than your Dart code expects
match: 'type ''[^'']+'' is not a subtype of type ''[^'']+'''
example: 'type ''Null'' is not a subtype of type ''String'''
links: https://docs.flutter.dev/data-and-backend/serialization/json
---

## Cause
A value is used as a type it does not have. It often comes from JSON, where a field is
missing (Null), has another name or is a number instead of text.

## Fix
1. Print the JSON and compare the field names, letter by letter.
2. If the field may be missing, say so: `json['name'] as String?`
3. Or give it a default: `json['name'] ?? ''`
4. If the server sends a number where you want text, convert it: `'${json['age']}'`

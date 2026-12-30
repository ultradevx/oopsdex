---
title: The key in your request isn't like the key of the DynamoDB table
match:
  - 'The provided key element does not match the schema'
  - 'The number of conditions on the keys is invalid'
  - 'ValidationException.*: One of the required keys was not given a value'
example:
  - 'ValidationException: The provided key element does not match the schema'
  - 'ValidationException: The number of conditions on the keys is invalid'
  - 'ValidationException: One of the required keys was not given a value'
links: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/WorkingWithItems.html
---

## Cause
To read, change or delete one item, DynamoDB needs its whole key, and nothing else. Here a
part is missing, has another name or type, or there is one too many. DynamoDB on your own
computer writes this in other words.

## Fix
1. Look at the key of the table. `HASH` is the partition key, `RANGE` is the sort key:
   `aws dynamodb describe-table --table-name orders --query Table.KeySchema`
2. If the table has both, send both: `Key: { userId: 'u1', orderId: 5 }`
3. Compare the names letter by letter. `userid` isn't `userId`.
4. Compare the types. The number `5` and the text `'5'` are different. A value from an
   address or a form is always a text, so change it first: `Number(id)`
5. If you only know the partition key, use `Query` instead of `GetItem`. It gives a list.
6. If you search by another field, `GetItem` can't do that. Make an index, and use `Query`
   with its `IndexName`.

---
title: Python can't turn this value into JSON
match: 'TypeError: Object of type \S+ is not JSON serializable'
example:
  - 'TypeError: Object of type datetime is not JSON serializable'
  - 'TypeError: Object of type int64 is not JSON serializable'
links:
  - https://docs.python.org/3/library/json.html#py-to-json-table
  - https://docs.python.org/3/library/datetime.html#datetime.datetime.isoformat
---

## Cause
JSON knows only texts, numbers, `true`, `false`, `null`, lists and objects. Somewhere in
your data is a value of another type. The message says which type it is.

## Fix
1. Turn this value into a simple one before `json.dumps`:
   - `datetime` and `date`: `created.isoformat()`
   - `set`: `sorted(tags)`, or `list(tags)`
   - `int64` and `float32` from NumPy or pandas: `count.item()`
   - `ndarray` from NumPy: `values.tolist()`
   - `Decimal`: `str(price)`, so that no digit gets lost
   - `bytes`: `data.decode("utf-8")`, if it is text
2. If there are dates in many places, give `json.dumps` a function for them:
   ```python
   def to_json(value):
       if isinstance(value, (date, datetime)):
           return value.isoformat()
       raise TypeError(f"{type(value).__name__} is not JSON serializable")

   text = json.dumps(order, default=to_json)
   ```
3. For an object of your own class, choose what belongs into the JSON:
   `json.dumps({"id": user.id, "name": user.name})`

`default=str` is short, and fine for dates. But it hides mistakes: a NumPy number
becomes the text `"5"`, a `set` becomes `"{1, 2}"`, and an object becomes
`"<User object at 0x...>"`.

---
title: The answer of your FastAPI function doesn't fit its model
match: 'ResponseValidationError: \d+ validation error'
example:
  - 'fastapi.exceptions.ResponseValidationError: 1 validation error:'
  - 'fastapi.exceptions.ResponseValidationError: 2 validation errors:'
links:
  - https://fastapi.tiangolo.com/tutorial/response-model/
  - https://fastapi.tiangolo.com/tutorial/handling-errors/
---

## Cause
Your function returns something else than its `response_model`, or the type after `->`,
promises. The visitor did nothing wrong and only sees "500 Internal Server Error".

## Fix
1. Read the line below. `loc` names the field, `msg` says what is wrong, and `input` is
   what your function returned:
   ```text
   {'loc': ('response', 'name'), 'msg': 'Field required', 'input': {'nme': 'x'}}
   ```
2. If `input` is `None`, nothing was found or a `return` is missing. Say so clearly:
   ```python
   if user is None:
       raise HTTPException(status_code=404, detail="User not found")
   ```
3. If a field is missing or has another name, correct what you return, or the model.
4. If a value may be empty, allow it in the model: `age: int | None = None`
5. If you return a list, the model must be a list too: `response_model=list[User]`

Don't remove the model or write `response_model=None` to stop the error. The model also
hides fields that aren't in it, for example the password of a user.

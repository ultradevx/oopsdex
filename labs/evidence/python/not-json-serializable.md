# Python can't turn this value into JSON

Tested on 2026-12-30 with Python 3.15.3.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
write app.py <<'E'
import json
from datetime import datetime

order = {"created": datetime(2025, 1, 31)}
print(json.dumps(order))
E
````

## 2. Run the app
````sh
"$PYTHON" app.py
````

It fails with the real error:
````text
Traceback (most recent call last):
  File "/app/app.py", line 5, in <module>
    print(json.dumps(order))
          ~~~~~~~~~~^^^^^^^
  File "/opt/hostedtoolcache/Python/3.15.3/x64/lib/python3.15/json/__init__.py", line 234, in dumps
    return _default_encoder.encode(obj)
           ~~~~~~~~~~~~~~~~~~~~~~~^^^^^
  File "/opt/hostedtoolcache/Python/3.15.3/x64/lib/python3.15/json/encoder.py", line 202, in encode
    chunks = self.iterencode(o, _one_shot=True)
  File "/opt/hostedtoolcache/Python/3.15.3/x64/lib/python3.15/json/encoder.py", line 263, in iterencode
    return _iterencode(o, 0)
  File "/opt/hostedtoolcache/Python/3.15.3/x64/lib/python3.15/json/encoder.py", line 182, in default
    raise TypeError(f'Object of type {o.__class__.__name__} '
                    f'is not JSON serializable')
TypeError: Object of type datetime is not JSON serializable
when serializing dict item 'created'
````

## 3. What Oopsdex says
````text
❌ Python can't turn this value into JSON
   TypeError: Object of type datetime is not JSON serializable
````

## 4. Step 1 of the fix

> 1. Turn this value into a simple one before `json.dumps`:
>    - `datetime` and `date`: `created.isoformat()`
>    - `set`: `sorted(tags)`, or `list(tags)`
>    - `int64` and `float32` from NumPy or pandas: `count.item()`
>    - `ndarray` from NumPy: `values.tolist()`
>    - `Decimal`: `str(price)`, so that no digit gets lost
>    - `bytes`: `data.decode("utf-8")`, if it is text

````sh
sed -i 's/datetime(2025, 1, 31)}/datetime(2025, 1, 31).isoformat()}/' app.py
````

Ran with Python 3.15.3.
The error is gone:
````text
{"created": "2025-01-31T00:00:00"}
````

## 5. Step 2 of the fix

> 2. If there are dates in many places, give `json.dumps` a function for them:
>    ```python
>    def to_json(value):
>        if isinstance(value, (date, datetime)):
>            return value.isoformat()
>        raise TypeError(f"{type(value).__name__} is not JSON serializable")
>
>    text = json.dumps(order, default=to_json)
>    ```

````sh
write app.py <<'E'
import json
from datetime import date, datetime

def to_json(value):
    if isinstance(value, (date, datetime)):
        return value.isoformat()
    raise TypeError(f"{type(value).__name__} is not JSON serializable")

order = {"created": datetime(2025, 1, 31)}
print(json.dumps(order, default=to_json))
E
````

Ran with Python 3.15.3.
The error is gone:
````text
{"created": "2025-01-31T00:00:00"}
````

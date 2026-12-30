# This Python module doesn't have the name that you import

Tested on 2026-12-30 with Python 3.15.3.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
write app.py <<'E'
from collections import Mapping

print(isinstance({}, Mapping))
E
````

## 2. Run the app
````sh
"$PYTHON" app.py
````

It fails with the real error:
````text
Traceback (most recent call last):
  File "/app/app.py", line 1, in <module>
    from collections import Mapping
ImportError: cannot import name 'Mapping' from 'collections' (/opt/hostedtoolcache/Python/3.15.3/x64/lib/python3.15/collections/__init__.py)
````

## 3. What Oopsdex says
````text
❌ This Python module doesn't have the name that you import
   ImportError: cannot import name 'Mapping' from 'collections' (/opt/hostedtoolcache/Python/3.15.3/x64/lib/python3.15/collections/__init__.py)
````

## 4. Step 3 of the fix

> 3. The name may be in another place now. Two common ones:
>    ```python
>    from collections.abc import Mapping  # not from collections, since Python 3.10
>    from markupsafe import Markup        # not from flask, since Flask 3
>    ```

````sh
# Since Python 3.10, Mapping is only in collections.abc.
sed -i 's/^from collections import/from collections.abc import/' app.py
````

Ran with Python 3.15.3.
The error is gone:
````text
True
````

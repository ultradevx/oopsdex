# This Python module doesn't have what you use from it

Tested on 2026-12-28 with Python 3.15.3.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
write app.py <<'E'
import time

start = time.clock()
print(start)
E
````

## 2. Run the app
````sh
"$PYTHON" app.py
````

It fails with the real error:
````text
Traceback (most recent call last):
  File "/app/app.py", line 3, in <module>
    start = time.clock()
            ^^^^^^^^^^
AttributeError: module 'time' has no attribute 'clock'
````

## 3. What Oopsdex says
````text
❌ This Python module doesn't have what you use from it
   AttributeError: module 'time' has no attribute 'clock'
````

## 4. Apply the fix
````sh
# Python 3.8 removed time.clock().
sed -i 's/time\.clock()/time.perf_counter()/' app.py
````

## 5. Run it again
The error is gone:
````text
160.130334002
````

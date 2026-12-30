# Python can't find a file or folder

Tested on 2026-12-30 with Python 3.15.3.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
write shop/app.py <<'E'
print(open("data.csv", encoding="utf-8").read())
E
write shop/data.csv <<'E'
name,price
E
# The script is run from the folder above its own.
echo 'import runpy; runpy.run_path("shop/app.py", run_name="__main__")' > app.py
````

## 2. Run the app
````sh
"$PYTHON" app.py
````

It fails with the real error:
````text
Traceback (most recent call last):
  File "/app/app.py", line 1, in <module>
    import runpy; runpy.run_path("shop/app.py", run_name="__main__")
                  ~~~~~~~~~~~~~~^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
  File "<frozen runpy>", line 292, in run_path
  File "<frozen runpy>", line 97, in _run_module_code
  File "<frozen runpy>", line 87, in _run_code
  File "shop/app.py", line 1, in <module>
    print(open("data.csv", encoding="utf-8").read())
          ~~~~^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
FileNotFoundError: [Errno 2] No such file or directory: 'data.csv'
````

## 3. What Oopsdex says
````text
❌ Python can't find a file or folder
   FileNotFoundError: [Errno 2] No such file or directory: 'data.csv'
````

## 4. Step 2 of the fix

> 2. Start the path at the folder of your script. Then it works from everywhere:
>    ```python
>    from pathlib import Path
>
>    file = Path(__file__).parent / "data.csv"
>    text = file.read_text(encoding="utf-8")
>    ```

````sh
write shop/app.py <<'E'
from pathlib import Path

file = Path(__file__).parent / "data.csv"
print(file.read_text(encoding="utf-8"))
E
````

Ran with Python 3.15.3.
The error is gone:
````text
name,price
````

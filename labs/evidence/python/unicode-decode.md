# Python couldn't read a file as UTF-8

Tested on 2026-12-30 with Python 3.15.3.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
write app.py <<'E'
with open("data.csv", encoding="utf-8") as f:
    print(f.read())
E
# "Café" saved as Windows-1252, like an old Excel file.
printf 'Caf\351\n' > data.csv
````

## 2. Run the app
````sh
"$PYTHON" app.py
````

It fails with the real error:
````text
Traceback (most recent call last):
  File "/app/app.py", line 2, in <module>
    print(f.read())
          ~~~~~~^^
  File "<frozen codecs>", line 325, in decode
UnicodeDecodeError: 'utf-8' codec can't decode byte 0xe9 in position 3: invalid continuation byte
````

## 3. What Oopsdex says
````text
❌ Python couldn't read a file as UTF-8
   UnicodeDecodeError: 'utf-8' codec can't decode byte 0xe9 in position 3: invalid continuation byte
````

## 4. Step 1 of the fix

> 1. Pass the file's real encoding when opening it:
>    ```python
>    with open("data.csv", encoding="cp1252") as f:
>        text = f.read()
>    ```

````sh
sed -i 's/encoding="utf-8"/encoding="cp1252"/' app.py
````

Ran with Python 3.15.3.
The error is gone:
````text
Café
````

## 5. Step 3 of the fix

> 3. Only if you cannot know the encoding and can accept lost characters, pass
>    `errors="replace"` (this silently replaces unreadable bytes with `�`).

````sh
sed -i 's/encoding="utf-8"/&, errors="replace"/' app.py
````

Ran with Python 3.15.3.
The error is gone:
````text
Caf�
````

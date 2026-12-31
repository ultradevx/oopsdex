# Python got something that isn't JSON

Tested on 2026-12-30 with Python 3.15.3.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
write app.py <<'E'
import json

with open("user.json", encoding="utf-8") as file:
    file.read()
    print(json.load(file))
E
echo '{"name": "Ana"}' > user.json
````

## 2. Run the app
````sh
"$PYTHON" app.py
````

It fails with the real error:
````text
Traceback (most recent call last):
  File "/app/app.py", line 5, in <module>
    print(json.load(file))
          ~~~~~~~~~^^^^^^
  File "/opt/hostedtoolcache/Python/3.15.3/x64/lib/python3.15/json/__init__.py", line 306, in load
    return loads(fp.read(),
        cls=cls, object_hook=object_hook,
        parse_float=parse_float, parse_int=parse_int,
        parse_constant=parse_constant, object_pairs_hook=object_pairs_hook,
        array_hook=array_hook, **kw)
  File "/opt/hostedtoolcache/Python/3.15.3/x64/lib/python3.15/json/__init__.py", line 371, in loads
    return _default_decoder.decode(s)
           ~~~~~~~~~~~~~~~~~~~~~~~^^^
  File "/opt/hostedtoolcache/Python/3.15.3/x64/lib/python3.15/json/decoder.py", line 358, in decode
    obj, end = self.raw_decode(s, idx=_w(s, 0).end())
               ~~~~~~~~~~~~~~~^^^^^^^^^^^^^^^^^^^^^^^
  File "/opt/hostedtoolcache/Python/3.15.3/x64/lib/python3.15/json/decoder.py", line 376, in raw_decode
    raise JSONDecodeError("Expecting value", s, err.value) from None
json.decoder.JSONDecodeError: Expecting value: line 1 column 1 (char 0)
````

## 3. What Oopsdex says
````text
❌ Python got something that isn't JSON
   JSONDecodeError: Expecting value: line 1 column 1 (char 0)
````

## 4. Step 4 of the fix

> 4. You can read a file only once. After `file.read()`, `json.load(file)` gets an empty
>    text. Use `json.loads(text)` with the text that you already have.

````sh
# A file can be read only once, so use the text that was already read.
sed -i 's/^    file.read()$/    text = file.read()/; s/json.load(file)/json.loads(text)/' app.py
````

Ran with Python 3.15.3.
The error is gone:
````text
{'name': 'Ana'}
````

# A Python variable is put into a system command

Tested on 2026-12-30 with Django 6.1.4, Python 3.13.18.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The unsafe code
````sh
route size size
write shop/views.py <<'E'
import subprocess
from django.http import HttpResponse

def size(request):
    file = request.GET['file']
    return HttpResponse(subprocess.check_output(f"wc -c {file}", shell=True))
E
````

## 2. Attack it
````sh
start_django
# Ask for: manage.py; cat mysite/settings.py
page '/size?file=manage.py;+cat+mysite/settings.py' >page.html
grep '^SECRET_KEY = .django-' page.html | sed 's/= .*/= (the secret key)/' || { grep '^subprocess' server.log | tail -1; return 1; }
````

The attack works:
````text
SECRET_KEY = (the secret key)
````

## 3. What Oopsdex finds
````text
shop/views.py:6
  return HttpResponse(subprocess.check_output(f"wc -c {file}", shell=True))
````

## 4. Step 1 of the fix

> 1. Pass the parts as a list, without `shell=True`. No shell reads them then:
>    `subprocess.run(["convert", path, "out.png"], check=True)`

````sh
sed -i 's/check_output(.*/check_output(["wc", "-c", file]))/' shop/views.py
````

Ran with Django 6.1.4, Python 3.13.18.
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
subprocess.CalledProcessError: Command '['wc', '-c', 'manage.py; cat mysite/settings.py']' returned non-zero exit status 1.
````

## 5. Step 2 of the fix

> 2. If you really need a shell, wrap every variable: `shlex.quote(path)`

````sh
sed -i -e 's/{file}/{shlex.quote(file)}/' -e '1i import shlex' shop/views.py
````

Ran with Django 6.1.4, Python 3.13.18.
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
subprocess.CalledProcessError: Command 'wc -c 'manage.py; cat mysite/settings.py'' returned non-zero exit status 1.
````

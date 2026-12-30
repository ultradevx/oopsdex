# Django's debug mode is switched on in the code

Tested on 2026-12-30 with Django 6.1.4, Python 3.13.18.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The unsafe code
````sh
# A new project already has DEBUG = True, so only add a page that fails.
write shop/views.py <<'E'
from django.http import HttpResponse

def home(request):
    return HttpResponse('Welcome')

def pay(request):
    url = 'https://internal-payments.example.com'  # only for developers
    raise Exception('The payment failed')
E
write mysite/urls.py <<'E'
from django.urls import path
from shop import views

urlpatterns = [path('', views.home), path('pay', views.pay)]
E
````

## 2. Attack it
````sh
start_django
# The error page shows our source code to every visitor.
page /pay >page.html
grep -o -m1 'internal-payments.example.com' page.html || { cat page.html; return 1; }
````

The attack works:
````text
internal-payments.example.com
````

## 3. What Oopsdex finds
````text
mysite/settings.py:26
  DEBUG = True
````

## 4. Steps 1 2 and 3 of the fix

> 1. Make "off" the default, and switch it on only on your own computer:
>    `DEBUG = os.environ.get("DJANGO_DEBUG") == "1"`
>    Add `import os` at the top of the file if it isn't there.

> 2. Set `ALLOWED_HOSTS` too. Django needs it when debug mode is off.

> 3. Before going online, run `python manage.py check --deploy`. It lists other
>    settings to change.

````sh
sed -i 's/^DEBUG = .*/DEBUG = os.environ.get("DJANGO_DEBUG") == "1"/' mysite/settings.py
sed -i 's/^from pathlib import Path/import os\n&/' mysite/settings.py
sed -i 's/^ALLOWED_HOSTS = .*/ALLOWED_HOSTS = ["127.0.0.1"]/' mysite/settings.py
# This fails while there is more to do before going online, like real email. It must list
# these settings.
{ .venv/bin/python manage.py check --deploy 2>&1 || true; } | shows SECURE_SSL_REDIRECT
````

Ran with Django 6.1.4, Python 3.13.18.
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
<!doctype html>
<html lang="en">
<head>
  <title>Server Error (500)</title>
</head>
<body>
  <h1>Server Error (500)</h1><p></p>
</body>
</html>
````

# A Python page prints a variable without escaping it (XSS)

Tested on 2026-12-30 with Django 6.1.4, Python 3.13.18.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The unsafe code
````sh
route search search
write shop/views.py <<'E'
from django.shortcuts import render

def search(request):
    return render(request, 'search.html', {'q': request.GET['q']})
E
mkdir shop/templates
echo '<p>You searched for: {{ q|safe }}</p>' > shop/templates/search.html
````

## 2. Attack it
````sh
start_django
page '/search?q=<script>steal()</script>' --globoff | shows '<script>steal()</script>'
````

The attack works:
````text
<p>You searched for: <script>steal()</script></p>
````

## 3. What Oopsdex finds
````text
shop/templates/search.html:1
  <p>You searched for: {{ q|safe }}</p>
````

## 4. Step 1 of the fix

> 1. In a template, remove `|safe`. The page then shows the text and never runs it.

````sh
echo '<p>You searched for: {{ q }}</p>' > shop/templates/search.html
````

Ran with Django 6.1.4, Python 3.13.18.
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
<p>You searched for: &lt;script&gt;steal()&lt;/script&gt;</p>
````

## 5. Step 3 of the fix

> 3. If the text must contain HTML, clean it with a library like `nh3` first.

````sh
# Bold text may stay, but no script.
.venv/bin/python -m pip install nh3
write shop/views.py <<'E'
import nh3
from django.shortcuts import render
from django.utils.safestring import mark_safe

def search(request):
    return render(request, 'search.html', {'q': mark_safe(nh3.clean(request.GET['q']))})
E
echo '<p>You searched for: {{ q }}</p>' > shop/templates/search.html
````

Ran with Django 6.1.4, Python 3.13.18, nh3 0.3.8.
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
<p>You searched for: </p>
````

entry=security/python/unescaped-output

unsafe() {
  route search search
  write shop/views.py <<'E'
  from django.shortcuts import render

  def search(request):
      return render(request, 'search.html', {'q': request.GET['q']})
E
  mkdir shop/templates
  echo '<p>You searched for: {{ q|safe }}</p>' > shop/templates/search.html
}

works() {
  start_django
  page '/search?q=shoes' | shows 'You searched for: shoes'
}

attack() {
  start_django
  page '/search?q=<script>steal()</script>' --globoff | shows '<script>steal()</script>'
}

safe_1() {
  echo '<p>You searched for: {{ q }}</p>' > shop/templates/search.html
}

safe_3() {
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
}

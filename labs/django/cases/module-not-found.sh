entry=python/module-not-found

cause() {
  route '' prices
  write shop/views.py <<'E'
  import yaml
  from django.http import JsonResponse

  def prices(request):
      return JsonResponse(yaml.safe_load('shoes: 50'))
E
}

try() {
  # Only the end of a long error, which names the module.
  .venv/bin/python manage.py check 2>&1 | tail -5
  # Another package could have a module with the same name, so open the page too.
  start_django
  page / | shows '"shoes": 50'
}

fix_2_3() {
  # The package has another name than the module.
  .venv/bin/python -m pip install PyYAML
}

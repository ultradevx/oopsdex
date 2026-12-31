entry=python/django/no-such-table

cause() {
  route '' orders
  write shop/models.py <<'E'
  from django.db import models

  class Order(models.Model):
      name = models.CharField(max_length=50)
E
  write shop/views.py <<'E'
  from django.http import HttpResponse
  from shop.models import Order

  def orders(request):
      return HttpResponse(f'Orders: {Order.objects.count()}')
E
}

try() {
  start_django
  # Django's error page is very long, so this prints only the error from the log.
  page / --fail-with-body -o page.html || { grep '^django' server.log | tail -1; return 1; }
  cat page.html
}

fix_1_2() {
  # An app without this folder. Django finds no changes then, until we name the app.
  rm -r shop/migrations
  .venv/bin/python manage.py makemigrations | shows 'No changes detected'
  .venv/bin/python manage.py makemigrations shop
  .venv/bin/python manage.py migrate
}

fix_1() {
  .venv/bin/python manage.py makemigrations
  .venv/bin/python manage.py migrate
}

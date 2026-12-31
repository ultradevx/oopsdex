# Oopsdex example: A Python variable is put directly into an SQL query
#
# Open this file in VS Code with the Oopsdex extension. The raw() line below
# is underlined. Move the mouse over it to read why: a name like
# "x' OR 1=1--" changes the query and returns every customer.

from django.http import JsonResponse

from shop.models import Customer


def search(request):
    name = request.GET["name"]
    found = Customer.objects.raw(f"SELECT * FROM shop_customer WHERE name = '{name}'")
    return JsonResponse({"customers": [customer.name for customer in found]})

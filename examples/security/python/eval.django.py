# Oopsdex example: Text is run as Python code (Django)
#
# Open this file in VS Code with the Oopsdex extension. The eval line
# below is underlined. Move the mouse over it to read why:
# a formula like "__import__('os').system('id')" runs any command on the server.

from django.http import JsonResponse
from django.views.decorators.http import require_GET


@require_GET
def calculate(request):
    formula = request.GET.get("formula", "0")
    result = eval(formula)
    return JsonResponse({"result": result})

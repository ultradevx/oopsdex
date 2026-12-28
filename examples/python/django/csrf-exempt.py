# Oopsdex example: A Django view accepts forms sent from other websites
#
# Open this file in VS Code with the Oopsdex extension. The @csrf_exempt line
# below is underlined. Move the mouse over it to read why: another website can
# make a logged-in visitor change their email without knowing it.

from django.contrib.auth.decorators import login_required
from django.http import JsonResponse
from django.views.decorators.csrf import csrf_exempt
from django.views.decorators.http import require_POST


@csrf_exempt
@login_required
@require_POST
def change_email(request):
    request.user.email = request.POST["email"]
    request.user.save()
    return JsonResponse({"saved": True})

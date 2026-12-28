# Oopsdex example: Django's debug mode is switched on in the code
#
# Open this file in VS Code with the Oopsdex extension. The DEBUG line below is
# underlined. Move the mouse over it to read why: on a live server, error pages
# show your code and settings to every visitor.

import os
from pathlib import Path

BASE_DIR = Path(__file__).resolve().parent.parent

SECRET_KEY = os.environ["DJANGO_SECRET_KEY"]

DEBUG = True

ALLOWED_HOSTS = ["shop.example.com"]

INSTALLED_APPS = [
    "django.contrib.auth",
    "django.contrib.contenttypes",
    "django.contrib.sessions",
    "shop",
]

ROOT_URLCONF = "shop.urls"

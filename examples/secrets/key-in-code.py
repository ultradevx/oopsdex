# Oopsdex example: A secret key is written in the code
#
# Open this file in VS Code with the Oopsdex extension. The SECRET_KEY line
# below is underlined. Move the mouse over it to read why.

from pathlib import Path

BASE_DIR = Path(__file__).resolve().parent.parent

SECRET_KEY = "django-insecure-3k9!x2m#p7q$w8e5r1t4y6u0"

ALLOWED_HOSTS = ["shop.example.org"]

INSTALLED_APPS = [
    "django.contrib.admin",
    "django.contrib.auth",
    "django.contrib.contenttypes",
    "django.contrib.sessions",
    "shop",
]

ROOT_URLCONF = "shop.urls"

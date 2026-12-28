# Oopsdex example: A Python page prints a variable without escaping it (XSS)
#
# Open this file in VS Code with the Oopsdex extension. The mark_safe line below
# is underlined. Move the mouse over it to read why: a comment with a <script>
# tag runs in the browser of everyone who reads it.

from django import template
from django.utils.safestring import mark_safe

register = template.Library()


@register.filter
def show_comment(comment):
    return mark_safe(comment.body)

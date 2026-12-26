---
title: Flask can't find this HTML template
match: 'jinja2\.exceptions\.TemplateNotFound: '
example: 'jinja2.exceptions.TemplateNotFound: index.html'
links:
  - https://flask.palletsprojects.com/en/stable/quickstart/#rendering-templates
  - https://flask.palletsprojects.com/en/stable/config/#EXPLAIN_TEMPLATE_LOADING
---

## Cause
Flask looks for the file in a folder called `templates`, next to the Python file that has
`Flask(__name__)`. The folder is somewhere else or has another name, or the file name is
different.

## Fix
1. Check the folder. It must be `templates`, with an `s` at the end:
   ```text
   app.py
   templates/
     index.html
   ```
2. Write the name without the folder: `render_template("index.html")`. For a file in
   `templates/blog/`, it's `render_template("blog/index.html")`.
3. Check the end of the name. Windows can hide it, and `index.html` is then really
   `index.html.txt`.
4. If it works on your computer but not on the server, compare upper and lower case. On
   Linux, `Index.html` and `index.html` are two files. Also check that it's in Git.
5. To see every place where Flask looks, add this line and load the page again:
   `app.config["EXPLAIN_TEMPLATE_LOADING"] = True`

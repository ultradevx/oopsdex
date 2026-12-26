---
title: Flask can't make an address for this name
match: 'Could not build url for endpoint '''
example:
  - 'werkzeug.routing.exceptions.BuildError: Could not build url for endpoint ''index''. Did you mean ''main.index'' instead?'
  - 'werkzeug.routing.exceptions.BuildError: Could not build url for endpoint ''post''. Did you forget to specify values [''id'']?'
links:
  - https://flask.palletsprojects.com/en/stable/quickstart/#url-building
  - https://flask.palletsprojects.com/en/stable/blueprints/#building-urls
---

## Cause
`url_for()` needs the name of the Python function, and not the address. No function has
this name, it belongs to a blueprint, or the address needs a value that is missing.

## Fix
1. Use the name of the function. For this page, it's `url_for("show_posts")` and not
   `url_for("/posts")`:
   ```python
   @app.route("/posts")
   def show_posts():
   ```
2. If the function is in a blueprint, write the name of the blueprint first:
   `url_for("main.index")`
   In the same blueprint, `url_for(".index")` is enough.
3. If the message says "Did you forget to specify values", give them by name:
   `url_for("post", id=5)`
4. See all names that exist. They are in the column "Endpoint": `flask routes`
5. If the blueprint isn't in this list, register it: `app.register_blueprint(bp)`

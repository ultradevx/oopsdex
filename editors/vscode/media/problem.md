# See a problem in your code

```python
@app.route("/calc")
def calc():
    return str(eval(request.args["formula"]))  ⚠ Text is run as Python code
```

- The line gets a wavy underline, and a short message at its end.
- Move the mouse over it to see the **risk** and the **fix**.
- Press `Ctrl+.` (`Cmd+.` on a Mac) for the quick fixes: **Fix it** when the fix is
  certain, **Show the full fix**, or mark the line as fine with `oopsdex:ignore`.
- The status bar shows how many problems the project has. Click it to see them.

The project is checked when you open it, after each save, and when its files change outside of
VS Code.

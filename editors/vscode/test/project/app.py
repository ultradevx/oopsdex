from flask import request

# The test of the extension expects a problem in line 4.
result = eval(request.args["formula"])

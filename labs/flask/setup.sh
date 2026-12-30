# The newest Flask, with PyYAML, and Gunicorn as the production server.
export PIP_DISABLE_PIP_VERSION_CHECK=1
unset FLASK_DEBUG WERKZEUG_DEBUG_PIN # settings of this computer that would change the results

setup() {
  python3 -m venv .venv
  .venv/bin/python -m pip install Flask PyYAML gunicorn
}

versions() {
  local package
  for package in Flask PyYAML gunicorn; do
    # Only one fix starts the app with Gunicorn.
    if [ "$package" = gunicorn ] && ! grep -qs gunicorn start.sh; then continue; fi
    echo "$package $(.venv/bin/python -c 'import sys, importlib.metadata as m; print(m.version(sys.argv[1]))' "$package")"
  done
  .venv/bin/python --version
  # Only the fix of one case installs this.
  .venv/bin/python -c 'import importlib.metadata as m; print("simpleeval", m.version("simpleeval"))' 2>/dev/null || true
}

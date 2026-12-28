# The errors of Python itself, with the newest Python on this computer. A case is one
# small script, so there is nothing to install.

# Settings of this computer could change the results.
unset "${!PYTHON@}"
# Windows calls the program "python", most other systems "python3".
PYTHON=$(command -v python3 || command -v python)
export PYTHONDONTWRITEBYTECODE=1 PYTHONUTF8=1

setup() {
  "$PYTHON" -c 'import sys; sys.exit(sys.version_info < (3, 11))'
}

versions() {
  "$PYTHON" --version
}

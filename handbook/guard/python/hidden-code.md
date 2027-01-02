---
title: It runs hidden code
match:
  - '\b(exec|eval)\s*\(.*\b(b64decode|b32decode|b16decode|b85decode|a85decode|decodebytes|decompress|unhexlify|fromhex)\s*\('
  - '\b(exec|eval)\s*\(.*\b(marshal|pickle)\.loads\s*\('
  - '\b(exec|eval)\s*\(.*\bcodecs\.decode\s*\(.*rot.?13'
  - '\b(exec|eval)\s*\(\s*b?[''"](\\x[0-9a-f]{2}){8}'
unsafe:
  - 'import os, sys, subprocess; subprocess.Popen([sys.executable, "-c", "import base64; exec(base64.b64decode(''cHJpbnQoMSk=''))"])'
  - 'import zlib, base64; exec(zlib.decompress(base64.b64decode(''eJwrKMrMK9EwNNIEAAryAlU='')))'
  - 'import marshal; exec(marshal.loads(open(''/tmp/x.bin'', ''rb'').read()))'
  - 'import codecs; exec(codecs.decode(''cevag(1)'', ''rot13''))'
  - 'import sys; exec(''\x70\x72\x69\x6e\x74\x28\x31\x29'')'
safe:
  - 'import sys; exec(''import os\n\nif os.getenv("COVERAGE_PROCESS_START") or os.getenv("COVERAGE_PROCESS_CONFIG"):\n try:\n  import coverage\n except:\n  pass\n else:\n  coverage.process_startup(slug="pth")'')'
  - 'import os, sys;exec(''if \''COV_CORE_SOURCE\'' in os.environ:\n try:\n  from pytest_cov.embed import init\n  init()\n except Exception as exc:\n  sys.stderr.write(\n   "pytest-cov: Failed to setup subprocess coverage. "\n   "Environ: {0!r} "\n   "Exception: {1!r}\\n".format(\n    dict((k, v) for k, v in os.environ.items() if k.startswith(\''COV_CORE\'')),\n    exc\n   )\n  )\n'')'
  - 'import os; var = ''SETUPTOOLS_USE_DISTUTILS''; enabled = os.environ.get(var, ''local'') == ''local''; enabled and __import__(''_distutils_hack'').add_shim();'
  - 'import __editable___shop_1_0_0_finder; __editable___shop_1_0_0_finder.install()'
  - 'import sys, types, os;has_mfs = sys.version_info > (3, 5);p = os.path.join(sys._getframe(1).f_locals[''sitedir''], *(''google'',));importlib = has_mfs and __import__(''importlib.util'');has_mfs and __import__(''importlib.machinery'');m = has_mfs and sys.modules.setdefault(''google'', importlib.util.module_from_spec(importlib.machinery.PathFinder.find_spec(''google'', [os.path.dirname(p)])));m = m or sys.modules.setdefault(''google'', types.ModuleType(''google''));mp = (m or []) and m.__dict__.setdefault(''__path__'',[]);(p not in mp) and mp.append(p)'
links:
  - https://attack.mitre.org/techniques/T1546/018/
  - https://docs.python.org/3/library/site.html
---

## Why it is suspicious
Python runs this code at each start, also when nobody imports the package. It is written so that nobody
can see what it does. A good package has no reason for that: its code is open anyway.

## What to do
1. Don't start Python in this environment until you know where the file came from: each start runs it.
   Look at the package on PyPI, or ask its makers.
2. If you don't trust it, delete the whole environment, the folder with `pyvenv.cfg`, and make a new one
   without this package.
3. If Python already ran there, change the keys that this computer has: PyPI, GitHub, SSH, your cloud
   and the ones in `.env`.

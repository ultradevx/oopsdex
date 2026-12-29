---
title: Python loads YAML in a way that can run code
files: '*.py'
match:
  - 'yaml\.load(_all)?\(.*[\s=,.]C?(Unsafe)?Loader\s*[,)]'
  - 'yaml\.unsafe_load(_all)?\('
unsafe:
  - 'config = yaml.load(file, Loader=yaml.Loader)'
  - 'config = yaml.load(file, Loader=yaml.UnsafeLoader)'
  - 'config = yaml.load(file, Loader)'
  - 'for item in yaml.load_all(file, Loader=yaml.CLoader):'
  - 'for item in yaml.load_all(file, Loader=CLoader):'
  - 'config = yaml.unsafe_load(file)'
safe:
  - 'config = yaml.safe_load(file)'
  - 'config = yaml.load(file, Loader=yaml.SafeLoader)'
  - 'config = yaml.load(file, Loader=CSafeLoader)'
  - 'from yaml import Loader'
fix:
  - title: Load only plain data
    replace: '(\bLoader\s*=\s*yaml\.C?)(Unsafe)?Loader\b'
    with: '${1}SafeLoader'
    fixed:
      - unsafe: 'config = yaml.load(file, Loader=yaml.Loader)'
        fixed: 'config = yaml.load(file, Loader=yaml.SafeLoader)'
      - unsafe: 'config = yaml.load(file, Loader=yaml.UnsafeLoader)'
        fixed: 'config = yaml.load(file, Loader=yaml.SafeLoader)'
      - unsafe: 'for item in yaml.load_all(file, Loader=yaml.CLoader):'
        fixed: 'for item in yaml.load_all(file, Loader=yaml.CSafeLoader):'
  - title: Use the safe function
    replace: '\byaml\.unsafe_load(_all)?\('
    with: 'yaml.safe_load${1}('
    fixed:
      - unsafe: 'config = yaml.unsafe_load(file)'
        fixed: 'config = yaml.safe_load(file)'
links: https://pyyaml.org/wiki/PyYAMLDocumentation
---

## Risk
YAML can contain tags that create Python objects and call functions. If an
attacker can change the file or the text, they can run their own commands on your
server as soon as it is loaded.

## Fix
1. Use `safe_load`. It only creates simple values like text, numbers, lists and
   dictionaries: `config = yaml.safe_load(file)`
2. For several documents in one file, use `yaml.safe_load_all(file)`
3. If you need your own tags, add them to the safe loader:
   `yaml.add_constructor("!name", function, Loader=yaml.SafeLoader)`

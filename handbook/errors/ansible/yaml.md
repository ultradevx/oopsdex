---
title: Ansible can't read your YAML file
match:
  - 'Syntax Error while loading YAML'
  - '\[ERROR\]: YAML parsing failed: '
example:
  - 'ERROR! Syntax Error while loading YAML.'
  - '[ERROR]: YAML parsing failed: Tabs are usually invalid in YAML.'
links:
  - https://docs.ansible.com/ansible/latest/reference_appendices/YAMLSyntax.html
  - https://docs.ansible.com/ansible/latest/playbook_guide/playbooks_variables.html
---

## Cause
There is a mistake in how the file is written. The message shows the file, the line and
the place with `^`. Often the mistake is one line above.

## Fix
1. If a value starts with `{{`, put quotes around all of it:
   `msg: "{{ name }}"`
2. If there is a `: ` inside of a text, this text needs quotes too:
   `name: "Step 1: install"`
3. YAML doesn't allow tabs. Use spaces, and let your editor do this for `.yml` files.
4. Things that belong together start at the same place:
   ```yaml
   tasks:
     - name: Say hello
       ansible.builtin.debug:
         msg: Hello
   ```
5. After each `:` comes a space. `name:web` is wrong.
6. Check the file without running it:
   `ansible-playbook site.yml --syntax-check`
   The tool `ansible-lint` finds more.

If the file is encrypted with Ansible Vault, don't edit it by hand. Use
`ansible-vault edit secrets.yml`

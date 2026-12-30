---
title: Ansible can't get into this computer
match: 'UNREACHABLE! => \{'
example:
  - 'web1 | UNREACHABLE! => {"changed": false, "msg": "Failed to connect to the host via ssh'
  - 'fatal: [web1]: UNREACHABLE! => {"changed": false, "msg": "Task failed: Failed to connect to the host via ssh: ssh: connect to host 127.0.0.1 port 2999: Connection refused"'
links:
  - https://docs.ansible.com/ansible/latest/inventory_guide/connection_details.html
  - https://docs.ansible.com/ansible/latest/inventory_guide/intro_inventory.html
---

## Cause
Ansible works over SSH, and the connection to the computer in the message failed. None of
your tasks ran there.

## Fix
1. Try it without Ansible: `ssh user@address`
   If this fails too, it isn't about Ansible. Read the end of the message:
   - `Permission denied`: the user or the key is wrong.
   - `Connection refused`: no SSH server is running there, or it has another port.
   - `Connection timed out`: the computer is off, or a firewall is in between.
   - `Could not resolve hostname`: the name is wrong.
2. If `ssh` works, Ansible uses other values. Write them into the inventory:
   ```ini
   web1 ansible_host=203.0.113.5 ansible_user=ubuntu ansible_port=22
   ```
   The key goes into `ansible_ssh_private_key_file`.
3. If it says `Host key verification failed`, connect once with `ssh`, compare the
   fingerprint, and answer `yes`. If the key changed and you don't know why, ask first.
4. For your own computer, no SSH is needed: `localhost ansible_connection=local`
5. Test it: `ansible all -i inventory.ini -m ping`
   For more details, add `-vvv`.

Don't set `host_key_checking = False` for real servers. You then don't notice if somebody
else answers.

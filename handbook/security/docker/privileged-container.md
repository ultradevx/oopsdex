---
title: A Docker container has full control over its computer
files:
  - '*compose*.yml'
  - '*compose*.yaml'
yaml: 'services.*.privileged: ^(?i:true|yes|on)$'
unsafe: |
  services:
    app:
      image: shop
      privileged: true
safe: |
  services:
    app:
      image: shop
      cap_add: [NET_ADMIN]
links: https://docs.docker.com/engine/containers/run/#runtime-privilege-and-linux-capabilities
---

## Risk
A privileged container can do what the administrator of the computer can do. If an
attacker gets into the app, they can leave the container, and read and change
everything on the computer, also the other containers.

## Fix
1. Remove `privileged: true`. Most apps don't need it.
2. If something doesn't work then, give the container only the one right or the one
   device that it needs:
   ```yaml
   services:
     app:
       cap_add: [NET_ADMIN]
       devices: ["/dev/ttyUSB0:/dev/ttyUSB0"]
   ```

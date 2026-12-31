---
title: A container can control Docker, and so the whole computer
files:
  - '*compose*.yml'
  - '*compose*.yaml'
yaml:
  - 'services.*.volumes[]: ^(/var)?/run/docker\.sock(:|$)'
  - 'services.*.volumes[].source: ^(/var)?/run/docker\.sock$'
unsafe:
  - |
    services:
      app:
        image: shop
        volumes:
          - /var/run/docker.sock:/var/run/docker.sock
  - |
    services:
      app:
        image: shop
        volumes:
          - type: bind
            source: /var/run/docker.sock
            target: /var/run/docker.sock
safe: |
  services:
    app:
      image: shop
      volumes:
        - ./data:/data
links: https://docs.docker.com/engine/security/#docker-daemon-attack-surface
---

## Risk
The file `/var/run/docker.sock` is the remote control of Docker. A container that has it
can start other containers, also one that reads and changes all files of the computer.
`:ro` at the end doesn't help, because the commands still get through.

## Fix
1. Remove the line if the app doesn't need to control Docker.
2. If a tool such as Portainer or Traefik needs it, don't let visitors reach that tool,
   or put a proxy in front that only allows the requests it needs.
3. If you decided that it has to stay, write `oopsdex:ignore` and the reason next to
   the line.

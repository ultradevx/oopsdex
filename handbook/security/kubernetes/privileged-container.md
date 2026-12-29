---
title: A Kubernetes container has full control over its computer
files:
  - '*.yml'
  - '*.yaml'
yaml:
  - '**.containers[].securityContext.privileged: ^(?i:true|yes|on)$'
  - '**.initContainers[].securityContext.privileged: ^(?i:true|yes|on)$'
unsafe:
  - |
    kind: Pod
    spec:
      containers:
        - name: shop
          securityContext:
            privileged: true
  - |
    kind: Deployment
    spec:
      template:
        spec:
          initContainers:
            - name: setup
              securityContext: { privileged: true }
safe:
  - |
    kind: Pod
    spec:
      containers:
        - name: shop
          securityContext:
            privileged: false
  - |
    kind: PodSecurityPolicy
    spec:
      privileged: true
links: https://kubernetes.io/docs/concepts/security/pod-security-standards/
---

## Risk
A privileged container can do what the administrator of its computer can do. If an
attacker gets into the app, they can leave the container, and read the passwords and
the data of every other app on that computer.

## Fix
1. Remove `privileged: true`. Most apps don't need it.
2. If something doesn't work then, give the container only the one right that it needs:
   ```yaml
   securityContext:
     allowPrivilegeEscalation: false
     capabilities:
       drop: [ALL]
       add: [NET_BIND_SERVICE] # ports below 1024
   ```
3. Let the cluster refuse such containers, with a label on the namespace:
   `pod-security.kubernetes.io/enforce: baseline`

Some programs of the cluster itself, like for the network or for disks, do need it.
Then keep them in their own namespace.

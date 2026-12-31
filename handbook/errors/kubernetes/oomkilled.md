---
title: Kubernetes killed the container for using too much memory
match:
  - 'Reason:\s+OOMKilled'
  - '\s\d+/\d+\s+OOMKilled\s'
example:
  - '    Reason:       OOMKilled'
  - 'shop-7d4b9c6f5-abcde    0/1     OOMKilled          3 (25s ago)   2m'
links: https://kubernetes.io/docs/concepts/configuration/manage-resources-containers/
---

## Cause
The container exceeded its `resources.limits.memory` limit, or the node ran out of
memory, so the Linux kernel killed the process (exit code `137`).

## Fix
1. Confirm the reason and check the current memory limit: `kubectl describe pod <pod>`
2. Raise `resources.limits.memory` (and `resources.requests.memory`) in your pod or
   deployment spec if the workload genuinely needs more RAM:
   ```yaml
   resources:
     requests:
       memory: "256Mi"
     limits:
       memory: "512Mi"
   ```
3. If memory grows steadily until it crashes, check the app for a memory leak or set
   a runtime heap cap (such as `NODE_OPTIONS=--max-old-space-size=384` or `-Xmx384m`)
   below the container limit.

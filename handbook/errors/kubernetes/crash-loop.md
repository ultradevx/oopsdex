---
title: Kubernetes container keeps crashing and restarting
match: 'CrashLoopBackOff'
example: 'shop-7d4b9c6f5-abcde   0/1   CrashLoopBackOff   5 (30s ago)   3m'
links: https://kubernetes.io/docs/tasks/debug/debug-application/debug-running-pod/
---

## Cause
The container starts, exits with an error, and Kubernetes restarts it again.
After repeated failures, Kubernetes waits longer before each retry (back-off).
Common causes are a missing env var or config, a bad start command, a failing
health check, or running out of memory (exit code `137`).

## Fix
1. Read the logs of the failed run: `kubectl logs <pod> --previous`
   If the pod just restarted, try `kubectl logs <pod>` instead.
2. Check the exit code and events: `kubectl describe pod <pod>`
   Look at `Last State`, `Exit Code`, and the `Events` section at the bottom.
3. Fix the root cause (for example, add the missing env var, secret, or config
   file, or fix the container `command`/`args`) and redeploy the pod or
   deployment.
4. For exit code `137` (OOMKilled), raise the memory limit under
   `resources.limits.memory` or lower the app's memory use.
5. For liveness probe failures, check why the endpoint fails instead of only
   raising `initialDelaySeconds`, or you may hide a real startup hang.

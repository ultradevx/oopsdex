---
title: Kubernetes cannot pull the container image
match: 'ImagePullBackOff|ErrImagePull'
example: 'shop-7d4b9c6f5-abcde   0/1   ImagePullBackOff   0   2m'
links: https://kubernetes.io/docs/concepts/containers/images/
---

## Cause
Kubernetes failed to download the container image for the pod. Common causes are a
typo in the image name or tag, missing registry credentials for a private image, or a
local-only image that was never loaded into the cluster node.

## Fix
1. Inspect the pod events to see the exact pull error: `kubectl describe pod <pod>`
2. Check the `image:` name and tag in your manifest, and confirm the tag exists in the
   registry.
3. A private image needs a secret with your login, in the same namespace as the pod:
   ```sh
   kubectl create secret docker-registry regcred --docker-server=<registry> \
     --docker-username=<name> --docker-password=<token>
   ```
   Then write `regcred` under `imagePullSecrets` in the pod.
4. For a local image in minikube or kind, load it into the cluster and set
   `imagePullPolicy: IfNotPresent` or `Never`: `minikube image load <image>:<tag>` or
   `kind load docker-image <image>:<tag>`

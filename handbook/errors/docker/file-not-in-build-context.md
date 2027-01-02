---
title: Docker can't find a file during COPY or ADD
match: 'failed to calculate checksum of ref .*: "[^"]+": not found'
example: 'ERROR: failed to build: failed to solve: failed to compute cache key: failed to calculate checksum of ref 4tw3hhe3d57y9e2c44uddkgvx: "/package.json": not found'
links: https://docs.docker.com/build/concepts/context/
---

## Cause
`COPY` and `ADD` only see files inside the Docker build context (the `.` at the end of
`docker build .`, or `build:` in `compose.yaml`). The file is missing from that folder,
outside it, or excluded by `.dockerignore`.

## Fix
1. Check that the file exists and its path matches what you wrote in the `Dockerfile`.
2. If the `Dockerfile` is in a subfolder, run `docker build` from the project root and
   point to it: `docker build -f docker/Dockerfile .`
3. Check `.dockerignore` and remove any rule that hides the file or its folder.

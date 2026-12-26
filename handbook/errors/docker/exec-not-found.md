---
title: The container can't find the program it should start
match:
  - 'container process.*executable file not found in \$PATH'
  - 'executable file not found in \$PATH: unknown'
example:
  - 'unable to start container process: error during container init: exec: "python": executable file not found in $PATH'
  - 'OCI runtime exec failed: exec failed: unable to start container process: exec: "bash": executable file not found in $PATH: unknown'
links:
  - https://docs.docker.com/reference/dockerfile/#cmd
  - https://docs.docker.com/reference/cli/docker/container/exec/
---

## Cause
Docker looked in the image for the program in quotes after `exec:`, and it isn't there.
Being installed on your computer doesn't help. Often the image is a small one without
that program, or the program has another name. If the quotes contain a whole command, like
`"npm start"`, Docker took all of it as the name of one program.

## Fix
1. If it is `bash`, use `sh`. Small images like Alpine often have only that:
   `docker exec -it <container> sh`
2. If the quotes contain a space, separate the words. In the Dockerfile, write
   `CMD ["npm", "start"]`, not `CMD ["npm start"]`. After `docker exec <container>`, write
   `ls -l` without quotes.
3. If they contain an option, like `"-it"`, it is in the wrong place. Options go before
   the name of the image: `docker run -it <image> sh`
4. Check if the image has the program, and try other names too, like `python3`:
   `docker run --rm --entrypoint sh <image> -c 'command -v python3'`. If this shows
   a path, use that name.
5. If no name shows a path, start from an image that has the program, like
   `python:3-alpine`, or install it in the Dockerfile. On Alpine:
   `RUN apk add --no-cache python3`. Then build the image again.

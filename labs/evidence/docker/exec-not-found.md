# The container can't find the program it should start

Tested on 2026-12-29 with Docker 29.4.2, Alpine Linux 3.25.1.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
write Dockerfile <<'E'
FROM alpine
CMD ["echo Welcome"]
E
````

## 2. Run the app
````sh
docker run --rm "$(docker build --quiet .)"
````

It fails with the real error:
````text
docker: Error response from daemon: failed to create task for container: failed to create shim task: OCI runtime create failed: runc create failed: unable to start container process: error during container init: exec: "e
Run 'docker run --help' for more information
````

## 3. What Oopsdex says
````text
❌ The container can't find the program it should start
   container process: error during container init: exec: "echo Welcome": executable file not found in $PATH
````

## 4. Apply the fix
````sh
# Docker looks for one program with the name "echo Welcome".
sed -i 's/"echo Welcome"/"echo", "Welcome"/' Dockerfile
````

## 5. Run it again
The error is gone:
````text
Welcome
````

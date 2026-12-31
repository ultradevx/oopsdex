# Docker isn't running, or you may not use it

Tested on 2026-12-30 with Docker 29.4.2.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
# Left over from a program that isn't installed anymore.
echo "export DOCKER_HOST=unix://$HOME/.old-docker/docker.sock" > profile.sh
````

## 2. Run the app
````sh
source profile.sh
docker run --rm alpine echo Welcome
````

It fails with the real error:
````text
failed to connect to the docker API at unix://~/.old-docker/docker.sock; check if the path is correct and if the daemon is running: dial unix ~/.old-docker/docker.sock: connect: no such file or directory
````

## 3. What Oopsdex says
````text
❌ Docker isn't running, or you may not use it
   failed to connect to the docker API at unix://~/.old-docker/docker.sock; check if the path is correct and if the daemon is running: dial unix ~/.old-docker/dock…
````

## 4. Step 2 of the fix

> 2. If it is running, check that the command looks in the right place:
>    `docker context ls`. The `DOCKER_HOST` variable overrides it.

````sh
source profile.sh
docker context ls # it says that DOCKER_HOST is set
sed -i '/DOCKER_HOST/d' profile.sh
````

Ran with Docker 29.4.2.
The error is gone:
````text
Welcome
````

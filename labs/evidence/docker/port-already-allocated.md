# Another container or program already uses this port

Tested on 2026-12-29 with Docker 29.4.2, Alpine Linux 3.25.1.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
# An older project still runs. The container ends with this command, at the latest after the case.
setsid docker run --rm --init -p $PORT:80 alpine sleep 600 >old.log 2>&1 &
echo $! >../old.pid
until [ -n "$(docker ps --quiet --filter publish=$PORT)" ]; do sleep 0.2; done
````

## 2. Run the app
````sh
docker run --rm -p $PORT:80 alpine echo "The new project runs"
````

It fails with the real error:
````text
docker: Error response from daemon: failed to set up container networking: driver failed programming external connectivity on endpoint heuristic_curran (dc06bf1ac286d21549c577c93a40d874b5290d01ac7512a8f40f9eeb9b8e6dbf): 
Run 'docker run --help' for more information
````

## 3. What Oopsdex says
````text
❌ Another container or program already uses this port
   port is already allocated
````

## 4. Apply the fix
````sh
docker ps --filter publish=$PORT
docker stop "$(docker ps --quiet --filter publish=$PORT)"
````

## 5. Run it again
The error is gone:
````text
The new project runs
````

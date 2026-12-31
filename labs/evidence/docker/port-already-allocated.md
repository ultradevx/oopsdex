# Another container or program already uses this port

Tested on 2026-12-30 with Docker 29.4.2.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
# An older project still runs. The container ends with this command, at the latest after the case.
setsid docker run --rm --init -p $PORT:80 alpine sleep 600 >old.log 2>&1 &
echo $! >../old.pid
for _ in $(seq 150); do # half a minute, if the container can't start
  [ -n "$(docker ps --quiet --filter publish=$PORT)" ] && break
  sleep 0.2
done
echo "docker run --rm -p $PORT:80 alpine echo 'The new project runs'" >start.sh
````

## 2. Run the app
````sh
bash start.sh
````

It fails with the real error:
````text
docker: Error response from daemon: failed to set up container networking: driver failed programming external connectivity on endpoint magical_hawking (703f8f710c0bc8e83b471cc6dc2ce7f3462e2b5e6a2934e1a3aec548ebe9baf4): B
Run 'docker run --help' for more information
````

## 3. What Oopsdex says
````text
❌ Another container or program already uses this port
   port is already allocated
````

## 4. Steps 1 and 2 of the fix

> 1. See which container has the port: `docker ps --filter publish=3306`

> 2. If you don't need it, stop it: `docker stop <name>`. If Docker Compose started it, run
>    `docker compose down` in the folder of that project. Don't add `-v`, because that also
>    deletes the data in the volumes.

````sh
docker ps --filter publish=$PORT
docker stop "$(docker ps --quiet --filter publish=$PORT)"
````

Ran with Docker 29.4.2.
The error is gone:
````text
The new project runs
````

## 5. Step 3 of the fix

> 3. If you need both, change only the first number: `-p 3307:3306`, or `"3307:3306"` under
>    `ports:` in the Compose file. On your computer, the address is now `localhost:3307`.
>    Other containers still use `3306`.

````sh
sed -i "s/-p $PORT:80/-p $((PORT + 1)):80/" start.sh
````

Ran with Docker 29.4.2.
The error is gone:
````text
The new project runs
````

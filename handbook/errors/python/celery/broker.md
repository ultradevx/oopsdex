---
title: Celery can't connect to its broker
match: 'consumer: Cannot connect to \w+://'
example:
  - 'consumer: Cannot connect to amqp://guest:**@127.0.0.1:5672//: [Errno 111] Connection refused.'
  - 'consumer: Cannot connect to redis://localhost:6379/0: Error 111 connecting to localhost:6379. Connection refused..'
links:
  - https://docs.celeryq.dev/en/stable/getting-started/backends-and-brokers/index.html
  - https://docs.celeryq.dev/en/stable/django/first-steps-with-django.html
---

## Cause
Celery gets its tasks from another program, the broker. This is mostly Redis or RabbitMQ.
Nothing answers at the address in the message.

## Fix
1. Look at the address. If it says `amqp://guest` and you use Redis, Celery didn't read
   your settings. This is the address that it takes when it has none.
   - Without Django, give it the address:
     `app = Celery("shop", broker="redis://localhost:6379/0")`
   - With Django, `CELERY_BROKER_URL` must be in `settings.py`, and this line in
     `celery.py`:
     `app.config_from_object("django.conf:settings", namespace="CELERY")`
   - Start it with the right project: `celery -A shop worker`
2. If the address is right, start the broker: `sudo systemctl start redis-server` or
   `sudo systemctl start rabbitmq-server`
   For Redis, `redis-cli ping` must answer `PONG`.
3. In Docker, `localhost` is the container itself. Use the name of the service, like
   `redis://redis:6379/0`

Celery tries again by itself. When the broker is there, it goes on without a restart.

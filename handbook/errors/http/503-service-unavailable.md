---
title: The server cannot answer right now (503)
match:
  - 'responded with a status of 503 \('
  - 'Request failed with status code 503'
example:
  - 'Failed to load resource: the server responded with a status of 503 (Service Unavailable)'
  - 'AxiosError: Request failed with status code 503'
links:
  - https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Status/503
  - https://laravel.com/docs/configuration
---

## Cause
The server is there but does not take requests now. It is overloaded, still starting,
or in maintenance.

## Fix
1. Wait a little and try again. The `Retry-After` header of the answer can say how long.
2. If it is your server, check that the app has started and read its log.
3. In Laravel, `php artisan down` turns on maintenance. `php artisan up` ends it.
4. If it happens when many people use it, the server needs more room or less work.

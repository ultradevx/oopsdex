---
title: The address of a database contains its password
files: '*'
match: '\b(?:postgres(?:ql)?|mysql|mariadb|mongodb(?:\+srv)?|rediss?|amqps?)(?:\+\w+)?://[^\s:/@"'']*:([^\s@"''/${<%*\[]{3,})@'
except:
  - '@(?:localhost|127\.0\.0\.1|0\.0\.0\.0|host|hostname|server|db|database|postgres|mysql|mariadb|mongo|mongodb|redis|rabbitmq|host\.docker\.internal)(?:-[\w-]+)?\.?(?:[^\w.-]|$)'
  - '(?i)://[^\s:/@"'']*:(?:password|pass|pwd|secret|user|your[\w-]*)@|://[^\s/"''@]*(?:example[^\s/"''@]*@|@[^\s/"''@]*example)'
unsafe:
  - 'mongoose.connect("mongodb+srv://ana:Winter2024@cluster0.ab1cd.mongodb.net/shop");'
  - 'DATABASE_URL=postgresql://shop:Winter2024@10.0.0.5:5432/shop'
  - 'postgresql://postgres:Winter2024@db.abcdefghijklmnop.supabase.co:5432/postgres'
  - 'redis://default:Winter2024@redis-12345.c1.us-east-1-2.ec2.cloud.redislabs.com:12345'
  - 'mysql://shop:Winter2024@mysql.shop-company.net/shop # see https://docs.example.com'
safe:
  - 'DATABASE_URL=postgresql://app:app@localhost:5432/app'
  - 'DATABASE_URL="mysql://USER:PASSWORD@HOST:3306/DATABASE"'
  - 'const url = `postgres://${user}:${password}@${host}/shop`;'
  - 'mongoose.connect(process.env.DATABASE_URL);'
  - 'DATABASE_URL=postgresql://app:Winter2024@db:5432/app'
  - 'REDIS_URL=redis://default:Winter2024@redis'
  - 'REDIS_URL=redis://default:Winter2024@redis-master:6379'
  - 'postgresql://app:Winter2024@db.example.com:5432/app'
links: https://cheatsheetseries.owasp.org/cheatsheets/Database_Security_Cheat_Sheet.html
---

## Risk
The address has everything that is needed: the server, the user and the password. Whoever
sees the code can read, change or delete all data, if the server is reachable.

## Fix
1. Change the password of the database user. Removing it from the code isn't enough,
   because Git still has it.
2. Write the address into a setting like `DATABASE_URL` on the server, and read it from
   there: `process.env.DATABASE_URL`
3. Let the database accept only connections from your own servers.

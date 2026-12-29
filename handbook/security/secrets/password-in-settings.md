---
title: A password or key is written in a settings file
files:
  - '*.yml'
  - '*.yaml'
  - '*.properties'
match: '^\s*(?:-\s+)?[\w.-]*(?:[Pp]ass(?:word|wd)?|PASS(?:WORD|WD)|_PASS|[Ss]ecret[_-]?[Kk]ey|SECRET(?:_KEY)?|[Cc]lient[_-]?[Ss]ecret|CLIENT_SECRET|[Aa]pi[_-]?[Kk]ey|API_?KEY|[Aa]ccess[_-]?[Tt]oken|ACCESS_TOKEN)\s*[:=]\s*([^\s"''$<{%#/&*!|>\[(@\\][^\s#$]{2,}(?:[A-Za-z!-,.@^][0-9]|[0-9][A-Za-z!-,.@^])[^\s#$]*|[^\s"''$<{%#/&*!|>\[(@\\](?:[A-Za-z!.@^][0-9]|[0-9][A-Za-z!.@^])[^\s#$]{2,}|[^\s"''$<{%#/&*!|>\[(@\\][^\s#$](?:[A-Za-z!.@^][0-9]|[0-9][A-Za-z!.@^])[^\s#$]+)\s*(?:#.*)?$'
except:
  - '(?i)^[^:=]*[:=]\s*\S*(?:example|change_?me|your[_-]?(?:pass|secret|key|token)|x{6}|\benc\()'
  - '(?i)^[^:=]*[:=]\s*(?:test|[a-z]+://|classpath:|file:|env:|vault:|\d+(?:\.\d+)+(?:\s|$)|\d+(?:ms|s|m|h|d)(?:\s|$))'
  - '^[^:=]*[:=]\s*(?:[sr]k_(?:live|test)_|pk_(?:live|test)_|whsec_|gh[pousr]_|github_pat_|sk-|AKIA|ASIA|AIza|ENC\[)'
  - '(?i)^\s*(?:-\s+)?[\w.-]*(?:com|by|sur|tres|over|under)pass\s*[:=]'
unsafe:
  - 'spring.datasource.password=Winter2024!'
  - '  password: Winter2024!'
  - '      POSTGRES_PASSWORD: Winter2024! # the database'
  - '      - MYSQL_ROOT_PASSWORD=Kx7-rosen-bad'
  - 'stripe.api-key=9f8e7d6c5b4a39281706f5e4d3c2b1a0'
  - '  client-secret: Zk4mQ9vR2xT7pL1nB6wY8sD3'
  - 'SMTP_PASS=dev12345'
  - '  password: Abc123'
safe:
  - 'spring.datasource.password=${DB_PASSWORD}'
  - '  password: ${{ secrets.DB }}'
  - 'POSTGRES_PASSWORD: changeme123'
  - 'password:'
  - 'spring.datasource.password=ENC(G6N718UuyPE5bHyWKyuLQSm02auQPUtm)'
  - '  password: !vault secret/db1'
  - '  password: /run/secrets/db_password_1'
  - '  passwordFile: db1.txt'
  - '  password-min-length: 12'
  - '  password: str0 # the type'
  - '  bypass: a1b2c3'
  - 'PASS: TestFoo1'
  - '  api-key: pk_live_9f8e7d6c5b4a39281706'
  - '  password: ENC[AES256_GCM,data:9f8e7d6c,type:str]'
  - 'spring.ssl.key-password=classpath:key1.pem'
links: https://cheatsheetseries.owasp.org/cheatsheets/Secrets_Management_Cheat_Sheet.html
---

## Risk
Everybody who sees the file has the password or key: colleagues, people with an old copy,
and the whole world if the repository is ever public.

## Fix
1. Change the password or key now. Removing it from the file isn't enough, because Git
   still has it.
2. Keep it outside of the file and name it there:
   - Docker Compose and Spring Boot: `${DB_PASSWORD}`
   - GitHub Actions: `${{ secrets.DB_PASSWORD }}`
3. Put the value in a setting on the server, or in a file like `.env` that Git ignores.

If it is only made up, for example for a demo, add `oopsdex:ignore` and the reason.

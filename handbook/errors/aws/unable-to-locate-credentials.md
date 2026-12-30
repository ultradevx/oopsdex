---
title: AWS finds no credentials
match: 'Unable to locate credentials'
example: 'Unable to locate credentials. You can configure credentials by running "aws configure".'
links: https://docs.aws.amazon.com/cli/latest/userguide/cli-chap-configure.html
---

## Cause
The AWS command line or SDK found no keys: not in environment variables, not in
`~/.aws/credentials`, and the machine or container has no role.

## Fix
On your own computer, set them up once:

```sh
aws configure
```

If you use a named profile, say which one with `--profile name` or `AWS_PROFILE`. On AWS
(EC2, Lambda, ECS), give the service a role instead. Never write keys into your code.

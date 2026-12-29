---
title: A GitHub workflow with secrets gets the code of strangers
files:
  - '.github/workflows/*.yml'
  - '.github/workflows/*.yaml'
yaml: 'jobs.*.steps[].with.ref: github\.head_ref|github\.event\.pull_request\.(head\.(sha|ref)|merge_commit_sha)|refs/pull/'
when:
  - 'on: ^pull_request_target$'
  - 'on[]: ^pull_request_target$'
  - 'on.pull_request_target'
unsafe:
  - |
    on: pull_request_target
    jobs:
      test:
        steps:
          - uses: actions/checkout@v7
            with:
              ref: ${{ github.event.pull_request.head.sha }}
          - run: npm install && npm test
  - |
    on:
      pull_request_target:
        types: [opened]
    jobs:
      test:
        steps:
          - uses: actions/checkout@v7
            with: { ref: "refs/pull/${{ github.event.number }}/merge" }
safe:
  - |
    on: pull_request
    jobs:
      test:
        steps:
          - uses: actions/checkout@v7
            with:
              ref: ${{ github.event.pull_request.head.sha }}
          - run: npm install && npm test
  - |
    on: pull_request_target
    jobs:
      label:
        steps:
          - uses: actions/checkout@v7
links: https://securitylab.github.com/resources/github-actions-preventing-pwn-requests/
---

## Risk
With `pull_request_target`, a workflow can read your secrets and change your
repository, also for a pull request of a stranger. If it then installs, builds or tests
the code of that pull request, the stranger's code runs with these rights.

## Fix
1. Build and test pull requests with `on: pull_request`. Then a stranger's code gets no
   secrets, and can only read the repository.
2. Does it only need a label or a comment? Keep `pull_request_target`, and remove
   `ref`. Then the workflow only uses your own code.
3. Does it need both? Make two workflows: the first one builds with `on: pull_request`
   and saves the result, the second one starts with `on: workflow_run` and never runs a
   file of the first.

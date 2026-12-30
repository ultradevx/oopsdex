# Git doesn't know how to combine your commits with the new ones

Tested on 2026-12-30 with Git 2.43.0.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
# The server is a folder here.
git clone --bare . server.git
git remote add origin ./server.git
git fetch origin
git branch --set-upstream-to=origin/main
# Somebody else pushes a commit.
git clone server.git colleague
echo 'Shoes: 50' > colleague/prices.txt
git -C colleague add .
git -C colleague commit -m 'Add the prices'
git -C colleague push
# We have a commit too.
echo 'Welcome to the shop' > page.txt
git commit -am 'Change the page'
````

## 2. Run the app
````sh
git pull
git log --oneline
````

It fails with the real error:
````text
From ./server
   9a107aa..f56ffa6  main       -> origin/main
hint: You have divergent branches and need to specify how to reconcile them.
hint: You can do so by running one of the following commands sometime before
hint: your next pull:
hint: 
hint:   git config pull.rebase false  # merge
hint:   git config pull.rebase true   # rebase
hint:   git config pull.ff only       # fast-forward only
hint: 
hint: You can replace "git config" with "git config --global" to set a default
hint: preference for all repositories. You can also pass --rebase, --no-rebase,
hint: or --ff-only on the command line to override the configured default per
hint: invocation.
fatal: Need to specify how to reconcile divergent branches.
````

## 3. What Oopsdex says
````text
❌ Git doesn't know how to combine your commits with the new ones
   Need to specify how to reconcile divergent branches.
````

## 4. Step 1 of the fix

> 1. To put your commits on top of the new ones, run `git pull --rebase`. This rewrites
>    your commits, so don't use it if other people already work with them.

````sh
git pull --rebase
````

Ran with Git 2.43.0.
The error is gone:
````text
Already up to date.
d5ac7c3 Change the page
36e0b86 Add the prices
9a107aa Add the page
````

## 5. Step 2 of the fix

> 2. To keep all commits as they are and join them with a merge commit, run
>    `git pull --no-rebase`

````sh
git pull --no-rebase
````

Ran with Git 2.43.0.
The error is gone:
````text
Already up to date.
934d273 Merge branch 'main' of ./server
13ad05e Change the page
539905f Add the prices
9a107aa Add the page
````

## 6. Step 4 of the fix

> 4. To stop Git from asking, save your choice: `git config --global pull.rebase true`
>    for the first way, or `false` for the second.

````sh
git config --global pull.rebase true
````

Ran with Git 2.43.0.
The error is gone:
````text
Rebasing (1/1)Successfully rebased and updated refs/heads/main.
502513c Change the page
f56ffa6 Add the prices
9a107aa Add the page
````

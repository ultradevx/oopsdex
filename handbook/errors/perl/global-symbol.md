---
title: A Perl variable isn't declared
match: 'Global symbol .+ requires explicit package name'
example: 'Global symbol "$name" requires explicit package name (did you forget to declare "my $name"?) at app.pl line 5.'
links: https://perldoc.perl.org/strict
---

## Cause
With `use strict`, every variable must be declared. The one in the message has no `my`, is
misspelled, or is used outside the block where it was declared.

## Fix
Declare it with `my` in the outermost block that needs it:

```perl
my $name = 'Ann';
print "$name\n";
```

Keep `use strict`: it catches typos.

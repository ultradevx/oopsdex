---
title: A Perl method is called on an undefined value
match: 'Can.t call method .+ on an undefined value'
example: 'Can''t call method "name" on an undefined value at app.pl line 12.'
links: https://perldoc.perl.org/perldiag
---

## Cause
The variable before `->` holds nothing: it was never given an object, or the function that
should return one returned `undef`.

## Fix
Check where the variable gets its value, and test it before you use it:

```perl
my $user = find_user($id);
die "No user $id\n" unless defined $user;
print $user->name, "\n";
```

---
title: Perl uses a value that was never set
match: 'Use of uninitialized value'
example: 'Use of uninitialized value $total in addition (+) at app.pl line 8.'
links: https://perldoc.perl.org/perldiag
---

## Cause
A variable, array element or hash key is used while it is `undef`. This is only a warning,
so the script goes on, and `undef` counts as `0` or empty text.

## Fix
Give it a value first, or a default with `//`:

```perl
my $total = 0;
my $city = $user{city} // 'unknown';
```

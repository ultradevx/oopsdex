---
title: Perl gets text where it needs a hash reference
match: 'Can.t use string .+ as a HASH ref'
example: 'Can''t use string ("abc") as a HASH ref while "strict refs" in use at app.pl line 7.'
links: https://perldoc.perl.org/perldiag
---

## Cause
`->{...}` needs a reference to a hash, but the variable holds plain text, for example a
string that was returned or passed where a hash was expected.

## Fix
Create a hash reference with braces, or check what you got:

```perl
my $user = { name => 'Ann' };
print $user->{name}, "\n" if ref($user) eq 'HASH';
```

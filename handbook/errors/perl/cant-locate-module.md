---
title: Perl can't find a module
match: 'Can.t locate [^ ]+\.pm in @INC'
example: 'Can''t locate JSON.pm in @INC (you may need to install the JSON module)'
links:
  - https://perldoc.perl.org/perldiag
  - https://perldoc.perl.org/lib
---

## Cause
The module named in a `use` line is not installed, its name has a typo, or it is your own
file in a folder where Perl doesn't look.

## Fix
Install the module (here `JSON`):

```sh
cpan JSON
```

For your own file `lib/My/Thing.pm`, tell Perl where to look:

```perl
use lib 'lib';
use My::Thing;
```

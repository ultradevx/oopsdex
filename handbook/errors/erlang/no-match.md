---
title: An Erlang value doesn't fit the left side of =
match:
  - 'exception error: no match of right hand side value'
  - '\{badmatch,'
example:
  - '** exception error: no match of right hand side value {error,enoent}'
  - '{{badmatch,{error,enoent}},[{shop,read,1,[{file,"shop.erl"},{line,7}]}]}'
links: https://www.erlang.org/doc/system/errors.html
---

## Cause
In Erlang, `=` compares both sides. `{ok, Text} = file:read_file(File)` fails when the
call returns an error like `{error,enoent}`. The message shows the value that came back.

## Fix
The value often says what went wrong: `enoent` means that the file doesn't exist. If the
error can happen, handle it with `case`:

```erlang
case file:read_file(File) of
    {ok, Text} -> Text;
    {error, Reason} -> io:format("Can't read ~s: ~p~n", [File, Reason])
end
```

A variable also keeps its first value: after `X = 1`, the line `X = 2` fails. Use a new
name. In the shell, `f(X).` makes it forget `X`.

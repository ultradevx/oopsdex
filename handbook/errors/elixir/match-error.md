---
title: An Elixir value doesn't fit the left side of =
match: '\(MatchError\) no match of right hand side value'
example:
  - '** (MatchError) no match of right hand side value: {:error, :enoent}'
  - '** (MatchError) no match of right hand side value:'
links:
  - https://hexdocs.pm/elixir/pattern-matching.html
  - https://hexdocs.pm/elixir/case-cond-and-if.html
---

## Cause
In Elixir, `=` compares both sides. `{:ok, text} = File.read("a.txt")` fails when the
call returns an error like `{:error, :enoent}`. The message shows the value that came
back, in newer versions on a line below.

## Fix
The value often says what went wrong: `:enoent` means that the file doesn't exist. If
the error can happen, handle it with `case`:

```elixir
case File.read("a.txt") do
  {:ok, text} -> IO.puts(text)
  {:error, reason} -> IO.puts("Can't read the file: #{reason}")
end
```

For a list with more items than expected, take the rest too:
`[first, second | _rest] = list`

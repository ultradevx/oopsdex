---
title: A Haskell value has another type than expected
match: 'Couldn.t match (expected )?type\b'
example:
  - 'Couldn''t match expected type ‘[Char]’ with actual type ‘Int’'
  - 'Couldn''t match type ‘[Char]’ with ‘Int’'
  - 'Couldn''t match type: IO String'
links: https://errors.haskell.org/messages/GHC-83865/
---

## Cause
"Expected" is the type that this place in the code needs, and "actual" is the type of your
value. Haskell never converts a value by itself, not even `Int` to `Double`. `String` is
another name for `[Char]`.

## Fix
Convert the value at the place that the message shows:

```haskell
putStrLn ("Age: " ++ show age)  -- a number to a String
half n = fromIntegral n / 2     -- an Int to a Double
```

`read` turns a `String` into a number, but the program stops if the text isn't a number.
For text from a user or a file, `readMaybe` is safer:

```haskell
import Text.Read (readMaybe)

case readMaybe line :: Maybe Int of
  Just age -> print (age + 1)
  Nothing -> putStrLn "Please type a number"
```

If your value has a type with `IO`, like `IO String`, take the text out of it with `<-`:

```haskell
main = do
  name <- getLine
  putStrLn ("Hello " ++ name)
```

If the types look very different, a function often has one argument too many or too few.

---
title: Your Swift code uses a value that is nil
match: 'Unexpectedly found nil while (?:implicitly )?unwrapping an Optional value'
example:
  - 'Shop/Cart.swift:12: Fatal error: Unexpectedly found nil while unwrapping an Optional value'
  - 'Shop/Page.swift:8: Fatal error: Unexpectedly found nil while implicitly unwrapping an Optional value'
links: https://docs.swift.org/swift-book/documentation/the-swift-programming-language/thebasics/
---

## Cause
A `!` says "there is always a value here", but there was none. With "implicitly", the `!`
isn't in this line. It's where the variable was made, like `var title: String!`.

## Fix
1. Go to the file and line in the message, and find the value with the `!`. Often it's a
   key that isn't in a dictionary, `URL(string: "")!` or `Int("12a")!`.
2. Do something only if there is a value:
   ```swift
   if let age = ages["Ali"] {
       print(age)
   }
   ```
3. Or stop early in a function: `guard let age = ages["Ali"] else { return }`
4. Or take another value instead: `let age = ages["Ali"] ?? 0`
5. For an `@IBOutlet`, connect it again in the storyboard. Also check that the code
   doesn't use it before `viewDidLoad()`.

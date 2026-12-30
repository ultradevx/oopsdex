---
title: Clojure can't find a library or a namespace
match: 'Could not locate \S+__init\.class'
example:
  - 'Could not locate clojure/data/json__init.class, clojure/data/json.clj or clojure/data/json.cljc on classpath.'
  - 'Exception in thread "main" java.io.FileNotFoundException: Could not locate clojure/data/json__init.class or clojure/data/json.clj on classpath.'
links:
  - https://clojure.org/guides/deps_and_cli
  - https://github.com/technomancy/leiningen/blob/stable/doc/TUTORIAL.md
---

## Cause
A `require` names a namespace, but there is no file for it. The library isn't in your
project, the name has a typo, or your own file is in another place.

## Fix
1. If it's a library, add it to your project, here `clojure.data.json`. In `deps.edn`:
   ```clojure
   {:deps {org.clojure/data.json {:mvn/version "2.5.1"}}}
   ```
   Or in `project.clj`:
   ```clojure
   :dependencies [[org.clojure/clojure "1.12.0"]
                  [org.clojure/data.json "2.5.1"]]
   ```
   Then start the REPL again. A running one doesn't see the new library.
2. If it's your own file, its path must be like its name: `shop.price` is
   `src/shop/price.clj`.
3. If the name has a dash, the file and the folder need an underscore: `my-shop.price` is
   `src/my_shop/price.clj`.
4. Start Clojure in the folder with `deps.edn` or `project.clj`.

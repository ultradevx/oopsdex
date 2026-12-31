# What is tested

167 of 571 entries have a test on a real app. Of their 2204 steps in total, 282 ran in a test. Each
page shows the commands, the real output and the versions. The other steps come from
experience or the official docs. `go run ./labs/index` writes this file.

## Errors

| | Steps that ran | Entry | Problem |
| --- | --- | --- | --- |
| Not tested yet | | ansible/unreachable | Ansible can't get into this computer |
| Not tested yet | | ansible/yaml | Ansible can't read your YAML file |
| Not tested yet | | apache/client-denied | Apache does not allow access to the folder |
| Not tested yet | | apache/server-name | Apache doesn't know its server name |
| Not tested yet | | aws/expired-token | AWS temporary security token has expired |
| Not tested yet | | aws/unable-to-locate-credentials | AWS finds no credentials |
| Not tested yet | | c/cannot-find-library | The linker can't find this library |
| Not tested yet | | c/cmake/library-missing | CMake can't find OpenSSL |
| Not tested yet | | c/cmake/package-not-found | CMake can't find this package |
| Not tested yet | | c/header-not-found | The C or C++ compiler cannot find a header |
| Not tested yet | | c/implicit-declaration | C doesn't know this function yet |
| Not tested yet | | c/not-declared | C++ doesn't know this name here |
| Not tested yet | | c/segmentation-fault | The program used memory that isn't its own |
| Not tested yet | | c/undefined-reference | The C or C++ code of this function is missing |
| Not tested yet | | clojure/cannot-be-cast-to-ifn | Clojure calls a value that isn't a function |
| Not tested yet | | clojure/could-not-locate-on-classpath | Clojure can't find a library or a namespace |
| Not tested yet | | clojure/dont-know-how-to-create-iseq | Clojure needs a list, but gets a single value |
| Not tested yet | | clojure/unable-to-resolve-symbol | Clojure doesn't know this name |
| Not tested yet | | clojure/wrong-number-of-args | A Clojure function gets too many or too few arguments |
| Not tested yet | | dart/flutter/bloc-not-found | No BlocProvider above this context (Flutter) |
| Not tested yet | | dart/flutter/dio-bad-response | The server answered Dio with an error status |
| Not tested yet | | dart/flutter/missing-plugin | The native part of a Flutter package is missing |
| Not tested yet | | dart/flutter/no-provider-scope | Riverpod has no ProviderScope around the app |
| Not tested yet | | dart/flutter/no-route-for-location | go_router has no page for this address (Flutter) |
| ✓ [Test](dart/flutter/null-is-not-a-subtype.md) | 2 and 3 of 4 | dart/flutter/null-is-not-a-subtype | A value has another type than your Dart code expects |
| ✓ [Test](dart/flutter/overflow.md) | 1 of 3 | dart/flutter/overflow | A Row or Column holds more than fits (Flutter) |
| Not tested yet | | dart/flutter/provider-not-found | No Provider above this widget (Flutter) |
| ✓ [Test](dart/flutter/set-state-after-dispose.md) | 1 of 2 | dart/flutter/set-state-after-dispose | setState ran after the page was closed (Flutter) |
| ✓ [Test](dart/flutter/unbounded-height.md) | 1 and 2 of 2 | dart/flutter/unbounded-height | A ListView has no height limit inside a Column (Flutter) |
| ✓ [Test](dart/null-check-operator.md) | 3 and 4 of 4 | dart/null-check-operator | A value marked with ! was null |
| Not tested yet | | dart/pubspec-yaml | pubspec.yaml has a line that isn't valid YAML |
| ✓ [Test](dart/version-solving-failed.md) | 2 of 4 | dart/version-solving-failed | Dart packages ask for versions that do not fit together |
| ✓ [Test](docker/cannot-connect-to-daemon.md) | 2 of 3 | docker/cannot-connect-to-daemon | Docker isn't running, or you may not use it |
| ✓ [Test](docker/exec-not-found.md) | 2 of 5 | docker/exec-not-found | The container can't find the program it should start |
| ✓ [Test](docker/port-already-allocated.md) | 1, 2 and 3 of 4 | docker/port-already-allocated | Another container or program already uses this port |
| Not tested yet | | docker/pull-rate-limit | Docker Hub's download limit is reached |
| Not tested yet | | dotnet/entity-framework/save-changes | Entity Framework couldn't save your changes |
| Not tested yet | | dotnet/file-in-use | Another program still has this file open |
| ✓ [Test](dotnet/maui/workload-missing.md) | 1 of 5 | dotnet/maui/workload-missing | .NET needs an extra part to build this app |
| Not tested yet | | dotnet/name-does-not-exist | C# doesn't know this name here |
| ✓ [Test](dotnet/no-definition.md) | 1 of 7 | dotnet/no-definition | This C# type doesn't have a method or value with this name |
| ✓ [Test](dotnet/null-reference.md) | 2 and 3 of 5 | dotnet/null-reference | .NET code uses an object that is null |
| ✓ [Test](dotnet/type-not-found.md) | 1 of 6 | dotnet/type-not-found | C# doesn't know this type or namespace |
| Not tested yet | | dotnet/unable-to-resolve-service | .NET doesn't know how to make this service |
| Not tested yet | | dynamodb/key-does-not-match | The key in your request isn't like the key of the DynamoDB table |
| Not tested yet | | elixir/connection-not-available | Elixir waited too long for a database connection |
| Not tested yet | | elixir/function-clause | No clause of an Elixir function fits the arguments |
| Not tested yet | | elixir/key-error | An Elixir map doesn't have this key |
| Not tested yet | | elixir/match-error | An Elixir value doesn't fit the left side of = |
| Not tested yet | | elixir/undefined-function | An Elixir function doesn't exist or is private |
| Not tested yet | | erlang/badarith | Invalid arithmetic expression |
| Not tested yet | | erlang/function-undefined-compile | An Erlang module uses a function it doesn't define |
| Not tested yet | | erlang/no-function-clause | No clause of an Erlang function fits the arguments |
| Not tested yet | | erlang/no-match | An Erlang value doesn't fit the left side of = |
| Not tested yet | | erlang/undefined-function | An Erlang function doesn't exist or isn't exported |
| Not tested yet | | firebase/missing-permissions | The rules of your Firestore database don't allow this |
| Not tested yet | | firebase/no-app-created | Your code uses Firebase before it was started |
| Not tested yet | | fortran/cant-open-module | Fortran can't find the file of a module (.mod) |
| Not tested yet | | fortran/end-of-file | Fortran reads more data than there is |
| Not tested yet | | fortran/index-above-bound | A Fortran array index is out of bounds |
| Not tested yet | | fortran/no-implicit-type | A Fortran variable or function isn't declared |
| Not tested yet | | fsharp/fs0001-type-mismatch | F# wants another type here |
| Not tested yet | | fsharp/fs0003-not-a-function | F# code calls a value that isn't a function |
| Not tested yet | | fsharp/fs0010-unexpected-symbol | F# can't read this line |
| Not tested yet | | fsharp/fs0025-incomplete-match | An F# match forgets a case |
| Not tested yet | | fsharp/fs0039-not-defined | F# doesn't know this name |
| Not tested yet | | git/authentication-failed | Git couldn't sign in to the server |
| Not tested yet | | git/could-not-resolve-host | Git can't find the server's address |
| ✓ [Test](git/divergent-branches.md) | 1, 2 and 4 of 4 | git/divergent-branches | Git doesn't know how to combine your commits with the new ones |
| Not tested yet | | git/local-changes-overwritten | Git stopped, because it would overwrite your uncommitted changes |
| Not tested yet | | git/not-a-git-repository | This folder doesn't belong to a Git repository |
| Not tested yet | | git/permission-denied-publickey | The Git server doesn't accept your SSH key |
| Not tested yet | | git/push-rejected-fetch-first | Git won't push because the server has commits you don't have |
| Not tested yet | | git/repository-not-found | Git says the repository was not found |
| Not tested yet | | git/src-refspec-does-not-match | Git can't push a branch that doesn't exist on your computer |
| Not tested yet | | git/unrelated-histories | Git won't join two projects that started separately |
| Not tested yet | | github-actions/not-accessible | GitHub Actions token lacks permission for this action |
| Not tested yet | | glfw/display-missing | GLFW finds no screen for the window |
| Not tested yet | | glfw/glx-bad-fbconfig | GLFW can't make a window with this OpenGL version |
| Not tested yet | | go/all-goroutines-asleep | Every goroutine waits, so the Go program can never go on |
| Not tested yet | | go/concurrent-map-writes | Two goroutines use the same map at once |
| Not tested yet | | go/declared-and-not-used | A Go function has a variable that it doesn't use |
| ✓ [Test](go/imported-and-not-used.md) | 1 and 2 of 3 | go/imported-and-not-used | A Go file imports a package that it doesn't use |
| Not tested yet | | go/index-out-of-range | Go wants an element that the slice doesn't have |
| ✓ [Test](go/missing-go-sum-entry.md) | 1 of 3 | go/missing-go-sum-entry | go.sum doesn't list a package you use |
| Not tested yet | | go/nil-map | This map was never made |
| Not tested yet | | go/nil-pointer-dereference | Go tried to use a nil pointer |
| Not tested yet | | go/undefined | Go doesn't know this name |
| Not tested yet | | godot/flushing-queries | Godot can't change physics inside a physics signal |
| Not tested yet | | godot/identifier-not-declared | Godot doesn't know this name in the script |
| Not tested yet | | godot/invalid-get-index-nil | Godot uses a property of a variable that is null |
| Not tested yet | | godot/node-not-found | Godot finds no node at this path |
| Not tested yet | | godot/null-instance | Godot calls a function on a node that isn't there |
| Not tested yet | | godot/null-value-method | Godot calls a method on a variable that is null |
| Not tested yet | | godot/unexpected-indent | A line in a Godot script starts too far to the right |
| Not tested yet | | haskell/could-not-find-module | Haskell can't find a module |
| Not tested yet | | haskell/couldnt-match-type | A Haskell value has another type than expected |
| Not tested yet | | haskell/head-empty-list | A Haskell function got an empty list |
| Not tested yet | | haskell/no-instance-show | Haskell can't print this value (no Show instance) |
| Not tested yet | | haskell/not-in-scope | Haskell doesn't know a name |
| ✓ [Test](http/400-bad-request.md) | 2 and 3 of 4 | http/400-bad-request | The server could not read your request (400) |
| ✓ [Test](http/401-unauthorized.md) | 2 of 5 | http/401-unauthorized | The server doesn't know who is asking (401) |
| ✓ [Test](http/403-forbidden.md) | 2 and 3 of 5 | http/403-forbidden | The server knows you but doesn't allow this (403) |
| ✓ [Test](http/404-not-found.md) | 2 of 5 | http/404-not-found | The server has nothing at this address (404) |
| ✓ [Test](http/405-method-not-allowed.md) | 2 of 4 | http/405-method-not-allowed | The address exists, but not for this method (405) |
| ✓ [Test](http/413-too-large.md) | 1, 2 and 4 of 4 | http/413-too-large | The request is larger than the server allows (413) |
| ✓ [Test](http/415-unsupported-media-type.md) | 2 of 3 | http/415-unsupported-media-type | The server doesn't read this kind of data (415) |
| ✓ [Test](http/422-unprocessable-content.md) | 2 and 3 of 4 | http/422-unprocessable-content | The server didn't accept a value you sent (422) |
| ✓ [Test](http/429-too-many-requests.md) | 3 and 4 of 5 | http/429-too-many-requests | The server got too many requests in a short time (429) |
| ✓ [Test](http/500-internal-server-error.md) | 3 and 4 of 5 | http/500-internal-server-error | The server crashed while answering (500) |
| ✓ [Test](http/502-bad-gateway.md) | 3 of 6 | http/502-bad-gateway | The server in front gets no answer from your app (502) |
| ✓ [Test](http/503-service-unavailable.md) | 1 of 4 | http/503-service-unavailable | The server cannot answer right now (503) |
| ✓ [Test](http/504-gateway-timeout.md) | 4 and 6 of 6 | http/504-gateway-timeout | The server in front waited too long for your app (504) |
| ✓ [Test](java/cannot-find-symbol.md) | 2 of 6 | java/cannot-find-symbol | Java doesn't know a name in your code |
| Not tested yet | | java/class-cast | This object has another type than your code says |
| ✓ [Test](java/class-file-version.md) | 2 and 3 of 4 | java/class-file-version | The program needs a newer Java |
| ✓ [Test](java/class-not-found.md) | 2 of 6 | java/class-not-found | Java can't find a class while the program runs |
| Not tested yet | | java/gradle/could-not-find-method-implementation | Gradle doesn't know implementation() at this place |
| Not tested yet | | java/gradle/could-not-resolve-files | Gradle can't find or download a library |
| Not tested yet | | java/gradle/invalid-source-release | The Gradle project needs a newer Java than the one that builds it |
| Not tested yet | | java/gradle/timeout-lock-journal | Another Gradle blocks a file that this build needs |
| Not tested yet | | java/gradle/unsupported-class-file-version | Gradle is too old for this Java |
| Not tested yet | | java/gson-begin-object | The JSON looks different than Gson expects |
| Not tested yet | | java/heap-space | Java has no memory left |
| Not tested yet | | java/hibernate/dialect | Hibernate couldn't ask the database what it is |
| ✓ [Test](java/null-pointer.md) | 2 and 3 of 5 | java/null-pointer | Java code uses an object that is null |
| Not tested yet | | java/number-format | Java can't read this text as a number |
| ✓ [Test](java/spring/bean-cycle.md) | 2 and 4 of 4 | java/spring/bean-cycle | Spring beans depend on each other in a cycle |
| Not tested yet | | java/spring/no-datasource | Spring Boot doesn't know which database to use |
| Not tested yet | | java/spring/no-qualifying-bean | Spring can't find the bean that your class needs |
| Not tested yet | | java/spring/placeholder | Spring can't find this setting |
| ✓ [Test](java/spring/port-already-in-use.md) | 2, 3 and 4 of 4 | java/spring/port-already-in-use | Another program already uses the port of the Spring Boot app |
| Not tested yet | | js/angular/expression-changed | A value changed while Angular was showing it |
| Not tested yet | | js/angular/inject-context | Angular inject() is called outside an injection context |
| Not tested yet | | js/angular/no-provider | Angular doesn't know where to get this service |
| Not tested yet | | js/angular/not-a-known-property | Angular doesn't know this property |
| Not tested yet | | js/assignment-to-constant | JavaScript cannot reassign a const variable |
| Not tested yet | | js/blocked-by-cors | The browser blocks a request to another address (CORS) |
| ✓ [Test](js/cannot-read-properties-of-undefined.md) | 3 and 4 of 4 | js/cannot-read-properties-of-undefined | JavaScript code uses a value that isn't there |
| Not tested yet | | js/cannot-set-properties-of-null | JavaScript changes an element that isn't on the page |
| Not tested yet | | js/deno/module-not-found | Deno can't find a file with code |
| Not tested yet | | js/deno/relative-import-not-prefixed | Deno doesn't know where to find this import |
| Not tested yet | | js/deno/requires-net-access | Deno doesn't allow this program to use the network |
| Not tested yet | | js/deno/requires-read-access | Deno doesn't allow this program to read a file |
| Not tested yet | | js/expo/non-interactive | Expo needs an answer but cannot prompt in this shell |
| Not tested yet | | js/failed-to-fetch | The browser got no answer to a request |
| Not tested yet | | js/is-not-a-function | JavaScript calls something that isn't a function |
| Not tested yet | | js/jest/cannot-find-module | Jest can't find a file that the app does find |
| ✓ [Test](js/json-unexpected-token.md) | 2 of 5 | js/json-unexpected-token | JavaScript got an HTML page and not JSON |
| Not tested yet | | js/module-script-is-html | The browser asked for JavaScript and got something else |
| Not tested yet | | js/nextjs/prerender-error | Next.js couldn't make this page during the build |
| Not tested yet | | js/nextjs/use-search-params | Next.js wants Suspense around useSearchParams |
| Not tested yet | | js/no-such-export | The other file doesn't export the name that you import |
| ✓ [Test](js/node/address-already-in-use.md) | 1, 2 and 3 of 3 | js/node/address-already-in-use | The port is already used by another program |
| Not tested yet | | js/node/address-not-found | Node.js can't find the address of a server |
| ✓ [Test](js/node/cannot-find-module.md) | 2 of 5 | js/node/cannot-find-module | Node.js can't find a package or file |
| Not tested yet | | js/node/connection-refused | Node.js can't reach a server, because nothing answers there |
| Not tested yet | | js/node/connection-reset | The other side closed the connection |
| Not tested yet | | js/node/headers-already-sent | Node.js already sent the HTTP response headers |
| ✓ [Test](js/node/heap-out-of-memory.md) | 1 of 3 | js/node/heap-out-of-memory | Node.js ran out of memory |
| ✓ [Test](js/node/import-outside-module.md) | 1, 2 and 3 of 4 | js/node/import-outside-module | A file uses import, but Node.js doesn't read it as a module |
| Not tested yet | | js/node/jwt-malformed | The login token (JWT) is missing or isn't a real token |
| ✓ [Test](js/node/no-such-file.md) | 1 of 5 | js/node/no-such-file | Node.js doesn't find a file or folder |
| ✓ [Test](js/node/openssl-unsupported.md) | 1, 2 and 3 of 3 | js/node/openssl-unsupported | An old build tool doesn't work with this Node.js version |
| ✓ [Test](js/node/require-in-module.md) | 1, 2 and 3 of 4 | js/node/require-in-module | A file uses require, but Node.js reads it as an ES module |
| ✓ [Test](js/node/self-signed-certificate.md) | 1, 2 and 3 of 4 | js/node/self-signed-certificate | Node.js doesn't trust the certificate of the server |
| Not tested yet | | js/node/unhandled-rejection | Something failed in async code, and nobody caught it |
| ✓ [Test](js/npm/ci-needs-lock-file.md) | 1 of 4 | js/npm/ci-needs-lock-file | npm ci needs a package-lock.json |
| ✓ [Test](js/npm/eacces-permission-denied.md) | 1 and 2 of 3 | js/npm/eacces-permission-denied | npm isn't allowed to write to a folder |
| ✓ [Test](js/npm/eresolve.md) | 2 and 3 of 4 | js/npm/eresolve | npm packages need different versions of the same package |
| Not tested yet | | js/npm/missing-script | npm can't find this script in package.json |
| Not tested yet | | js/npm/no-package-json | npm can't find package.json in this folder |
| Not tested yet | | js/npm/operation-not-permitted | npm on Windows can't change a file that is in use |
| Not tested yet | | js/npm/package-not-found | npm can't find a package with this name |
| Not tested yet | | js/npm/unsupported-engine | This npm package needs another version of Node.js |
| Not tested yet | | js/npm/version-not-found | npm can't find this version of the package |
| Not tested yet | | js/pnpm/no-package-json | pnpm can't find a package.json in this folder |
| Not tested yet | | js/prisma/cannot-reach-database | Prisma can't connect to the database server |
| Not tested yet | | js/prisma/client-not-initialized | The Prisma client was not generated yet |
| Not tested yet | | js/prisma/env-not-found | Prisma can't find the address of your database |
| Not tested yet | | js/prisma/unique-constraint | Prisma can't save this value because it already exists |
| Not tested yet | | js/react-native/network-request-failed | The phone can't reach the server |
| Not tested yet | | js/react-native/unable-to-resolve-module | React Native can't find an imported file or package |
| Not tested yet | | js/react/element-type-invalid | React got something that isn't a component |
| Not tested yet | | js/react/hooks-order-changed | A React component doesn't call the same hooks each time |
| ✓ [Test](js/react/hydration-failed.md) | 1 of 5 | js/react/hydration-failed | React's first render differs from the HTML of the server |
| Not tested yet | | js/react/invalid-hook-call | A React hook is called in the wrong place |
| Not tested yet | | js/react/maximum-update-depth | A React effect changes the state again and again |
| Not tested yet | | js/react/missing-hook-dependency | This React effect uses a value that isn't in its list |
| Not tested yet | | js/react/missing-key | The items of a React list have no key |
| Not tested yet | | js/react/object-as-child | React can't show an object as text |
| ✓ [Test](js/react/too-many-re-renders.md) | 1 of 3 | js/react/too-many-re-renders | A React component changes its state on every render |
| Not tested yet | | js/svelte/export-let-runes | Svelte runes mode does not allow export let |
| Not tested yet | | js/svelte/outside-component | A Svelte function is called outside a component |
| Not tested yet | | js/tailwind/class-does-not-exist | Tailwind CSS doesn't know the class in this @apply |
| Not tested yet | | js/tailwind/postcss-plugin-moved | Tailwind CSS 4 needs another package for PostCSS |
| Not tested yet | | js/tailwind/unknown-utility | Tailwind doesn't know a class used in @apply |
| ✓ [Test](js/typescript/argument-not-assignable.md) | 1 and 2 of 3 | js/typescript/argument-not-assignable | TypeScript doesn't accept this value for the function |
| ✓ [Test](js/typescript/cannot-find-module.md) | 1 of 3 | js/typescript/cannot-find-module | TypeScript cannot resolve an imported module |
| ✓ [Test](js/typescript/cannot-find-name.md) | 4 and 5 of 5 | js/typescript/cannot-find-name | TypeScript doesn't know this name |
| ✓ [Test](js/typescript/implicitly-any.md) | 1 and 5 of 5 | js/typescript/implicitly-any | TypeScript doesn't know the type of this parameter |
| ✓ [Test](js/typescript/no-overload.md) | 4 of 4 | js/typescript/no-overload | TypeScript found no form of the function that fits |
| ✓ [Test](js/typescript/possibly-undefined.md) | 1 and 2 of 3 | js/typescript/possibly-undefined | TypeScript says that a value can be undefined or null |
| ✓ [Test](js/typescript/property-does-not-exist.md) | 2 of 4 | js/typescript/property-does-not-exist | TypeScript doesn't know this field on the type |
| ✓ [Test](js/typescript/property-missing.md) | 1 and 2 of 5 | js/typescript/property-missing | TypeScript misses a value that this type needs |
| ✓ [Test](js/typescript/type-not-assignable.md) | 2 of 4 | js/typescript/type-not-assignable | TypeScript expected another type for this value |
| ✓ [Test](js/typescript/unknown-property.md) | 1 and 5 of 5 | js/typescript/unknown-property | TypeScript doesn't know this option in the object |
| Not tested yet | | js/unexpected-end-of-json | The JSON text is empty or stops too early |
| Not tested yet | | js/variable-is-not-defined | JavaScript doesn't know this name |
| Not tested yet | | js/vite/failed-to-resolve-import | Vite can't find a file or package that the code imports |
| Not tested yet | | js/vite/import-analysis | Vite found JSX in a .js file |
| Not tested yet | | js/vite/not-exported | Vite found no export with this name in the file |
| Not tested yet | | js/vue/hydration-mismatch | Vue's server and browser HTML don't match |
| Not tested yet | | js/vue/injection-not-found | Vue cannot find the value you inject |
| Not tested yet | | js/vue/property-not-defined | The Vue template uses a name that does not exist |
| Not tested yet | | js/vue/readonly-prop | A Vue component tries to change its own prop |
| Not tested yet | | js/vue/unknown-component | Vue doesn't know this component |
| Not tested yet | | js/webgl/context-lost | The browser took the graphics card away from three.js |
| Not tested yet | | js/webgl/cross-origin-texture | WebGL may not use a picture from another website |
| Not tested yet | | js/webgl/error-creating-context | three.js can't start WebGL in this browser |
| Not tested yet | | js/webgl/shader-error | A shader for three.js has a mistake and doesn't compile |
| Not tested yet | | js/webpack/module-not-found | webpack or Next.js can't find an imported file |
| Not tested yet | | js/window-is-not-defined | The code uses the browser, but runs on the server |
| Not tested yet | | julia/bounds-error | Julia reads past the start or end of an array |
| Not tested yet | | julia/inexact-error | A number doesn't fit into this Julia type |
| Not tested yet | | julia/method-error | A Julia function doesn't take these types |
| Not tested yet | | julia/package-not-found | Julia can't find a package in this environment |
| Not tested yet | | julia/undefvarerror | Julia doesn't know this name |
| Not tested yet | | kotlin/lateinit-not-initialized | Kotlin used a lateinit variable before it had a value |
| Not tested yet | | kotlin/type-mismatch | Kotlin wants another type here |
| Not tested yet | | kotlin/unresolved-reference | Kotlin doesn't know this name |
| Not tested yet | | kubernetes/crash-loop | Kubernetes container keeps crashing and restarting |
| Not tested yet | | kubernetes/image-pull | Kubernetes cannot pull the container image |
| Not tested yet | | kubernetes/oomkilled | Kubernetes killed the container for using too much memory |
| Not tested yet | | linux/dpkg-interrupted | An installation with dpkg stopped in the middle |
| Not tested yet | | linux/dpkg-lock | apt or dpkg is already running |
| Not tested yet | | linux/dpkg-returned-error | apt couldn't set up a package |
| Not tested yet | | linux/hash-sum-mismatch | apt downloaded a file that isn't the right one |
| Not tested yet | | linux/no-pubkey | apt doesn't have the key of this repository |
| Not tested yet | | linux/no-release-file | An apt repository has nothing for your version of Linux |
| Not tested yet | | linux/operation-not-permitted | Linux doesn't let you change this file, maybe even as root |
| Not tested yet | | linux/target-is-busy | A disk is still in use and can't be unmounted |
| Not tested yet | | linux/wrong-fs-type | Linux can't read the file system of this disk |
| Not tested yet | | lua/arithmetic-nil | Lua calculates with a nil value |
| Not tested yet | | lua/call-nil | Lua calls a function that is nil |
| Not tested yet | | lua/concatenate-nil | Lua joins text with a nil value |
| Not tested yet | | lua/index-nil | A field is read from a nil value in Lua |
| Not tested yet | | lua/module-not-found | Lua can't find a module |
| Not tested yet | | macos/launchctl-load-failed | launchctl can't load a service |
| Not tested yet | | mongodb/buffering-timed-out | Mongoose waited for a connection to MongoDB that never came |
| Not tested yet | | mongodb/cast-to-objectid-failed | Mongoose got a text that isn't a MongoDB ID |
| Not tested yet | | mongodb/duplicate-key | MongoDB already has a document with this value |
| ✓ [Test](mysql/access-denied.md) | 2 of 3 | mysql/access-denied | MySQL refused the user name or password (1045) |
| Not tested yet | | mysql/cannot-connect-through-socket | MySQL isn't running, or it runs in Docker |
| Not tested yet | | mysql/column-cannot-be-null | MySQL got an empty value for a column that needs one |
| Not tested yet | | mysql/communications-link-failure | Java can't reach MySQL |
| Not tested yet | | mysql/data-too-long | This text is too long for the column |
| ✓ [Test](mysql/foreign-key-fails.md) | 3 and 4 of 4 | mysql/foreign-key-fails | A foreign key stops the change (MySQL) |
| ✓ [Test](mysql/lock-wait-timeout.md) | 1, 2 and 3 of 5 | mysql/lock-wait-timeout | Another transaction holds the row too long (MySQL 1205) |
| Not tested yet | | mysql/no-default-value | MySQL needs a value for this column |
| Not tested yet | | mysql/only-full-group-by | A selected column is not part of GROUP BY (MySQL 1055) |
| ✓ [Test](mysql/syntax-error.md) | 3 of 3 | mysql/syntax-error | MySQL could not read your SQL (1064) |
| Not tested yet | | mysql/table-already-exists | This MySQL table is already there |
| Not tested yet | | mysql/unknown-column | MySQL doesn't know this column |
| Not tested yet | | mysql/unknown-database | MySQL has no database with this name |
| ✓ [Test](nginx/arguments.md) | 1 and 4 of 4 | nginx/arguments | An nginx setting has too many or too few values |
| ✓ [Test](nginx/bind.md) | 1 and 4 of 5 | nginx/bind | nginx can't listen on this address |
| ✓ [Test](nginx/directive-not-allowed.md) | 1, 2 and 5 of 5 | nginx/directive-not-allowed | A line of the nginx settings is at the wrong place |
| ✓ [Test](nginx/host-not-found-in-upstream.md) | 5 of 5 | nginx/host-not-found-in-upstream | nginx doesn't find the server that it should pass requests to |
| ✓ [Test](nginx/no-such-file.md) | 2 of 5 | nginx/no-such-file | nginx doesn't find a file |
| ✓ [Test](nginx/unknown-directive.md) | 1 and 5 of 5 | nginx/unknown-directive | nginx doesn't know a word in its settings |
| Not tested yet | | objective-c/index-beyond-bounds | An Objective-C array has no element at this place |
| Not tested yet | | objective-c/insert-nil-object | nil is put into an Objective-C array or dictionary |
| Not tested yet | | objective-c/not-key-value-compliant | A storyboard or a key names a property that isn't there |
| Not tested yet | | objective-c/property-not-found | This Objective-C class has no such property |
| Not tested yet | | objective-c/unrecognized-selector | An Objective-C object doesn't have this method |
| Not tested yet | | ocaml/expression-has-type | An OCaml expression has another type than expected |
| Not tested yet | | ocaml/not-found-exception | An OCaml search found nothing (Not_found) |
| Not tested yet | | ocaml/partial-match | An OCaml match doesn't cover every case |
| Not tested yet | | ocaml/unbound-module | OCaml can't find a module |
| Not tested yet | | ocaml/unbound-value | OCaml doesn't know a value or function |
| Not tested yet | | opengl/framebuffer-incomplete | An OpenGL framebuffer has a texture that it can't use |
| Not tested yet | | opengl/glew-missing-gl-version | GLEW starts before there is an OpenGL context |
| Not tested yet | | opengl/invalid-operation | OpenGL can't do this call in its current state |
| Not tested yet | | opengl/mesa-loader-failed | Linux can't load the graphics driver of Mesa |
| Not tested yet | | opengl/shader-compile-error | An OpenGL shader (GLSL) doesn't compile |
| Not tested yet | | perl/cant-locate-module | Perl can't find a module |
| Not tested yet | | perl/global-symbol | A Perl variable isn't declared |
| Not tested yet | | perl/method-on-undefined | A Perl method is called on an undefined value |
| Not tested yet | | perl/string-as-hash-ref | Perl gets text where it needs a hash reference |
| Not tested yet | | perl/uninitialized-value | Perl uses a value that was never set |
| ✓ [Test](php/allowed-memory-size-exhausted.md) | 1, 2 and 3 of 3 | php/allowed-memory-size-exhausted | PHP used all the memory it is allowed |
| Not tested yet | | php/array-to-string | PHP can't print a list as text |
| Not tested yet | | php/call-on-null | PHP calls a function on something that is empty |
| Not tested yet | | php/cannot-redeclare | PHP function is defined twice |
| Not tested yet | | php/composer/autoload-missing | The folder vendor is missing |
| ✓ [Test](php/composer/requirements-could-not-be-resolved.md) | 2 and 3 of 3 | php/composer/requirements-could-not-be-resolved | Composer can't find versions that work together |
| Not tested yet | | php/connection-actively-refused | No database is running at this address on Windows |
| ✓ [Test](php/could-not-find-driver.md) | 2 of 3 | php/could-not-find-driver | PHP is missing the database extension |
| Not tested yet | | php/deprecated-dynamic-property | This property isn't written down in the class |
| Not tested yet | | php/failed-opening-required | PHP can't open a required file |
| Not tested yet | | php/foreach-not-an-array | PHP foreach got something that isn't a list |
| ✓ [Test](php/headers-already-sent.md) | 3 of 4 | php/headers-already-sent | PHP printed something before it sent the headers |
| Not tested yet | | php/laravel/bootstrap-cache | Laravel can't write into bootstrap/cache |
| ✓ [Test](php/laravel/class-not-found.md) | 1 of 4 | php/laravel/class-not-found | PHP can't find a class that the code uses |
| Not tested yet | | php/laravel/command-not-defined | Artisan doesn't know this command |
| ✓ [Test](php/laravel/csrf-token-mismatch.md) | 1 and 4 of 4 | php/laravel/csrf-token-mismatch | Laravel didn't get a valid CSRF token |
| ✓ [Test](php/laravel/mass-assignment.md) | 1 and 2 of 2 | php/laravel/mass-assignment | Laravel blocked filling a model field |
| Not tested yet | | php/laravel/method-not-defined | Your Laravel model doesn't have this method |
| ✓ [Test](php/laravel/missing-app-key.md) | 1, 2 and 3 of 3 | php/laravel/missing-app-key | Laravel has no application key |
| ✓ [Test](php/laravel/route-not-defined.md) | 2 and 3 of 4 | php/laravel/route-not-defined | A named route doesn't exist |
| ✓ [Test](php/laravel/sqlstate-1045-access-denied.md) | 1, 2, 3 and 4 of 4 | php/laravel/sqlstate-1045-access-denied | The database rejected the username or password |
| ✓ [Test](php/laravel/sqlstate-1062-duplicate-entry.md) | 1, 2 and 3 of 3 | php/laravel/sqlstate-1062-duplicate-entry | The database already has a row with this value |
| ✓ [Test](php/laravel/sqlstate-2002-connection-refused.md) | 1 of 4 | php/laravel/sqlstate-2002-connection-refused | Laravel can't reach the database server |
| ✓ [Test](php/laravel/storage-not-writable.md) | 2 of 3 | php/laravel/storage-not-writable | Laravel isn't allowed to write its log file |
| ✓ [Test](php/laravel/table-not-found.md) | 1 and 3 of 4 | php/laravel/table-not-found | Laravel can't find a database table |
| ✓ [Test](php/laravel/target-class-does-not-exist.md) | 1 of 4 | php/laravel/target-class-does-not-exist | Laravel can't find a class it needs to create |
| Not tested yet | | php/laravel/valid-cache-path | Laravel misses the folder for its finished pages |
| Not tested yet | | php/laravel/view-not-found | Laravel can't find a view |
| ✓ [Test](php/laravel/vite-manifest-not-found.md) | 1, 2 and 3 of 3 | php/laravel/vite-manifest-not-found | Laravel can't find the built CSS and JavaScript |
| Not tested yet | | php/maximum-execution-time | The PHP script took too long |
| Not tested yet | | php/property-on-null | PHP reads a property, but there is no object |
| Not tested yet | | php/symfony/no-route-found | Symfony has no route for this address |
| Not tested yet | | php/symfony/twig-missing-variable | The Twig template uses a variable that it didn't get |
| Not tested yet | | php/undefined-array-key | PHP can't find this key in the array |
| Not tested yet | | php/undefined-constant | PHP constant isn't defined |
| Not tested yet | | php/undefined-function | PHP doesn't know this function |
| Not tested yet | | php/undefined-variable | PHP variable has no value here |
| Not tested yet | | php/unexpected-end-of-file | PHP reached the end of the file too early |
| Not tested yet | | php/unexpected-token | PHP found something it didn't expect in the code |
| Not tested yet | | php/unsupported-operand-types | PHP can't do math with these two types |
| Not tested yet | | php/wordpress/callback-not-found | WordPress calls a function that doesn't exist |
| Not tested yet | | php/wordpress/translation-too-early | A plugin or theme loads its translation too early |
| ✓ [Test](postgres/column-does-not-exist.md) | 2 of 4 | postgres/column-does-not-exist | PostgreSQL can't find a column |
| Not tested yet | | postgres/database-does-not-exist | PostgreSQL has no database with this name |
| ✓ [Test](postgres/duplicate-key.md) | 3 of 3 | postgres/duplicate-key | This value is already in the PostgreSQL table |
| Not tested yet | | postgres/host-not-found | PostgreSQL's address has a host name that nobody knows |
| ✓ [Test](postgres/password-authentication-failed.md) | 1 and 6 of 6 | postgres/password-authentication-failed | PostgreSQL rejected the username or password |
| ✓ [Test](postgres/relation-does-not-exist.md) | 2 of 4 | postgres/relation-does-not-exist | PostgreSQL can't find a table |
| Not tested yet | | postgres/role-does-not-exist | PostgreSQL doesn't have a user with this name |
| ✓ [Test](postgres/row-level-security.md) | 2 and 4 of 4 | postgres/row-level-security | A PostgreSQL rule doesn't allow this row |
| Not tested yet | | postgres/syntax-error | PostgreSQL can't understand this SQL query |
| ✓ [Test](postgres/too-many-clients.md) | 3 of 4 | postgres/too-many-clients | PostgreSQL has no free connection left |
| ✓ [Test](postgres/transaction-aborted.md) | 1, 2 and 3 of 3 | postgres/transaction-aborted | An earlier command in this PostgreSQL transaction failed |
| Not tested yet | | powershell/argument-null | PowerShell got an empty value for a parameter |
| Not tested yet | | powershell/null-array | PowerShell can't index into an empty variable |
| Not tested yet | | powershell/null-valued-expression | PowerShell can't call a method on an empty value |
| Not tested yet | | python/address-in-use | Another program already uses this port (Python) |
| ✓ [Test](python/argument-missing.md) | 1 and 3 of 3 | python/argument-missing | Python call is missing an argument |
| ✓ [Test](python/cannot-import-name.md) | 3 of 5 | python/cannot-import-name | This Python module doesn't have the name that you import |
| Not tested yet | | python/celery/broker | Celery can't connect to its broker |
| ✓ [Test](python/circular-import.md) | 1 and 2 of 4 | python/circular-import | Two Python files import each other |
| Not tested yet | | python/connection-refused | Python connection refused by the server |
| Not tested yet | | python/division-by-zero | Python tried to divide by zero |
| Not tested yet | | python/django/cannot-resolve-keyword | Django can't find this field on the model |
| Not tested yet | | python/django/csrf | Django blocked a form because of its CSRF check |
| ✓ [Test](python/django/disallowed-host.md) | 1 of 3 | python/django/disallowed-host | Django doesn't accept this host name |
| Not tested yet | | python/django/does-not-exist | Django found no entry in the database for get() |
| Not tested yet | | python/django/improperly-configured | Django code runs without the settings of the project |
| Not tested yet | | python/django/invalid-block-tag | Django doesn't know this tag in the template |
| Not tested yet | | python/django/no-reverse-match | Django can't find a URL with this name |
| ✓ [Test](python/django/no-such-table.md) | 1 and 2 of 5 | python/django/no-such-table | Django can't find a database table |
| Not tested yet | | python/django/not-null | Django saved an entry without a value that it needs |
| Not tested yet | | python/django/template-missing | Django can't find this HTML template |
| ✓ [Test](python/expected-indented-block.md) | 1 and 2 of 3 | python/expected-indented-block | Python expects spaces at the start of a line |
| ✓ [Test](python/externally-managed-environment.md) | 1 of 2 | python/externally-managed-environment | pip may not change the system's Python |
| Not tested yet | | python/fastapi/bcrypt-version | This passlib version is too old for your bcrypt |
| Not tested yet | | python/fastapi/could-not-import-module | Uvicorn can't import your app's file |
| Not tested yet | | python/fastapi/python-multipart | FastAPI needs python-multipart for form data |
| Not tested yet | | python/fastapi/response-validation | The answer of your FastAPI function doesn't fit its model |
| ✓ [Test](python/file-not-found.md) | 2 of 5 | python/file-not-found | Python can't find a file or folder |
| Not tested yet | | python/file-shadows-module | Your Python file has the same name as a module |
| Not tested yet | | python/flask/cannot-build-url | Flask can't make an address for this name |
| Not tested yet | | python/flask/no-secret-key | Flask has no secret key for sessions |
| Not tested yet | | python/flask/outside-app-context | Flask code runs outside the application context |
| Not tested yet | | python/flask/template-not-found | Flask can't find this HTML template |
| ✓ [Test](python/invalid-literal-for-int.md) | 3 and 4 of 4 | python/invalid-literal-for-int | Python can't turn this text into a whole number |
| Not tested yet | | python/invalid-syntax | Python can't understand this line |
| ✓ [Test](python/json-expecting-value.md) | 4 of 5 | python/json-expecting-value | Python got something that isn't JSON |
| ✓ [Test](python/key-error.md) | 2 of 4 | python/key-error | Python can't find this key in a dictionary |
| Not tested yet | | python/list-index | Python list has no element at this position |
| ✓ [Test](python/module-has-no-attribute.md) | 3 of 5 | python/module-has-no-attribute | This Python module doesn't have what you use from it |
| ✓ [Test](python/module-not-found.md) | 2 and 3 of 4 | python/module-not-found | Python can't find a package |
| ✓ [Test](python/name-not-defined.md) | 5 of 7 | python/name-not-defined | Python doesn't know this name |
| ✓ [Test](python/no-attribute.md) | 4 of 6 | python/no-attribute | This Python value has another type than you think |
| ✓ [Test](python/none-not-subscriptable.md) | 3 of 3 | python/none-not-subscriptable | Python tried to index a None value |
| ✓ [Test](python/not-callable.md) | 1 of 6 | python/not-callable | Python can't call this value like a function |
| Not tested yet | | python/not-enough-values | Python got fewer values than names |
| ✓ [Test](python/not-iterable.md) | 2 of 5 | python/not-iterable | Python can't go through this value like a list |
| ✓ [Test](python/not-json-serializable.md) | 1 and 2 of 3 | python/not-json-serializable | Python can't turn this value into JSON |
| Not tested yet | | python/not-supported-between | Python can't compare these two types |
| Not tested yet | | python/pandas/key-error | pandas can't find this column in the table |
| Not tested yet | | python/pandas/setting-with-copy | pandas may be changing a copy of your data |
| Not tested yet | | python/pandas/tokenizing-data | pandas found a row with the wrong number of columns |
| Not tested yet | | python/pandas/truth-value-ambiguous | pandas cannot use a whole column as True or False |
| Not tested yet | | python/permission-denied | Python isn't allowed to open this file |
| Not tested yet | | python/pip/dependency-conflict | pip installed a version that another package doesn't want |
| Not tested yet | | python/pip/failed-building-wheel | pip can't build this package on your computer |
| Not tested yet | | python/pip/no-matching-version | pip can't find a version of this package for you |
| Not tested yet | | python/pydantic/basesettings-moved | BaseSettings is now in another package |
| Not tested yet | | python/pydantic/field-required | Pydantic didn't get a value that the model needs |
| ✓ [Test](python/recursion-depth.md) | 2 of 4 | python/recursion-depth | A Python function calls itself too many times |
| Not tested yet | | python/requests-max-retries | Python requests couldn't connect to the server |
| Not tested yet | | python/sqlalchemy/detached-instance | SQLAlchemy object used after its session closed |
| Not tested yet | | python/sqlalchemy/pool-limit | SQLAlchemy has no free database connection left |
| Not tested yet | | python/string-to-float | Python can't turn this text into a number |
| Not tested yet | | python/unexpected-keyword | Python function doesn't know this argument name |
| ✓ [Test](python/unicode-decode.md) | 1 and 3 of 3 | python/unicode-decode | Python couldn't read a file as UTF-8 |
| Not tested yet | | python/unsupported-operand | Python can't use this operator on these types |
| ✓ [Test](python/variable-before-assignment.md) | 1 and 3 of 3 | python/variable-before-assignment | A Python function uses its variable before it has a value |
| Not tested yet | | r/could-not-find-function | R doesn't know this function |
| Not tested yet | | r/no-package | An R package isn't installed |
| Not tested yet | | r/non-numeric-argument | R calculates with something that isn't a number |
| Not tested yet | | r/object-not-found | R doesn't know this variable or column |
| Not tested yet | | r/replacement-rows | A new column in R has too many or too few values |
| Not tested yet | | redis/connection-refused | Nothing answers at the address of Redis |
| Not tested yet | | redis/misconf-cannot-save | Redis can't save its data to the disk |
| Not tested yet | | redis/noauth | Redis needs a password |
| Not tested yet | | redis/wrongtype | This Redis key holds another kind of value |
| Not tested yet | | ruby/native-extension | A gem couldn't be built on your computer |
| Not tested yet | | ruby/rails/adapter-gem | Rails has no gem for your database |
| Not tested yet | | ruby/rails/authenticity-token | The form has no valid security token |
| Not tested yet | | ruby/rails/forbidden-attributes | Rails doesn't allow these form values yet |
| ✓ [Test](ruby/rails/no-route-matches.md) | 1 and 2 of 5 | ruby/rails/no-route-matches | Rails has no route for this address |
| ✓ [Test](ruby/rails/pending-migration.md) | 1 and 2 of 5 | ruby/rails/pending-migration | Rails has database changes that didn't run yet |
| Not tested yet | | ruby/rails/record-not-found | Rails didn't find this row in the database |
| Not tested yet | | ruby/rails/table-missing | Rails can't find this table |
| Not tested yet | | ruby/rails/template-missing | Rails can't find the view for this page |
| ✓ [Test](ruby/rails/uninitialized-constant.md) | 1 and 2 of 7 | ruby/rails/uninitialized-constant | Ruby on Rails can't find a class or module |
| Not tested yet | | ruby/syntax-end | An end is missing in your Ruby file |
| Not tested yet | | ruby/undefined-local | Ruby doesn't know this name |
| ✓ [Test](ruby/undefined-method-nil.md) | 2 and 3 of 5 | ruby/undefined-method-nil | Ruby calls a method on nil |
| ✓ [Test](rust/already-borrowed-as-immutable.md) | 1 and 2 of 3 | rust/already-borrowed-as-immutable | Rust code changes a value that is still borrowed |
| Not tested yet | | rust/borrow-of-moved-value | Rust value was used after it was moved |
| Not tested yet | | rust/cannot-find-value | Rust doesn't know this name here |
| Not tested yet | | rust/does-not-implement-display | Rust doesn't know how to print this type |
| Not tested yet | | rust/mismatched-types | Rust needs another type here |
| Not tested yet | | rust/missing-lifetime | Rust doesn't know how long a borrowed value lives |
| Not tested yet | | rust/no-method | This type doesn't have the method |
| Not tested yet | | rust/openssl | Rust can't find OpenSSL on your computer |
| Not tested yet | | rust/trait-bound | This Rust type can't do what the function needs |
| Not tested yet | | rust/unresolved-import | Rust can't find what you import with use |
| Not tested yet | | rust/unwrap-on-none | Rust code expects a value, but there is none |
| Not tested yet | | scala/match-error | A Scala match has no case for this value |
| Not tested yet | | scala/not-found-value | Scala doesn't know this name |
| Not tested yet | | scala/resolve-exception | sbt can't find or download a library |
| Not tested yet | | scala/type-mismatch | Scala wants another type here |
| Not tested yet | | sdl/no-matching-glx-visual | SDL can't get the OpenGL settings that you ask for |
| Not tested yet | | sdl/no-video-device | SDL finds no screen to open a window on |
| Not tested yet | | shell/bad-interpreter-crlf | The script has Windows line endings |
| Not tested yet | | shell/unbound-variable | The script uses a variable that is not set |
| Not tested yet | | shell/unexpected-end-of-file | Bash reached the end of the script too early |
| Not tested yet | | shell/unexpected-operator | The shell does not know == inside [ ] |
| Not tested yet | | solidity/compiler-version | The pragma line doesn't allow this compiler |
| Not tested yet | | solidity/conversion-to-address | Solidity can't convert this value to or from an address |
| Not tested yet | | solidity/expected-semicolon | Solidity expects a missing semicolon |
| Not tested yet | | solidity/reverted-with-reason | A smart contract refused the transaction (reverted) |
| Not tested yet | | solidity/undeclared-identifier | Solidity does not know a name you use |
| ✓ [Test](sqlite/database-is-locked.md) | 1 and 3 of 4 | sqlite/database-is-locked | Another connection is writing to the SQLite database |
| ✓ [Test](sqlite/no-such-table.md) | 3 of 4 | sqlite/no-such-table | SQLite can't find the table |
| ✓ [Test](sqlite/readonly-database.md) | 1 and 2 of 4 | sqlite/readonly-database | SQLite may not write to the database file |
| Not tested yet | | swift/alamofire/unacceptable-status-code | The server answered your Alamofire request with an error |
| Not tested yet | | swift/decoding-key-not-found | The JSON doesn't have a key that your Swift struct needs |
| Not tested yet | | swift/index-out-of-range | Your Swift code asks for an element that the array doesn't have |
| Not tested yet | | swift/unexpectedly-found-nil | Your Swift code uses a value that is nil |
| Not tested yet | | terraform/undeclared-resource | Terraform cannot find the referenced resource |
| Not tested yet | | unity/missing-reference | Unity code uses an object that was already destroyed |
| Not tested yet | | unity/unassigned-reference | A field in the Unity Inspector is empty |
| Not tested yet | | vulkan/extension-not-present | A Vulkan extension isn't available here |
| Not tested yet | | vulkan/incompatible-driver | Vulkan finds no driver that it can use |
| Not tested yet | | vulkan/layer-not-present | A Vulkan layer isn't installed |
| Not tested yet | | vulkan/out-of-date-khr | The Vulkan swapchain no longer fits the window |
| Not tested yet | | vulkan/validation-error | A Vulkan call breaks a rule of the Vulkan spec |
| Not tested yet | | zig/integer-overflow | A Zig number is too big or too small for its type |
| Not tested yet | | zig/never-mutated | A Zig var never changes, so it must be const |
| Not tested yet | | zig/undeclared-identifier | Zig doesn't know this name |
| Not tested yet | | zig/unused-local-constant | Zig doesn't allow an unused name |

## Security checks

| | Steps that ran | Entry | Problem |
| --- | --- | --- | --- |
| ✓ [Test](security/csharp/sql-injection.md) | 1 of 3 | security/csharp/sql-injection | A C# variable is put directly into an SQL query |
| ✓ [Test](security/csharp/tls-check-off.md) | 1 and 3 of 3 | security/csharp/tls-check-off | C# doesn't check who it is talking to |
| ✓ [Test](security/csharp/unescaped-output.md) | 1 and 2 of 2 | security/csharp/unescaped-output | An ASP.NET page prints a variable as HTML without escaping it (XSS) |
| Not tested yet | | security/dart/flutter/token-not-encrypted | The Flutter app saves a login token without encryption |
| Not tested yet | | security/dart/sql-injection | A Dart variable is put directly into an SQL query |
| Not tested yet | | security/dart/tls-check-off | Dart doesn't check who it is talking to |
| Not tested yet | | security/docker/open-database-port | Everybody in the network can reach the database in Docker |
| Not tested yet | | security/docker/privileged-container | A Docker container has full control over its computer |
| Not tested yet | | security/firebase/realtime-database-open | Everybody can change this Firebase Realtime Database |
| Not tested yet | | security/firebase/rules-open-for-everybody | Everybody can change this Firebase database or its files |
| Not tested yet | | security/github-actions/script-injection | A GitHub workflow runs text that a stranger can write |
| Not tested yet | | security/github-actions/untrusted-checkout | A GitHub workflow with secrets gets the code of strangers |
| ✓ [Test](security/go/file-path-from-request.md) | 1 of 2 | security/go/file-path-from-request | A visitor may be able to choose which file Go opens |
| ✓ [Test](security/go/shell-command.md) | 1 of 2 | security/go/shell-command | A Go variable is put into a shell command |
| ✓ [Test](security/go/sql-injection.md) | 1 of 2 | security/go/sql-injection | A Go variable is put directly into an SQL query |
| ✓ [Test](security/go/tls-check-off.md) | 2 of 2 | security/go/tls-check-off | Go doesn't check who it is talking to |
| ✓ [Test](security/go/unescaped-output.md) | 1 and 2 of 2 | security/go/unescaped-output | Go prints a variable as HTML without escaping it (XSS) |
| ✓ [Test](security/java/shell-command.md) | 1 and 2 of 2 | security/java/shell-command | A Java variable is put into a system command |
| ✓ [Test](security/java/sql-injection.md) | 1 and 2 of 3 | security/java/sql-injection | A Java variable is put directly into an SQL query |
| ✓ [Test](security/java/unsafe-deserialization.md) | 1 of 2 | security/java/unsafe-deserialization | Java turns data from a visitor into objects |
| Not tested yet | | security/js/angular/unescaped-html | An Angular app switches the protection against foreign HTML off (XSS) |
| ✓ [Test](security/js/node/address-from-request.md) | 1 and 2 of 3 | security/js/node/address-from-request | A visitor may choose which address Node.js opens (SSRF) |
| Not tested yet | | security/js/node/cookie-readable-by-scripts | Scripts in the browser can read this cookie |
| Not tested yet | | security/js/node/cors-allows-every-website | Every website may use this API in the visitor's name |
| ✓ [Test](security/js/node/database-filter-from-request.md) | 1 and 2 of 3 | security/js/node/database-filter-from-request | A visitor may be able to change a MongoDB filter (NoSQL injection) |
| ✓ [Test](security/js/node/eval.md) | 3 of 3 | security/js/node/eval | Text is run as JavaScript code |
| ✓ [Test](security/js/node/file-path-from-request.md) | 1 and 2 of 3 | security/js/node/file-path-from-request | A visitor may be able to choose which file Node.js opens |
| ✓ [Test](security/js/node/login-token-not-checked.md) | 1 and 2 of 3 | security/js/node/login-token-not-checked | Node.js reads a login token without checking its signature |
| Not tested yet | | security/js/node/redirect-from-request | An Express redirect goes to an address from the request |
| ✓ [Test](security/js/node/shell-command.md) | 1 of 2 | security/js/node/shell-command | A JavaScript variable is put into a system command |
| ✓ [Test](security/js/node/sql-injection.md) | 1 of 2 | security/js/node/sql-injection | A JavaScript variable is put directly into an SQL query |
| ✓ [Test](security/js/node/tls-check-off.md) | 2 of 2 | security/js/node/tls-check-off | Node.js doesn't check who it is talking to |
| ✓ [Test](security/js/predictable-token.md) | 1 of 3 | security/js/predictable-token | JavaScript makes a password or token with Math.random |
| Not tested yet | | security/js/react-native/token-not-encrypted | The React Native app saves a login token without encryption |
| ✓ [Test](security/js/react/unescaped-html.md) | 1 and 2 of 2 | security/js/react/unescaped-html | A React component prints HTML without escaping it (XSS) |
| Not tested yet | | security/js/svelte/unescaped-html | A Svelte page prints a variable as HTML without escaping it (XSS) |
| Not tested yet | | security/js/unescaped-html | JavaScript puts a variable into the page as HTML (XSS) |
| Not tested yet | | security/js/vue/unescaped-html | A Vue page prints a variable as HTML without escaping it (XSS) |
| Not tested yet | | security/kotlin/android/unencrypted-traffic | The Android app may send data without encryption |
| Not tested yet | | security/kotlin/sql-injection | A Kotlin variable is put directly into an SQL query |
| Not tested yet | | security/kubernetes/privileged-container | A Kubernetes container has full control over its computer |
| Not tested yet | | security/mongodb/tls-check-off | The app doesn't check who its MongoDB server is |
| Not tested yet | | security/mysql/empty-root-password | The MySQL server in Docker has no root password |
| Not tested yet | | security/php/file-from-input | The visitor chooses which PHP file is loaded |
| Not tested yet | | security/php/laravel/debug-mode-in-production | Debug mode is on in the settings for the public website |
| ✓ [Test](security/php/laravel/debug-mode-on.md) | 1 of 2 | security/php/laravel/debug-mode-on | Laravel's debug mode is switched on in the code |
| ✓ [Test](security/php/laravel/mass-assignment.md) | 1 and 2 of 2 | security/php/laravel/mass-assignment | Visitors may be able to set every field of a model |
| ✓ [Test](security/php/laravel/unescaped-output.md) | 1 and 2 of 2 | security/php/laravel/unescaped-output | A Blade page prints a variable without escaping it (XSS) |
| Not tested yet | | security/php/password-with-md5 | PHP saves passwords with md5 or sha1 |
| ✓ [Test](security/php/redirect-from-request.md) | 1 and 2 of 3 | security/php/redirect-from-request | PHP sends people to an address from the request |
| ✓ [Test](security/php/shell-command.md) | 1, 2 and 3 of 3 | security/php/shell-command | A PHP variable is put into a system command |
| ✓ [Test](security/php/sql-injection.md) | 1 and 2 of 3 | security/php/sql-injection | A variable is put directly into an SQL query |
| Not tested yet | | security/php/tls-check-off | PHP doesn't check who it is talking to |
| ✓ [Test](security/php/unescaped-output.md) | 1 and 2 of 4 | security/php/unescaped-output | A PHP page prints a visitor's input without escaping it (XSS) |
| Not tested yet | | security/php/unserialize-input | PHP turns input from a visitor into objects |
| ✓ [Test](security/php/upload-keeps-name.md) | 1, 2, 3 and 4 of 4 | security/php/upload-keeps-name | PHP saves an uploaded file under the name from the visitor |
| Not tested yet | | security/postgres/login-without-password | PostgreSQL lets everybody in without a password |
| Not tested yet | | security/postgres/row-level-security-off | Row-level security is switched off for a table (Supabase) |
| ✓ [Test](security/python/django/csrf-exempt.md) | 1 of 3 | security/python/django/csrf-exempt | A Django view accepts forms sent from other websites |
| ✓ [Test](security/python/django/debug-mode-on.md) | 1, 2 and 3 of 3 | security/python/django/debug-mode-on | Django's debug mode is switched on in the code |
| ✓ [Test](security/python/eval.md) | 3 of 3 | security/python/eval | Text is run as Python code |
| ✓ [Test](security/python/flask-debug-mode-on.md) | 1 and 2 of 2 | security/python/flask-debug-mode-on | Flask's debug mode is switched on in the code |
| Not tested yet | | security/python/jwt-not-verified | Python reads a login token without checking its signature |
| Not tested yet | | security/python/pickle-from-input | Python loads data from a visitor with pickle |
| ✓ [Test](security/python/shell-command.md) | 1 and 2 of 2 | security/python/shell-command | A Python variable is put into a system command |
| ✓ [Test](security/python/sql-injection.md) | 1 and 2 of 2 | security/python/sql-injection | A Python variable is put directly into an SQL query |
| Not tested yet | | security/python/tls-check-off | Python doesn't check who it is talking to |
| ✓ [Test](security/python/unescaped-output.md) | 1 and 3 of 3 | security/python/unescaped-output | A Python page prints a variable without escaping it (XSS) |
| ✓ [Test](security/python/unsafe-yaml-load.md) | 1 of 3 | security/python/unsafe-yaml-load | Python loads YAML in a way that can run code |
| Not tested yet | | security/python/weak-password-hash | Python saves passwords with md5 or sha1 |
| Not tested yet | | security/redis/open-to-the-network | The Redis server accepts everybody |
| ✓ [Test](security/ruby/rails/sql-injection.md) | 1, 2, 3 and 4 of 4 | security/ruby/rails/sql-injection | A Ruby variable is put directly into an SQL query |
| ✓ [Test](security/ruby/shell-command.md) | 2 and 4 of 4 | security/ruby/shell-command | A Ruby variable is put into a system command |
| ✓ [Test](security/rust/cors-allows-every-website.md) | 1 of 2 | security/rust/cors-allows-every-website | Every website may use this Rust API from a browser |
| Not tested yet | | security/rust/password-with-md5 | Rust saves passwords with md5 or sha1 |
| ✓ [Test](security/rust/shell-command.md) | 1 of 2 | security/rust/shell-command | Rust runs a command through a shell |
| ✓ [Test](security/rust/sql-injection.md) | 2 of 3 | security/rust/sql-injection | A Rust variable is put directly into an SQL query |
| Not tested yet | | security/rust/tauri/no-content-security-policy | Tauri app doesn't limit which scripts can run |
| ✓ [Test](security/rust/tls-check-off.md) | 2 of 2 | security/rust/tls-check-off | Rust doesn't check who it is talking to |
| ✓ [Test](security/rust/unchecked-access.md) | 1 of 2 | security/rust/unchecked-access | Rust code skips a safety check |
| Not tested yet | | security/secrets/ai-service-key | A key for OpenAI or Anthropic is in the code |
| Not tested yet | | security/secrets/aws-access-key | An AWS access key is in the code |
| Not tested yet | | security/secrets/github-token | A GitHub token is in the code |
| Not tested yet | | security/secrets/key-in-code | A secret key is written in the code |
| Not tested yet | | security/secrets/login-token-secret | The secret for login tokens is written in the code |
| Not tested yet | | security/secrets/password-in-address | The address of a database contains its password |
| Not tested yet | | security/secrets/password-in-code | A password is written in the code |
| Not tested yet | | security/secrets/password-in-dockerfile | A password is written into a Docker image |
| Not tested yet | | security/secrets/password-in-settings | A password or key is written in a settings file |
| Not tested yet | | security/secrets/private-key | A private key is in the project |
| Not tested yet | | security/secrets/settings-file-in-git | Git doesn't ignore a settings file with secrets |
| Not tested yet | | security/secrets/stripe-live-key | A secret Stripe key is in the code |
| Not tested yet | | security/swift/sql-injection | A Swift variable is put directly into an SQL query |
| Not tested yet | | security/swift/token-not-encrypted | The iPhone app saves a login token without encryption |

## Changes without an error

Each one ran with the old version, the new version, and the new version with the fix.

| | Entry | What changes |
| --- | --- | --- |
| ✓ [Test](updates/js/nextjs-16/empty-pages.md) | updates/js/nextjs-16/empty-pages | Pages show nothing instead of the value from the address |
| ✓ [Test](updates/js/nextjs-16/empty-sitemap.md) | updates/js/nextjs-16/empty-sitemap | The sitemap has no pages for Google anymore |
| ✓ [Test](updates/js/nextjs-16/no-linter.md) | updates/js/nextjs-16/no-linter | The build no longer stops when the linter finds a mistake |
| ✓ [Test](updates/js/nextjs-16/old-photos.md) | updates/js/nextjs-16/old-photos | A changed photo stays the old one for 4 hours |
| ✓ [Test](updates/js/nextjs-16/photo-quality.md) | updates/js/nextjs-16/photo-quality | Photos are less sharp than your code says |
| ✓ [Test](updates/js/nextjs-16/slow-scroll.md) | updates/js/nextjs-16/slow-scroll | A new page scrolls up slowly instead of starting at the top |
| ✓ [Test](updates/js/tailwind-4/border-color.md) | updates/js/tailwind-4/border-color | Light gray borders are black now |
| ✓ [Test](updates/js/tailwind-4/css-variables.md) | updates/js/tailwind-4/css-variables | Colors and sizes from a CSS variable are gone |
| ✓ [Test](updates/js/tailwind-4/dialog-corner.md) | updates/js/tailwind-4/dialog-corner | A dialog opens in the corner, not in the middle |
| ✓ [Test](updates/js/tailwind-4/focus-ring.md) | updates/js/tailwind-4/focus-ring | The ring around a field is thin and black |
| ✓ [Test](updates/js/tailwind-4/hover-on-phones.md) | updates/js/tailwind-4/hover-on-phones | Buttons that show up on hover are invisible on phones |
| ✓ [Test](updates/js/tailwind-4/small-sizes.md) | updates/js/tailwind-4/small-sizes | Small shadows, round corners and blurs are bigger |
| ✓ [Test](updates/php/laravel-13/cached-models.md) | updates/php/laravel-13/cached-models | A model from the cache is broken on the second request |
| ✓ [Test](updates/php/laravel-13/domain-routes.md) | updates/php/laravel-13/domain-routes | A route for a subdomain takes the place of another page |
| ✓ [Test](updates/php/laravel-13/email-subjects.md) | updates/php/laravel-13/email-subjects | Two emails have an English subject again |
| ✓ [Test](updates/php/laravel-13/logged-out.md) | updates/php/laravel-13/logged-out | Everybody is logged out after the update |
| ✓ [Test](updates/php/laravel-13/nested-scope.md) | updates/php/laravel-13/nested-scope | Deleted or hidden rows show up in a list |

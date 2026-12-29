# What is proven

Each evidence page shows the commands, the real output and the versions of a test on a
real app. "Not tested yet" means that the entry comes from experience or the official
docs. This file is written by `labs/index.sh`.

## Errors

| | Entry | Problem |
| --- | --- | --- |
| Not tested yet | apache/client-denied | Apache does not allow access to the folder |
| Not tested yet | apache/server-name | Apache doesn't know its server name |
| Not tested yet | aws/expired-token | AWS temporary security token has expired |
| Not tested yet | c/header-not-found | The C or C++ compiler cannot find a header |
| Not tested yet | c/segmentation-fault | The program used memory that isn't its own |
| Not tested yet | c/undefined-reference | The C or C++ code of this function is missing |
| Not tested yet | dart/flutter/bloc-not-found | No BlocProvider above this context (Flutter) |
| Not tested yet | dart/flutter/dio-bad-response | The server answered Dio with an error status |
| Not tested yet | dart/flutter/missing-plugin | The native part of a Flutter package is missing |
| Not tested yet | dart/flutter/no-provider-scope | Riverpod has no ProviderScope around the app |
| Not tested yet | dart/flutter/no-route-for-location | go_router has no page for this address (Flutter) |
| ✓ [Evidence](dart/flutter/null-is-not-a-subtype.md) | dart/flutter/null-is-not-a-subtype | A value has another type than your Dart code expects |
| ✓ [Evidence](dart/flutter/overflow.md) | dart/flutter/overflow | A Row or Column holds more than fits (Flutter) |
| Not tested yet | dart/flutter/provider-not-found | No Provider above this widget (Flutter) |
| ✓ [Evidence](dart/flutter/set-state-after-dispose.md) | dart/flutter/set-state-after-dispose | setState ran after the page was closed (Flutter) |
| ✓ [Evidence](dart/flutter/unbounded-height.md) | dart/flutter/unbounded-height | A ListView has no height limit inside a Column (Flutter) |
| ✓ [Evidence](dart/null-check-operator.md) | dart/null-check-operator | A value marked with ! was null |
| ✓ [Evidence](dart/version-solving-failed.md) | dart/version-solving-failed | Dart packages ask for versions that do not fit together |
| ✓ [Evidence](docker/cannot-connect-to-daemon.md) | docker/cannot-connect-to-daemon | Docker isn't running, or you may not use it |
| ✓ [Evidence](docker/exec-not-found.md) | docker/exec-not-found | The container can't find the program it should start |
| ✓ [Evidence](docker/port-already-allocated.md) | docker/port-already-allocated | Another container or program already uses this port |
| Not tested yet | docker/pull-rate-limit | Docker Hub's download limit is reached |
| ✓ [Evidence](dotnet/maui/workload-missing.md) | dotnet/maui/workload-missing | .NET needs an extra part to build this app |
| ✓ [Evidence](dotnet/no-definition.md) | dotnet/no-definition | This C# type doesn't have a method or value with this name |
| ✓ [Evidence](dotnet/null-reference.md) | dotnet/null-reference | .NET code uses an object that is null |
| ✓ [Evidence](dotnet/type-not-found.md) | dotnet/type-not-found | C# doesn't know this type or namespace |
| Not tested yet | git/could-not-resolve-host | Git can't find the server's address |
| ✓ [Evidence](git/divergent-branches.md) | git/divergent-branches | Git doesn't know how to combine your commits with the new ones |
| Not tested yet | git/local-changes-overwritten | Git stopped, because it would overwrite your uncommitted changes |
| Not tested yet | git/not-a-git-repository | This folder doesn't belong to a Git repository |
| Not tested yet | git/permission-denied-publickey | The Git server doesn't accept your SSH key |
| Not tested yet | git/push-rejected-fetch-first | Git won't push because the server has commits you don't have |
| Not tested yet | git/repository-not-found | Git says the repository was not found |
| Not tested yet | git/src-refspec-does-not-match | Git can't push a branch that doesn't exist on your computer |
| Not tested yet | git/unrelated-histories | Git won't join two projects that started separately |
| Not tested yet | github-actions/not-accessible | GitHub Actions token lacks permission for this action |
| Not tested yet | go/all-goroutines-asleep | Every goroutine waits, so the Go program can never go on |
| Not tested yet | go/declared-and-not-used | A Go function has a variable that it doesn't use |
| ✓ [Evidence](go/imported-and-not-used.md) | go/imported-and-not-used | A Go file imports a package that it doesn't use |
| Not tested yet | go/index-out-of-range | Go wants an element that the slice doesn't have |
| ✓ [Evidence](go/missing-go-sum-entry.md) | go/missing-go-sum-entry | go.sum doesn't list a package you use |
| Not tested yet | go/nil-pointer-dereference | Go tried to use a nil pointer |
| Not tested yet | go/undefined | Go doesn't know this name |
| Not tested yet | http/400-bad-request | The server could not read your request (400) |
| Not tested yet | http/401-unauthorized | The server doesn't know who is asking (401) |
| Not tested yet | http/403-forbidden | The server knows you but doesn't allow this (403) |
| Not tested yet | http/404-not-found | The server has nothing at this address (404) |
| Not tested yet | http/405-method-not-allowed | The address exists, but not for this method (405) |
| Not tested yet | http/413-too-large | The request is larger than the server allows (413) |
| Not tested yet | http/415-unsupported-media-type | The server doesn't read this kind of data (415) |
| Not tested yet | http/422-unprocessable-content | The server didn't accept a value you sent (422) |
| Not tested yet | http/429-too-many-requests | The server got too many requests in a short time (429) |
| Not tested yet | http/500-internal-server-error | The server crashed while answering (500) |
| Not tested yet | http/502-bad-gateway | The server in front gets no answer from your app (502) |
| Not tested yet | http/503-service-unavailable | The server cannot answer right now (503) |
| Not tested yet | http/504-gateway-timeout | The server in front waited too long for your app (504) |
| ✓ [Evidence](java/cannot-find-symbol.md) | java/cannot-find-symbol | Java doesn't know a name in your code |
| ✓ [Evidence](java/class-file-version.md) | java/class-file-version | The program needs a newer Java |
| ✓ [Evidence](java/class-not-found.md) | java/class-not-found | Java can't find a class while the program runs |
| ✓ [Evidence](java/null-pointer.md) | java/null-pointer | Java code uses an object that is null |
| ✓ [Evidence](java/spring/bean-cycle.md) | java/spring/bean-cycle | Spring beans depend on each other in a cycle |
| ✓ [Evidence](java/spring/port-already-in-use.md) | java/spring/port-already-in-use | Another program already uses the port of the Spring Boot app |
| Not tested yet | js/angular/inject-context | Angular inject() is called outside an injection context |
| Not tested yet | js/angular/not-a-known-property | Angular doesn't know this property |
| Not tested yet | js/assignment-to-constant | JavaScript cannot reassign a const variable |
| Not tested yet | js/blocked-by-cors | The browser blocks a request to another address (CORS) |
| ✓ [Evidence](js/cannot-read-properties-of-undefined.md) | js/cannot-read-properties-of-undefined | JavaScript code uses a value that isn't there |
| Not tested yet | js/cannot-set-properties-of-null | JavaScript changes an element that isn't on the page |
| Not tested yet | js/failed-to-fetch | The browser got no answer to a request |
| Not tested yet | js/is-not-a-function | JavaScript calls something that isn't a function |
| Not tested yet | js/jest/cannot-find-module | Jest can't find a file that the app does find |
| ✓ [Evidence](js/json-unexpected-token.md) | js/json-unexpected-token | JavaScript got an HTML page and not JSON |
| Not tested yet | js/module-script-is-html | The browser asked for JavaScript and got something else |
| Not tested yet | js/nextjs/prerender-error | Next.js couldn't make this page during the build |
| Not tested yet | js/nextjs/use-search-params | Next.js wants Suspense around useSearchParams |
| Not tested yet | js/no-such-export | The other file doesn't export the name that you import |
| ✓ [Evidence](js/node/address-already-in-use.md) | js/node/address-already-in-use | The port is already used by another program |
| Not tested yet | js/node/address-not-found | Node.js can't find the address of a server |
| ✓ [Evidence](js/node/cannot-find-module.md) | js/node/cannot-find-module | Node.js can't find a package or file |
| Not tested yet | js/node/connection-refused | Node.js can't reach a server, because nothing answers there |
| Not tested yet | js/node/connection-reset | The other side closed the connection |
| Not tested yet | js/node/headers-already-sent | Node.js already sent the HTTP response headers |
| ✓ [Evidence](js/node/heap-out-of-memory.md) | js/node/heap-out-of-memory | Node.js ran out of memory |
| ✓ [Evidence](js/node/import-outside-module.md) | js/node/import-outside-module | A file uses import, but Node.js doesn't read it as a module |
| Not tested yet | js/node/jwt-malformed | The login token (JWT) is missing or isn't a real token |
| Not tested yet | js/node/no-such-file | Node.js doesn't find a file or folder |
| ✓ [Evidence](js/node/openssl-unsupported.md) | js/node/openssl-unsupported | An old build tool doesn't work with this Node.js version |
| Not tested yet | js/node/require-in-module | A file uses require, but Node.js reads it as an ES module |
| Not tested yet | js/node/self-signed-certificate | Node.js doesn't trust the certificate of the server |
| Not tested yet | js/node/unhandled-rejection | Something failed in async code, and nobody caught it |
| ✓ [Evidence](js/npm/ci-needs-lock-file.md) | js/npm/ci-needs-lock-file | npm ci needs a package-lock.json |
| ✓ [Evidence](js/npm/eacces-permission-denied.md) | js/npm/eacces-permission-denied | npm isn't allowed to write to a folder |
| ✓ [Evidence](js/npm/eresolve.md) | js/npm/eresolve | npm packages need different versions of the same package |
| Not tested yet | js/npm/missing-script | npm can't find this script in package.json |
| Not tested yet | js/npm/no-package-json | npm can't find package.json in this folder |
| Not tested yet | js/npm/operation-not-permitted | npm on Windows can't change a file that is in use |
| Not tested yet | js/npm/package-not-found | npm can't find a package with this name |
| Not tested yet | js/npm/unsupported-engine | This npm package needs another version of Node.js |
| Not tested yet | js/npm/version-not-found | npm can't find this version of the package |
| Not tested yet | js/pnpm/no-package-json | pnpm can't find a package.json in this folder |
| Not tested yet | js/prisma/cannot-reach-database | Prisma can't connect to the database server |
| Not tested yet | js/prisma/client-not-initialized | The Prisma client was not generated yet |
| Not tested yet | js/prisma/env-not-found | Prisma can't find the address of your database |
| Not tested yet | js/prisma/unique-constraint | Prisma can't save this value because it already exists |
| Not tested yet | js/react-native/network-request-failed | The phone can't reach the server |
| Not tested yet | js/react-native/unable-to-resolve-module | React Native can't find an imported file or package |
| Not tested yet | js/react/element-type-invalid | React got something that isn't a component |
| Not tested yet | js/react/hooks-order-changed | A React component doesn't call the same hooks each time |
| ✓ [Evidence](js/react/hydration-failed.md) | js/react/hydration-failed | React's first render differs from the HTML of the server |
| Not tested yet | js/react/invalid-hook-call | A React hook is called in the wrong place |
| Not tested yet | js/react/maximum-update-depth | A React effect changes the state again and again |
| Not tested yet | js/react/missing-hook-dependency | This React effect uses a value that isn't in its list |
| Not tested yet | js/react/missing-key | The items of a React list have no key |
| Not tested yet | js/react/object-as-child | React can't show an object as text |
| ✓ [Evidence](js/react/too-many-re-renders.md) | js/react/too-many-re-renders | A React component changes its state on every render |
| Not tested yet | js/svelte/export-let-runes | Svelte runes mode does not allow export let |
| Not tested yet | js/tailwind/class-does-not-exist | Tailwind CSS doesn't know the class in this @apply |
| Not tested yet | js/tailwind/postcss-plugin-moved | Tailwind CSS 4 needs another package for PostCSS |
| Not tested yet | js/tailwind/unknown-utility | Tailwind doesn't know a class used in @apply |
| ✓ [Evidence](js/typescript/argument-not-assignable.md) | js/typescript/argument-not-assignable | TypeScript doesn't accept this value for the function |
| ✓ [Evidence](js/typescript/cannot-find-module.md) | js/typescript/cannot-find-module | TypeScript cannot resolve an imported module |
| ✓ [Evidence](js/typescript/cannot-find-name.md) | js/typescript/cannot-find-name | TypeScript doesn't know this name |
| ✓ [Evidence](js/typescript/implicitly-any.md) | js/typescript/implicitly-any | TypeScript doesn't know the type of this parameter |
| ✓ [Evidence](js/typescript/no-overload.md) | js/typescript/no-overload | TypeScript found no form of the function that fits |
| ✓ [Evidence](js/typescript/possibly-undefined.md) | js/typescript/possibly-undefined | TypeScript says that a value can be undefined or null |
| ✓ [Evidence](js/typescript/property-does-not-exist.md) | js/typescript/property-does-not-exist | TypeScript doesn't know this field on the type |
| ✓ [Evidence](js/typescript/property-missing.md) | js/typescript/property-missing | TypeScript misses a value that this type needs |
| ✓ [Evidence](js/typescript/type-not-assignable.md) | js/typescript/type-not-assignable | TypeScript expected another type for this value |
| ✓ [Evidence](js/typescript/unknown-property.md) | js/typescript/unknown-property | TypeScript doesn't know this option in the object |
| Not tested yet | js/unexpected-end-of-json | The JSON text is empty or stops too early |
| Not tested yet | js/variable-is-not-defined | JavaScript doesn't know this name |
| Not tested yet | js/vite/failed-to-resolve-import | Vite can't find a file or package that the code imports |
| Not tested yet | js/vite/import-analysis | Vite found JSX in a .js file |
| Not tested yet | js/vite/not-exported | Vite found no export with this name in the file |
| Not tested yet | js/vue/injection-not-found | Vue cannot find the value you inject |
| Not tested yet | js/vue/property-not-defined | The Vue template uses a name that does not exist |
| Not tested yet | js/vue/readonly-prop | A Vue component tries to change its own prop |
| Not tested yet | js/vue/unknown-component | Vue doesn't know this component |
| Not tested yet | js/webpack/module-not-found | webpack or Next.js can't find an imported file |
| Not tested yet | js/window-is-not-defined | The code uses the browser, but runs on the server |
| Not tested yet | kotlin/lateinit-not-initialized | Kotlin used a lateinit variable before it had a value |
| Not tested yet | kubernetes/image-pull | Kubernetes cannot pull the container image |
| Not tested yet | kubernetes/oomkilled | Kubernetes killed the container for using too much memory |
| Not tested yet | linux/dpkg-lock | apt or dpkg is already running |
| Not tested yet | macos/launchctl-load-failed | launchctl can't load a service |
| Not tested yet | mongodb/buffering-timed-out | Mongoose waited for a connection to MongoDB that never came |
| Not tested yet | mongodb/cast-to-objectid-failed | Mongoose got a text that isn't a MongoDB ID |
| Not tested yet | mongodb/duplicate-key | MongoDB already has a document with this value |
| Not tested yet | mysql/access-denied | MySQL refused the user name or password (1045) |
| Not tested yet | mysql/cannot-connect-through-socket | MySQL isn't running, or it runs in Docker |
| Not tested yet | mysql/column-cannot-be-null | MySQL got an empty value for a column that needs one |
| Not tested yet | mysql/foreign-key-fails | A foreign key stops the change (MySQL) |
| Not tested yet | mysql/lock-wait-timeout | Another transaction holds the row too long (MySQL 1205) |
| Not tested yet | mysql/no-default-value | MySQL needs a value for this column |
| Not tested yet | mysql/only-full-group-by | A selected column is not part of GROUP BY (MySQL 1055) |
| Not tested yet | mysql/syntax-error | MySQL could not read your SQL (1064) |
| Not tested yet | mysql/table-already-exists | This MySQL table is already there |
| Not tested yet | mysql/unknown-column | MySQL doesn't know this column |
| Not tested yet | mysql/unknown-database | MySQL has no database with this name |
| ✓ [Evidence](nginx/arguments.md) | nginx/arguments | An nginx setting has too many or too few values |
| ✓ [Evidence](nginx/bind.md) | nginx/bind | nginx can't listen on this address |
| ✓ [Evidence](nginx/directive-not-allowed.md) | nginx/directive-not-allowed | A line of the nginx settings is at the wrong place |
| ✓ [Evidence](nginx/host-not-found-in-upstream.md) | nginx/host-not-found-in-upstream | nginx doesn't find the server that it should pass requests to |
| ✓ [Evidence](nginx/no-such-file.md) | nginx/no-such-file | nginx doesn't find a file |
| ✓ [Evidence](nginx/unknown-directive.md) | nginx/unknown-directive | nginx doesn't know a word in its settings |
| ✓ [Evidence](php/allowed-memory-size-exhausted.md) | php/allowed-memory-size-exhausted | PHP used all the memory it is allowed |
| Not tested yet | php/array-to-string | PHP can't print a list as text |
| Not tested yet | php/call-on-null | PHP calls a function on something that is empty |
| Not tested yet | php/cannot-redeclare | PHP function is defined twice |
| ✓ [Evidence](php/composer/requirements-could-not-be-resolved.md) | php/composer/requirements-could-not-be-resolved | Composer can't find versions that work together |
| Not tested yet | php/connection-actively-refused | No database is running at this address on Windows |
| ✓ [Evidence](php/could-not-find-driver.md) | php/could-not-find-driver | PHP is missing the database extension |
| Not tested yet | php/failed-opening-required | PHP can't open a required file |
| Not tested yet | php/foreach-not-an-array | PHP foreach got something that isn't a list |
| ✓ [Evidence](php/headers-already-sent.md) | php/headers-already-sent | PHP printed something before it sent the headers |
| Not tested yet | php/laravel/bootstrap-cache | Laravel can't write into bootstrap/cache |
| ✓ [Evidence](php/laravel/class-not-found.md) | php/laravel/class-not-found | PHP can't find a class that the code uses |
| ✓ [Evidence](php/laravel/csrf-token-mismatch.md) | php/laravel/csrf-token-mismatch | Laravel didn't get a valid CSRF token |
| ✓ [Evidence](php/laravel/mass-assignment.md) | php/laravel/mass-assignment | Laravel blocked filling a model field |
| ✓ [Evidence](php/laravel/missing-app-key.md) | php/laravel/missing-app-key | Laravel has no application key |
| ✓ [Evidence](php/laravel/route-not-defined.md) | php/laravel/route-not-defined | A named route doesn't exist |
| ✓ [Evidence](php/laravel/sqlstate-1045-access-denied.md) | php/laravel/sqlstate-1045-access-denied | The database rejected the username or password |
| ✓ [Evidence](php/laravel/sqlstate-1062-duplicate-entry.md) | php/laravel/sqlstate-1062-duplicate-entry | The database already has a row with this value |
| ✓ [Evidence](php/laravel/sqlstate-2002-connection-refused.md) | php/laravel/sqlstate-2002-connection-refused | Laravel can't reach the database server |
| ✓ [Evidence](php/laravel/storage-not-writable.md) | php/laravel/storage-not-writable | Laravel isn't allowed to write its log file |
| ✓ [Evidence](php/laravel/table-not-found.md) | php/laravel/table-not-found | Laravel can't find a database table |
| ✓ [Evidence](php/laravel/target-class-does-not-exist.md) | php/laravel/target-class-does-not-exist | Laravel can't find a class it needs to create |
| Not tested yet | php/laravel/valid-cache-path | Laravel misses the folder for its finished pages |
| Not tested yet | php/laravel/view-not-found | Laravel can't find a view |
| ✓ [Evidence](php/laravel/vite-manifest-not-found.md) | php/laravel/vite-manifest-not-found | Laravel can't find the built CSS and JavaScript |
| Not tested yet | php/maximum-execution-time | The PHP script took too long |
| Not tested yet | php/undefined-array-key | PHP can't find this key in the array |
| Not tested yet | php/undefined-constant | PHP constant isn't defined |
| Not tested yet | php/undefined-function | PHP doesn't know this function |
| Not tested yet | php/undefined-variable | PHP variable has no value here |
| Not tested yet | php/unexpected-end-of-file | PHP reached the end of the file too early |
| Not tested yet | php/unexpected-token | PHP found something it didn't expect in the code |
| Not tested yet | php/unsupported-operand-types | PHP can't do math with these two types |
| ✓ [Evidence](postgres/column-does-not-exist.md) | postgres/column-does-not-exist | PostgreSQL can't find a column |
| Not tested yet | postgres/database-does-not-exist | PostgreSQL has no database with this name |
| ✓ [Evidence](postgres/duplicate-key.md) | postgres/duplicate-key | This value is already in the PostgreSQL table |
| Not tested yet | postgres/host-not-found | PostgreSQL's address has a host name that nobody knows |
| ✓ [Evidence](postgres/password-authentication-failed.md) | postgres/password-authentication-failed | PostgreSQL rejected the username or password |
| ✓ [Evidence](postgres/relation-does-not-exist.md) | postgres/relation-does-not-exist | PostgreSQL can't find a table |
| Not tested yet | postgres/role-does-not-exist | PostgreSQL doesn't have a user with this name |
| ✓ [Evidence](postgres/row-level-security.md) | postgres/row-level-security | A PostgreSQL rule doesn't allow this row |
| Not tested yet | postgres/syntax-error | PostgreSQL can't understand this SQL query |
| ✓ [Evidence](postgres/too-many-clients.md) | postgres/too-many-clients | PostgreSQL has no free connection left |
| ✓ [Evidence](postgres/transaction-aborted.md) | postgres/transaction-aborted | An earlier command in this PostgreSQL transaction failed |
| Not tested yet | powershell/argument-null | PowerShell got an empty value for a parameter |
| Not tested yet | powershell/null-array | PowerShell can't index into an empty variable |
| Not tested yet | powershell/null-valued-expression | PowerShell can't call a method on an empty value |
| Not tested yet | python/address-in-use | Another program already uses this port (Python) |
| Not tested yet | python/argument-missing | Python call is missing an argument |
| ✓ [Evidence](python/cannot-import-name.md) | python/cannot-import-name | This Python module doesn't have the name that you import |
| ✓ [Evidence](python/circular-import.md) | python/circular-import | Two Python files import each other |
| Not tested yet | python/connection-refused | Python connection refused by the server |
| Not tested yet | python/division-by-zero | Python tried to divide by zero |
| Not tested yet | python/django/cannot-resolve-keyword | Django can't find this field on the model |
| Not tested yet | python/django/csrf | Django blocked a form because of its CSRF check |
| ✓ [Evidence](python/django/disallowed-host.md) | python/django/disallowed-host | Django doesn't accept this host name |
| Not tested yet | python/django/does-not-exist | Django found no entry in the database for get() |
| Not tested yet | python/django/improperly-configured | Django code runs without the settings of the project |
| Not tested yet | python/django/invalid-block-tag | Django doesn't know this tag in the template |
| Not tested yet | python/django/no-reverse-match | Django can't find a URL with this name |
| ✓ [Evidence](python/django/no-such-table.md) | python/django/no-such-table | Django can't find a database table |
| Not tested yet | python/django/not-null | Django saved an entry without a value that it needs |
| Not tested yet | python/django/template-missing | Django can't find this HTML template |
| ✓ [Evidence](python/expected-indented-block.md) | python/expected-indented-block | Python expects spaces at the start of a line |
| ✓ [Evidence](python/externally-managed-environment.md) | python/externally-managed-environment | pip may not change the system's Python |
| Not tested yet | python/fastapi/bcrypt-version | This passlib version is too old for your bcrypt |
| Not tested yet | python/fastapi/could-not-import-module | Uvicorn can't import your app's file |
| Not tested yet | python/fastapi/python-multipart | FastAPI needs python-multipart for form data |
| Not tested yet | python/fastapi/response-validation | The answer of your FastAPI function doesn't fit its model |
| ✓ [Evidence](python/file-not-found.md) | python/file-not-found | Python can't find a file or folder |
| Not tested yet | python/file-shadows-module | Your Python file has the same name as a module |
| Not tested yet | python/flask/cannot-build-url | Flask can't make an address for this name |
| Not tested yet | python/flask/no-secret-key | Flask has no secret key for sessions |
| Not tested yet | python/flask/outside-app-context | Flask code runs outside the application context |
| Not tested yet | python/flask/template-not-found | Flask can't find this HTML template |
| ✓ [Evidence](python/invalid-literal-for-int.md) | python/invalid-literal-for-int | Python can't turn this text into a whole number |
| Not tested yet | python/invalid-syntax | Python can't understand this line |
| ✓ [Evidence](python/json-expecting-value.md) | python/json-expecting-value | Python got something that isn't JSON |
| ✓ [Evidence](python/key-error.md) | python/key-error | Python can't find this key in a dictionary |
| Not tested yet | python/list-index | Python list has no element at this position |
| ✓ [Evidence](python/module-has-no-attribute.md) | python/module-has-no-attribute | This Python module doesn't have what you use from it |
| ✓ [Evidence](python/module-not-found.md) | python/module-not-found | Python can't find a package |
| ✓ [Evidence](python/name-not-defined.md) | python/name-not-defined | Python doesn't know this name |
| ✓ [Evidence](python/no-attribute.md) | python/no-attribute | This Python value has another type than you think |
| ✓ [Evidence](python/none-not-subscriptable.md) | python/none-not-subscriptable | Python tried to index a None value |
| ✓ [Evidence](python/not-callable.md) | python/not-callable | Python can't call this value like a function |
| Not tested yet | python/not-enough-values | Python got fewer values than names |
| ✓ [Evidence](python/not-iterable.md) | python/not-iterable | Python can't go through this value like a list |
| ✓ [Evidence](python/not-json-serializable.md) | python/not-json-serializable | Python can't turn this value into JSON |
| Not tested yet | python/not-supported-between | Python can't compare these two types |
| Not tested yet | python/pandas/key-error | pandas can't find this column in the table |
| Not tested yet | python/pandas/setting-with-copy | pandas may be changing a copy of your data |
| Not tested yet | python/pandas/tokenizing-data | pandas found a row with the wrong number of columns |
| Not tested yet | python/pandas/truth-value-ambiguous | pandas cannot use a whole column as True or False |
| Not tested yet | python/permission-denied | Python isn't allowed to open this file |
| Not tested yet | python/pip/dependency-conflict | pip installed a version that another package doesn't want |
| Not tested yet | python/pip/failed-building-wheel | pip can't build this package on your computer |
| Not tested yet | python/pip/no-matching-version | pip can't find a version of this package for you |
| Not tested yet | python/pydantic/basesettings-moved | BaseSettings is now in another package |
| Not tested yet | python/pydantic/field-required | Pydantic didn't get a value that the model needs |
| ✓ [Evidence](python/recursion-depth.md) | python/recursion-depth | A Python function calls itself too many times |
| Not tested yet | python/requests-max-retries | Python requests couldn't connect to the server |
| Not tested yet | python/sqlalchemy/detached-instance | SQLAlchemy object used after its session closed |
| Not tested yet | python/sqlalchemy/pool-limit | SQLAlchemy has no free database connection left |
| Not tested yet | python/string-to-float | Python can't turn this text into a number |
| Not tested yet | python/unexpected-keyword | Python function doesn't know this argument name |
| ✓ [Evidence](python/unicode-decode.md) | python/unicode-decode | Python couldn't read a file as UTF-8 |
| Not tested yet | python/unsupported-operand | Python can't use this operator on these types |
| ✓ [Evidence](python/variable-before-assignment.md) | python/variable-before-assignment | A Python function uses its variable before it has a value |
| Not tested yet | redis/misconf-cannot-save | Redis can't save its data to the disk |
| Not tested yet | redis/noauth | Redis needs a password |
| Not tested yet | redis/wrongtype | This Redis key holds another kind of value |
| ✓ [Evidence](ruby/rails/no-route-matches.md) | ruby/rails/no-route-matches | Rails has no route for this address |
| ✓ [Evidence](ruby/rails/pending-migration.md) | ruby/rails/pending-migration | Rails has database changes that didn't run yet |
| ✓ [Evidence](ruby/rails/uninitialized-constant.md) | ruby/rails/uninitialized-constant | Ruby on Rails can't find a class or module |
| ✓ [Evidence](ruby/undefined-method-nil.md) | ruby/undefined-method-nil | Ruby calls a method on nil |
| ✓ [Evidence](rust/already-borrowed-as-immutable.md) | rust/already-borrowed-as-immutable | Rust code changes a value that is still borrowed |
| Not tested yet | rust/borrow-of-moved-value | Rust value was used after it was moved |
| Not tested yet | rust/does-not-implement-display | Rust doesn't know how to print this type |
| Not tested yet | rust/mismatched-types | Rust needs another type here |
| Not tested yet | rust/missing-lifetime | Rust doesn't know how long a borrowed value lives |
| Not tested yet | rust/trait-bound | This Rust type can't do what the function needs |
| Not tested yet | rust/unwrap-on-none | Rust code expects a value, but there is none |
| Not tested yet | shell/bad-interpreter-crlf | The script has Windows line endings |
| Not tested yet | shell/unbound-variable | The script uses a variable that is not set |
| Not tested yet | shell/unexpected-end-of-file | Bash reached the end of the script too early |
| Not tested yet | shell/unexpected-operator | The shell does not know == inside [ ] |
| Not tested yet | solidity/compiler-version | The pragma line doesn't allow this compiler |
| Not tested yet | solidity/expected-semicolon | Solidity expects a missing semicolon |
| Not tested yet | solidity/undeclared-identifier | Solidity does not know a name you use |
| ✓ [Evidence](sqlite/database-is-locked.md) | sqlite/database-is-locked | Another connection is writing to the SQLite database |
| ✓ [Evidence](sqlite/no-such-table.md) | sqlite/no-such-table | SQLite can't find the table |
| ✓ [Evidence](sqlite/readonly-database.md) | sqlite/readonly-database | SQLite may not write to the database file |
| Not tested yet | terraform/undeclared-resource | Terraform cannot find the referenced resource |
| Not tested yet | unity/missing-reference | Unity code uses an object that was already destroyed |
| Not tested yet | unity/unassigned-reference | A field in the Unity Inspector is empty |

## Security checks

| | Check | Problem |
| --- | --- | --- |
| ✓ [Evidence](security/csharp/sql-injection.md) | csharp/sql-injection | A C# variable is put directly into an SQL query |
| ✓ [Evidence](security/csharp/tls-check-off.md) | csharp/tls-check-off | C# doesn't check who it is talking to |
| ✓ [Evidence](security/csharp/unescaped-output.md) | csharp/unescaped-output | An ASP.NET page prints a variable as HTML without escaping it (XSS) |
| Not tested yet | dart/flutter/token-not-encrypted | The Flutter app saves a login token without encryption |
| Not tested yet | dart/sql-injection | A Dart variable is put directly into an SQL query |
| Not tested yet | dart/tls-check-off | Dart doesn't check who it is talking to |
| Not tested yet | firebase/realtime-database-open | Everybody can change this Firebase Realtime Database |
| Not tested yet | firebase/rules-open-for-everybody | Everybody can change this Firebase database or its files |
| ✓ [Evidence](security/go/file-path-from-request.md) | go/file-path-from-request | A visitor may be able to choose which file Go opens |
| ✓ [Evidence](security/go/shell-command.md) | go/shell-command | A Go variable is put into a shell command |
| ✓ [Evidence](security/go/sql-injection.md) | go/sql-injection | A Go variable is put directly into an SQL query |
| ✓ [Evidence](security/go/tls-check-off.md) | go/tls-check-off | Go doesn't check who it is talking to |
| ✓ [Evidence](security/go/unescaped-output.md) | go/unescaped-output | Go prints a variable as HTML without escaping it (XSS) |
| ✓ [Evidence](security/java/shell-command.md) | java/shell-command | A Java variable is put into a system command |
| ✓ [Evidence](security/java/sql-injection.md) | java/sql-injection | A Java variable is put directly into an SQL query |
| ✓ [Evidence](security/java/unsafe-deserialization.md) | java/unsafe-deserialization | Java turns data from a visitor into objects |
| Not tested yet | js/angular/unescaped-html | An Angular app switches the protection against foreign HTML off (XSS) |
| ✓ [Evidence](security/js/node/address-from-request.md) | js/node/address-from-request | A visitor may choose which address Node.js opens (SSRF) |
| Not tested yet | js/node/cookie-readable-by-scripts | Scripts in the browser can read this cookie |
| Not tested yet | js/node/cors-allows-every-website | Every website may use this API in the visitor's name |
| ✓ [Evidence](security/js/node/database-filter-from-request.md) | js/node/database-filter-from-request | A visitor may be able to change a MongoDB filter (NoSQL injection) |
| ✓ [Evidence](security/js/node/eval.md) | js/node/eval | Text is run as JavaScript code |
| ✓ [Evidence](security/js/node/file-path-from-request.md) | js/node/file-path-from-request | A visitor may be able to choose which file Node.js opens |
| ✓ [Evidence](security/js/node/login-token-not-checked.md) | js/node/login-token-not-checked | Node.js reads a login token without checking its signature |
| Not tested yet | js/node/redirect-from-request | An Express redirect goes to an address from the request |
| ✓ [Evidence](security/js/node/shell-command.md) | js/node/shell-command | A JavaScript variable is put into a system command |
| ✓ [Evidence](security/js/node/sql-injection.md) | js/node/sql-injection | A JavaScript variable is put directly into an SQL query |
| ✓ [Evidence](security/js/node/tls-check-off.md) | js/node/tls-check-off | Node.js doesn't check who it is talking to |
| ✓ [Evidence](security/js/predictable-token.md) | js/predictable-token | JavaScript makes a password or token with Math.random |
| Not tested yet | js/react-native/token-not-encrypted | The React Native app saves a login token without encryption |
| ✓ [Evidence](security/js/react/unescaped-html.md) | js/react/unescaped-html | A React component prints HTML without escaping it (XSS) |
| Not tested yet | js/svelte/unescaped-html | A Svelte page prints a variable as HTML without escaping it (XSS) |
| Not tested yet | js/unescaped-html | JavaScript puts a variable into the page as HTML (XSS) |
| Not tested yet | js/vue/unescaped-html | A Vue page prints a variable as HTML without escaping it (XSS) |
| Not tested yet | kotlin/android/unencrypted-traffic | The Android app may send data without encryption |
| Not tested yet | kotlin/sql-injection | A Kotlin variable is put directly into an SQL query |
| Not tested yet | mongodb/tls-check-off | The app doesn't check who its MongoDB server is |
| Not tested yet | mysql/empty-root-password | The MySQL server in Docker has no root password |
| Not tested yet | php/file-from-input | The visitor chooses which PHP file is loaded |
| Not tested yet | php/laravel/debug-mode-in-production | Debug mode is on in the settings for the public website |
| ✓ [Evidence](security/php/laravel/debug-mode-on.md) | php/laravel/debug-mode-on | Laravel's debug mode is switched on in the code |
| ✓ [Evidence](security/php/laravel/mass-assignment.md) | php/laravel/mass-assignment | Visitors may be able to set every field of a model |
| ✓ [Evidence](security/php/laravel/unescaped-output.md) | php/laravel/unescaped-output | A Blade page prints a variable without escaping it (XSS) |
| Not tested yet | php/password-with-md5 | PHP saves passwords with md5 or sha1 |
| ✓ [Evidence](security/php/redirect-from-request.md) | php/redirect-from-request | PHP sends people to an address from the request |
| ✓ [Evidence](security/php/shell-command.md) | php/shell-command | A PHP variable is put into a system command |
| ✓ [Evidence](security/php/sql-injection.md) | php/sql-injection | A variable is put directly into an SQL query |
| Not tested yet | php/tls-check-off | PHP doesn't check who it is talking to |
| ✓ [Evidence](security/php/unescaped-output.md) | php/unescaped-output | A PHP page prints a visitor's input without escaping it (XSS) |
| Not tested yet | php/unserialize-input | PHP turns input from a visitor into objects |
| ✓ [Evidence](security/php/upload-keeps-name.md) | php/upload-keeps-name | PHP saves an uploaded file under the name from the visitor |
| Not tested yet | postgres/login-without-password | PostgreSQL lets everybody in without a password |
| Not tested yet | postgres/row-level-security-off | Row-level security is switched off for a table (Supabase) |
| ✓ [Evidence](security/python/django/csrf-exempt.md) | python/django/csrf-exempt | A Django view accepts forms sent from other websites |
| ✓ [Evidence](security/python/django/debug-mode-on.md) | python/django/debug-mode-on | Django's debug mode is switched on in the code |
| ✓ [Evidence](security/python/eval.md) | python/eval | Text is run as Python code |
| ✓ [Evidence](security/python/flask-debug-mode-on.md) | python/flask-debug-mode-on | Flask's debug mode is switched on in the code |
| Not tested yet | python/jwt-not-verified | Python reads a login token without checking its signature |
| Not tested yet | python/pickle-from-input | Python loads data from a visitor with pickle |
| ✓ [Evidence](security/python/shell-command.md) | python/shell-command | A Python variable is put into a system command |
| ✓ [Evidence](security/python/sql-injection.md) | python/sql-injection | A Python variable is put directly into an SQL query |
| Not tested yet | python/tls-check-off | Python doesn't check who it is talking to |
| ✓ [Evidence](security/python/unescaped-output.md) | python/unescaped-output | A Python page prints a variable without escaping it (XSS) |
| ✓ [Evidence](security/python/unsafe-yaml-load.md) | python/unsafe-yaml-load | Python loads YAML in a way that can run code |
| Not tested yet | python/weak-password-hash | Python saves passwords with md5 or sha1 |
| Not tested yet | redis/open-to-the-network | The Redis server accepts everybody |
| ✓ [Evidence](security/ruby/rails/sql-injection.md) | ruby/rails/sql-injection | A Ruby variable is put directly into an SQL query |
| ✓ [Evidence](security/ruby/shell-command.md) | ruby/shell-command | A Ruby variable is put into a system command |
| ✓ [Evidence](security/rust/cors-allows-every-website.md) | rust/cors-allows-every-website | Every website may use this Rust API from a browser |
| Not tested yet | rust/password-with-md5 | Rust saves passwords with md5 or sha1 |
| ✓ [Evidence](security/rust/shell-command.md) | rust/shell-command | Rust runs a command through a shell |
| ✓ [Evidence](security/rust/sql-injection.md) | rust/sql-injection | A Rust variable is put directly into an SQL query |
| Not tested yet | rust/tauri/no-content-security-policy | Tauri app doesn't limit which scripts can run |
| ✓ [Evidence](security/rust/tls-check-off.md) | rust/tls-check-off | Rust doesn't check who it is talking to |
| ✓ [Evidence](security/rust/unchecked-access.md) | rust/unchecked-access | Rust code skips a safety check |
| Not tested yet | secrets/ai-service-key | A key for OpenAI or Anthropic is in the code |
| Not tested yet | secrets/aws-access-key | An AWS access key is in the code |
| Not tested yet | secrets/github-token | A GitHub token is in the code |
| Not tested yet | secrets/key-in-code | A secret key is written in the code |
| Not tested yet | secrets/login-token-secret | The secret for login tokens is written in the code |
| Not tested yet | secrets/password-in-address | The address of a database contains its password |
| Not tested yet | secrets/password-in-code | A password is written in the code |
| Not tested yet | secrets/password-in-dockerfile | A password is written into a Docker image |
| Not tested yet | secrets/password-in-settings | A password or key is written in a settings file |
| Not tested yet | secrets/private-key | A private key is in the project |
| Not tested yet | secrets/settings-file-in-git | Git doesn't ignore a settings file with secrets |
| Not tested yet | secrets/stripe-live-key | A secret Stripe key is in the code |
| Not tested yet | swift/sql-injection | A Swift variable is put directly into an SQL query |
| Not tested yet | swift/token-not-encrypted | The iPhone app saves a login token without encryption |

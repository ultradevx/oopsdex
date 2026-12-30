# Composer can't find versions that work together

Tested on 2026-12-30 with Laravel 13.50.0, PHP 8.5.4, php-http/guzzle7-adapter 1.1.0.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
# The package needs Guzzle 7, but a new project has Guzzle 8.
composer show guzzlehttp/guzzle --no-ansi | grep '^versions.* 8\.'
````

## 2. Run the app
````sh
if [ ! -d vendor/php-http/guzzle7-adapter ]; then
  composer require php-http/guzzle7-adapter --no-ansi
fi
php artisan tinker --execute='echo "Ready: ", get_class(new Http\Adapter\Guzzle7\Client);'
````

It fails with the real error:
````text
./composer.json has been updated
Running composer update php-http/guzzle7-adapter
Loading composer repositories with package information
Updating dependencies
Your requirements could not be resolved to an installable set of packages.
  Problem 1
    - Root composer.json requires php-http/guzzle7-adapter * -> satisfiable by php-http/guzzle7-adapter[0.1.0, 0.1.1, 1.0.0, 1.1.0].
    - php-http/guzzle7-adapter 0.1.0 requires php ^7.2 -> your php version (8.5.4) does not satisfy that requirement.
    - php-http/guzzle7-adapter[0.1.1, 1.0.0, ..., 1.1.0] require guzzlehttp/guzzle ^7.0 -> found guzzlehttp/guzzle[7.0.0, ..., 7.19.2] but the package is fixed to 8.9.1 (lock file version) by a partial update and that ve
Use the option --with-all-dependencies (-W) to allow upgrades, downgrades and removals for packages currently locked to specific versions.
::error ::Your requirements could not be resolved to an installable set of packages.%0A%0A  Problem 1%0A    - Root composer.json requires php-http/guzzle7-adapter * -> satisfiable by php-http/guzzle7-adapter[0.1.0, 0.1.1
You can also try re-running composer require with an explicit version constraint, e.g. "composer require php-http/guzzle7-adapter:*" to figure out if any version is installable, or "composer require php-http/guzzle7-adap
Installation failed, reverting ./composer.json and ./composer.lock to their original content.
````

## 3. What Oopsdex says
````text
❌ Composer can't find versions that work together
   Your requirements could not be resolved to an installable set of packages.
````

## 4. Steps 2 and 3 of the fix

> 2. Ask what blocks another version of a package that you have:
>    `composer why-not vendor/package 2.0`
>    It doesn't know a package that isn't in your project yet.

> 3. If other packages have to move too:
>    `composer require vendor/package --with-all-dependencies`

````sh
# It names what has to move too. It ends with 1 when it finds something.
composer why-not guzzlehttp/guzzle 7.10 --no-ansi | tee why-not.txt || true
grep 'guzzlehttp/promises' why-not.txt
composer require php-http/guzzle7-adapter --with-all-dependencies
````

Ran with Laravel 13.50.0, PHP 8.5.4, php-http/guzzle7-adapter 1.1.0.
The error is gone:
````text
Ready: Http\Adapter\Guzzle7\Client
````

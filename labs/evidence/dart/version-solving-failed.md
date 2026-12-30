# Dart packages ask for versions that do not fit together

Tested on 2026-12-30 with Flutter 3.50.4, Dart 3.14.4.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
# A version that doesn't exist
sed -i 's/^dependencies:/&\n  http: ^999.0.0/' pubspec.yaml
````

## 2. Run the app
````sh
flutter pub get
````

It fails with the real error:
````text
Resolving dependencies...
Because shop depends on http ^999.0.0 which doesn't match any versions, version solving failed.
You can try the following suggestion to make the pubspec resolve:
* Consider downgrading your constraint on http: flutter pub add http:^1.7.0
Failed to update packages.
````

## 3. What Oopsdex says
````text
❌ Dart packages ask for versions that do not fit together
   version solving failed.
````

## 4. Step 2 of the fix

> 2. Change the version of that package in `pubspec.yaml`, for example to `any`, then run
>    `dart pub get` again.

````sh
sed -i 's/http: ^999.0.0/http: any/' pubspec.yaml
````

Ran with Flutter 3.50.4, Dart 3.14.4.
The error is gone:
````text
Resolving dependencies...
Downloading packages...
+ http 1.7.0
+ http_parser 4.1.3
  material_color_utilities 0.13.0 (0.13.1 available)
  test_api 0.7.14 (0.7.16 available)
+ typed_data 1.4.0
  vector_math 2.4.3 (2.4.4 available)
+ web 1.1.2
Changed 4 dependencies!
3 packages have newer versions incompatible with dependency constraints.
Try `flutter pub outdated` for more information.
````

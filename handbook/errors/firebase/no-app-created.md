---
title: Your code uses Firebase before it was started
match:
  - 'No Firebase App ''[^''\n]+'' has been created'
  - 'The default Firebase app does not exist'
example:
  - 'FirebaseError: Firebase: No Firebase App ''[DEFAULT]'' has been created - call initializeApp() first (app/no-app).'
  - '[core/no-app] No Firebase App ''[DEFAULT]'' has been created - call Firebase.initializeApp()'
  - 'Error: The default Firebase app does not exist. Make sure you call initializeApp() before using any of the Firebase services.'
links:
  - https://firebase.google.com/docs/web/setup
  - https://firebase.google.com/docs/flutter/setup
---

## Cause
`getAuth()`, `getFirestore()` and the others need an app, and `initializeApp()` makes it.
In JavaScript, all `import` files run first, so another file can be too early.

## Fix
1. In JavaScript, start Firebase in one file, and make everything there:
   ```js
   // firebase.js
   export const app = initializeApp(firebaseConfig)
   export const auth = getAuth(app)
   export const db = getFirestore(app)
   ```
2. In all other files, take them from there: `import { db } from './firebase.js'`
3. In Flutter, wait for Firebase before `runApp()`. `flutterfire configure` makes the file
   `firebase_options.dart`:
   ```dart
   Future<void> main() async {
     WidgetsFlutterBinding.ensureInitialized();
     await Firebase.initializeApp(options: DefaultFirebaseOptions.currentPlatform);
     runApp(const MyApp());
   }
   ```
4. If another name than `[DEFAULT]` is in the message, start that app too:
   `initializeApp(config, 'admin')`
5. Still there? See if Firebase is installed twice: `npm ls @firebase/app`

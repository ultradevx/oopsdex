---
title: The rules of your Firestore database don't allow this
match:
  - 'FirebaseError: .*Missing or insufficient permissions'
  - 'PERMISSION_DENIED: Missing or insufficient permissions'
  - 'FirebaseError: \[code=permission-denied\]'
example:
  - 'FirebaseError: Missing or insufficient permissions.'
  - 'FirebaseError: [code=permission-denied]: Missing or insufficient permissions.'
  - 'Error: 7 PERMISSION_DENIED: Missing or insufficient permissions.'
links:
  - https://firebase.google.com/docs/firestore/security/get-started
  - https://firebase.google.com/docs/firestore/security/rules-query
---

## Cause
Firestore checks each request with your rules, and no rule allowed this one. Often the app
asks before the login is finished, or it asks for more than the rules allow.

## Fix
1. Wait for the login, and only then ask the database:
   ```js
   onAuthStateChanged(auth, (user) => {
     if (user) loadOrders(user.uid)
   })
   ```
2. Rules don't filter. If people may only read their own orders, ask only for those:
   `query(collection(db, 'orders'), where('uid', '==', user.uid))`
3. Look at the rules in the Firebase console. Each collection needs a rule. `read` alone
   doesn't allow writing:
   ```
   match /orders/{id} {
     allow read: if request.auth != null
       && resource.data.uid == request.auth.uid;
     allow create: if request.auth != null
       && request.resource.data.uid == request.auth.uid;
   }
   ```
4. With a rule like this one, a document that doesn't exist gives the same error.
5. Never use `allow read, write: if true;`. Then everybody can read and delete your data.
6. On your own server with `firebase-admin`, the rules don't count. There, the service
   account needs the role "Cloud Datastore User" in the Google Cloud console.

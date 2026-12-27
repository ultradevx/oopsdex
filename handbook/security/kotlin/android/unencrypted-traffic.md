---
title: The Android app may send data without encryption
files: 'AndroidManifest.xml'
match: 'android:usesCleartextTraffic\s*=\s*"true"'
except: 'tools:targetApi="28" tools:ignore="GoogleAppIndexingWarning"'
unsafe:
  - '<application android:usesCleartextTraffic="true">'
  - 'android:usesCleartextTraffic="true"'
safe:
  - '<application android:usesCleartextTraffic="false">'
  - '<application android:usesCleartextTraffic="true" tools:targetApi="28" tools:ignore="GoogleAppIndexingWarning"/>'
  - 'android:networkSecurityConfig="@xml/network_security_config"'
links:
  - https://developer.android.com/privacy-and-security/risks/cleartext-communications
  - https://developer.android.com/privacy-and-security/security-config
---

## Risk
The app may use `http://`. Everybody in the same Wi-Fi can then read and change what it
sends and gets, including passwords.

## Fix
1. Remove the setting and use `https://` for every address. Since Android 9, `http://` is
   switched off if you don't write anything.
2. If you only need it for a server on your own computer, allow only that one. Make the
   file `res/xml/network_security_config.xml`:
   ```xml
   <network-security-config>
     <domain-config cleartextTrafficPermitted="true">
       <domain includeSubdomains="false">10.0.2.2</domain>
     </domain-config>
   </network-security-config>
   ```
   `10.0.2.2` is your computer, seen from the Android emulator. Then name the file in
   `<application>`: `android:networkSecurityConfig="@xml/network_security_config"`
3. Better: do this only for tests. Files in `src/debug` aren't in the app that you
   publish. If this line is in `src/debug/AndroidManifest.xml`, it's fine.

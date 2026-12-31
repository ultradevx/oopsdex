---
title: What to do after a worm ran
links:
  - https://support.microsoft.com/en-us/topic/virus-alert-about-the-win32-conficker-worm-73e7df59-ec59-d474-bbe8-1f06b7caef60
  - https://www.ncsc.gov.uk/guidance/hacked-device-action-to-take
---

## Why it matters
A worm goes from one computer to the next by itself, through the network or on USB sticks. So it isn't enough to look at one computer. The others give it back.

## Steps
1. **Is this a computer from work?** Then take it offline, call the people for the computers now, and do only what they say. A worm can go through a whole company within an hour. If it is your own computer, go on with the next step.
2. **Take all computers offline.** Pull the network cables out and turn the Wi-Fi of your router off. Do that for every computer in the same network, not only for this one.
3. **Collect the USB sticks.** Put every USB stick and external disk aside that was in one of these computers. Don't plug them in anywhere.
4. **Get the updates, one after the other.** Take one computer online alone, for example with the hotspot of your phone, while all others stay offline. Turn its firewall on, install all updates, and get the newest list of the antivirus program. Then take it offline again.
   [Microsoft: how to stop a worm](https://support.microsoft.com/en-us/topic/virus-alert-about-the-win32-conficker-worm-73e7df59-ec59-d474-bbe8-1f06b7caef60)
5. **Look at each computer.** In Windows, open Windows Security, Virus & threat protection, and Scan options, and choose Full scan. With ClamAV, `oopsdex guard --scan ~` looks at all your files. Remove what it finds. Keep each one offline until all are done.
6. **Check the USB sticks last.** Plug each one into a computer that is done, and let the antivirus program look at it before you open anything. Erase the ones that you don't need.
7. **Change your passwords.** Use a device that never had the worm, and start with your email. Worms also try weak passwords, so change the one of your router and your Wi-Fi too.

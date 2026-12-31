---
title: What to do after malware ran on a server
links:
  - https://www.cisa.gov/news-events/cybersecurity-advisories/aa20-245a
  - https://commission.europa.eu/law/law-topic/data-protection/information-business-and-organisations/obligations_en
---

## Why it matters
Malware on a server means that somebody found a way in. If you only delete the file, they come back the same way. So find the hole first, and then clean.

## Steps
1. **Take the server out of the network.** Close it with the firewall of your hoster, and leave only your own address open. Don't turn it off yet, because its memory shows what happened.
2. **Save the traces.** Make a snapshot in the panel of your hoster, and copy the log files to another place. Without them, you can't find out how they came in.
   [CISA: find and remove malware](https://www.cisa.gov/news-events/cybersecurity-advisories/aa20-245a)
3. **Don't talk about it there.** If the attackers can read your email or your chat, they see what you plan. Use the phone, or accounts that have nothing to do with this server.
4. **Find the hole.** Look for old software with a known hole, plugins of your website, weak passwords, and an open admin page. Look for new users, new SSH keys and new cron jobs too.
5. **Replace every key.** All passwords and keys that were on this server count as stolen: databases, SSH, certificates, email, cloud and payment. Do that from another computer.
6. **Build a new server.** Don't repair the old one. Install a new one with all updates, close the hole, and bring only your data and your own code over. Look at the code before you do.
7. **Is data of people on it?** In the EU, you mostly have to tell the data protection office within 72 hours, and sometimes the people too. Other countries have similar rules.
   [EU: your duties after a data leak](https://commission.europa.eu/law/law-topic/data-protection/information-business-and-organisations/obligations_en)
8. **Watch it for some weeks.** Look at logins, new files and the network. Attackers often try again.

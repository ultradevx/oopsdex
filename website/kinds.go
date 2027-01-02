package main

// kindText is what the page of a kind of malware says about all of its families.
type kindText struct {
	Name    string // like "Stealers", for the way at the top
	Heading string
	Search  string // the title for search engines
	Lead    string // what it is, in one or two sentences
	Does    []fact
	Gets    []fact // how people get it
	Signs   []fact
	Looks   []string // the folders of handbook/guard/ whose signs malware of this kind can have
	Limit   string   // what Oopsdex can't look at here
}

// fact is one line of a list. The handbook must say the same: From is a family or a guide, and Quote is a part of its
// text. The page links a family as an example. TestKindFacts compares them.
type fact struct{ Text, From, Quote string }

// kindTexts has a text for each of handbook.FamilyKinds.
var kindTexts = map[string]kindText{
	"stealer": {
		Name: "Stealers", Heading: "Stealer malware", Search: "Stealer malware: what it takes, and what to do now",
		Lead: "A stealer copies the passwords, cookies and wallets on your computer, and sends them to criminals.",
		Does: []fact{
			{"It takes the passwords, cookies and cards that are saved in your browsers.", "malware/stealer/acreed", "Takes passwords, cookies, card details and crypto wallets"},
			{"Many also take crypto wallets, and open sessions of Telegram or Discord.", "malware/stealer/blank-grabber", "Discord tokens, browser passwords, cookies, Telegram sessions and crypto wallets"},
			{"Some record what you type and what you copy.", "malware/stealer/astaroth", "Records what you type and what you copy"},
			{"Criminals buy or rent it, and sell the stolen logins.", "malware/stealer/redline-stealer", "Criminals buy it or rent it by the month and then sell the stolen logins"},
		},
		Gets: []fact{
			{"With cracked software.", "malware/stealer/raccoon-stealer", "hidden in cracked software"},
			{"From a web page that tells you to paste a command into your computer.", "malware/stealer/amatera-stealer", "tell people to paste a command into Windows"},
			{"By email, as an attachment or a link.", "malware/stealer/agent-tesla", "It mostly comes by email"},
			{"With ads for a false copy of a known program.", "malware/stealer/mars-stealer", "ads for a fake OpenOffice page"},
			{"From tools that don't exist, for example for AI videos.", "malware/stealer/noodlophile", "fake AI video tools"},
		},
		Signs: []fact{
			{"Often there is none. It copies everything within a few minutes, and often deletes itself then.", "guides/opened/stealer", "copies passwords, cookies and wallets within a few minutes, and then often deletes itself"},
			{"Somebody uses your accounts, even though your password is good. Stolen cookies open them without it.", "guides/opened/stealer", "Stolen cookies open your accounts without a password"},
			{"Your email has forwarding rules that you didn't make.", "guides/opened/stealer", "forwarding rules that you didn't make"},
			{"Your bank shows payments that you don't know.", "guides/opened/stealer", "look for payments that you don't know"},
		},
		Looks: []string{"start"},
	},
	"package": {
		Name: "Bad packages", Heading: "Malicious packages for developers", Search: "Malicious npm packages: what they steal, and what to do",
		Lead: "Such a package looks normal, but it looks for your keys and tokens as soon as you install it.",
		Does: []fact{
			{"It steals the keys of developers: SSH, npm, GitHub and the cloud.", "malware/package/canisterworm", "It steals SSH keys and cloud logins"},
			{"With them, some spread by themselves into more packages.", "malware/package/shai-hulud", "adds itself to your own packages"},
			{"Some bring more malware.", "malware/package/beavertail", "then downloads more malware"},
			{"A few can delete all your files.", "malware/package/mini-shai-hulud", "it can delete your home folder"},
		},
		Gets: []fact{
			{"Through a name that is almost the name of a known package.", "malware/package/hexeval-loader", "whose names look almost like the names of well-known ones"},
			{"Through a known package that somebody else got into.", "malware/package/flatmap-stream", "got into the popular package event-stream"},
			{"Through an extension for the editor, or a project on GitHub.", "malware/package/glassworm", "Spreads through Visual Studio extensions and GitHub projects"},
			{"Through the test project of a false job interview.", "malware/package/ottercookie", "the test project of a fake job interview"},
		},
		Signs: []fact{
			{"Your GitHub account has repositories, workflows or SSH keys that you didn't make.", "guides/opened/package", "Look for new repositories, new workflows in .github/workflows, new SSH keys"},
			{"There are versions of your packages that you didn't publish.", "guides/opened/package", "versions of your packages that you didn't publish"},
			{"Deleting the package doesn't undo it. The keys are gone already.", "guides/opened/package", "Deleting the package doesn't undo that"},
		},
		Looks: []string{"install", "start"},
		Limit: "It reads the packages of npm. Of Python, it reads only what an environment in the folder runs at each start, and not the setup.py of a package. It doesn't read the packages of other languages.",
	},
	"ransomware": {
		Name: "Ransomware", Heading: "Ransomware", Search: "Ransomware: what it does, its signs, and what to do now",
		Lead: "Ransomware locks your files and wants money for the key.",
		Does: []fact{
			{"It locks your files, and often gives them a new ending.", "malware/ransomware/avoslocker", "gives them a new ending like .avos"},
			{"Many delete the backup copies that Windows keeps.", "malware/ransomware/akira", "deletes the backup copies that Windows keeps"},
			{"Some steal the files first, and threaten to publish them.", "malware/ransomware/conti", "threatens to publish them if you don't pay"},
			{"Some go on to the next computer by themselves.", "malware/ransomware/wannacry", "spreads by itself from one Windows computer to the next"},
		},
		Gets: []fact{
			{"By email, for example as a Word file.", "malware/ransomware/locky", "Came as a Word file in spam emails"},
			{"Through Remote Desktop with a weak or stolen password.", "malware/ransomware/dharma", "through Remote Desktop with weak or stolen passwords"},
			{"Through a hole in a program that had no update.", "malware/ransomware/hellcat", "old program holes"},
			{"From a web page that asks you to paste a command.", "malware/ransomware/interlock", "a hacked website that asks you to paste a command"},
			{"Through other malware that came first, sometimes days before.", "guides/opened/loader", "Ransomware often comes through a loader, sometimes days later"},
		},
		Signs: []fact{
			{"Your files have a strange ending, and don't open any more.", "malware/ransomware/fog", "locks their files with the ending .fog or .flocked"},
			{"A note wants money, for example as the picture on your desktop.", "malware/ransomware/black-basta", "shows the ransom note as desktop wallpaper"},
			{"Windows doesn't start, and a message fills the screen.", "malware/ransomware/petya", "a ransom note fill the screen"},
		},
		Looks: []string{"start"},
	},
	"remote": {
		Name: "RATs and backdoors", Heading: "Remote access trojans (RATs) and backdoors", Search: "Remote access trojans (RATs): signs, and what to do now",
		Lead: "With this malware, a stranger can see your screen, read what you type, and use your camera.",
		Does: []fact{
			{"It shows a stranger your screen, and records what you type.", "malware/remote/cobian-rat", "They can see the screen, use the webcam and record what you type"},
			{"Some turn on the camera and the microphone.", "malware/remote/asyncrat", "turn on the camera and microphone"},
			{"Many steal passwords and files too.", "malware/remote/dcrat", "steals files and passwords"},
			{"It can start again each time you log in.", "malware/remote/amadey", "starts again after every login"},
		},
		Gets: []fact{
			{"As an attachment of an email.", "malware/remote/appleseed", "comes as an email attachment"},
			{"As a false update for your browser, on a hacked website.", "malware/remote/interlock-rat", "Comes from hacked websites with fake updates for Chrome or Edge"},
			{"With cheats and cracks for games.", "malware/remote/dcrat", "YouTube videos about game cheats and cracks"},
			{"From somebody on the phone who says that they help you.", "guides/opened/remote", "If a person on the phone or a warning on the screen told you to install this, it was a scam"},
		},
		Signs: []fact{
			{"There is a program for remote help that you didn't install. Such programs are normal, so they look harmless.", "malware/remote/netsupport-rat", "is a normal tool for remote help"},
			{"A strange window asks for the password of your computer.", "malware/remote/calisto", "asks for your password in a fake window"},
			{"Somebody sends you pictures from your camera, and wants money.", "guides/opened/remote", "If somebody sends you pictures and wants money"},
		},
		Looks: []string{"start"},
	},
	"loader": {
		Name: "Loaders", Heading: "Loaders and droppers", Search: "Loader malware: what it brings, and what to do now",
		Lead: "A loader only opens the door. It then downloads other malware, often something that steals passwords or locks files.",
		Does: []fact{
			{"It brings stealers and programs that control your computer.", "malware/loader/castleloader", "Brings stealers and remote control programs"},
			{"Some bring ransomware, sometimes days later.", "guides/opened/loader", "Ransomware often comes through a loader, sometimes days later"},
			{"Some sell the way into each computer to other criminals.", "malware/loader/privateloader", "Criminals pay for each computer"},
			{"Some only change your browser and show ads.", "malware/loader/chromeloader", "changes your searches, shows ads"},
		},
		Gets: []fact{
			{"By email.", "malware/loader/emotet", "It comes by email"},
			{"With pirated software.", "malware/loader/privateloader", "Gets onto computers with pirated software"},
			{"With ads in a search, for a false copy of a known program.", "malware/loader/fakebat", "Google ads for fake versions of apps"},
			{"From a web page with a false update for your browser, or a false test if you are a robot.", "malware/loader/clearfake", "shows fake browser updates or fake robot tests"},
			{"From a false helper who calls you.", "malware/loader/matanbuchus", "call on Microsoft Teams as fake IT helpers"},
		},
		Signs: []fact{
			{"Your antivirus program finds something. With a loader, that may not be everything.", "guides/opened/loader", "what you see first may not be everything"},
			{"Your browser has an extension that you didn't add, other results in a search, or more ads.", "malware/loader/chromeloader", "puts an extension into Chrome that changes your searches, shows ads"},
			{"You installed an update that a web page showed you.", "malware/loader/socgholish", "Hacked websites tell you that your browser needs an update"},
		},
		Looks: []string{"start"},
	},
	"bank": {
		Name: "Banking trojans", Heading: "Banking trojans", Search: "Banking trojans: how they work, and what to do now",
		Lead: "A banking trojan waits until you open your bank. Then it reads your login, or changes a payment while you make it.",
		Does: []fact{
			{"It puts its own window over the page of your bank.", "malware/bank/melcoz", "puts its own window over it"},
			{"It can show a false page while the address looks right.", "malware/bank/icedid", "while the browser still shows the correct address"},
			{"It can swap the address when you copy one for a crypto payment.", "malware/bank/metamorfo", "If you copy a Bitcoin address, it secretly replaces it"},
			{"Some don't attack you, but the checkout computers of shops.", "malware/bank/blackpos", "Copies card numbers from the memory of checkout computers"},
		},
		Gets: []fact{
			{"By email, as a link or an attachment.", "malware/bank/javali", "links or attachments in emails"},
			{"From hacked websites and ads.", "malware/bank/grandoreiro", "comes through emails, hacked websites and ads"},
			{"With a USB stick.", "malware/bank/ramnit", "It can come with a USB stick"},
			{"Through a security hole that had no update.", "malware/bank/ursnif", "It comes through emails, bad links and security holes"},
		},
		Signs: []fact{
			{"Your bank suddenly asks for more than before.", "malware/bank/mispadu", "fake full-screen pictures that ask for more data"},
			{"A window of your bank opens by itself.", "malware/bank/mekotio", "fake pop-up windows that look like your bank"},
			{"There are payments that you don't know, also small ones.", "guides/opened/bank", "Thieves often test with a small one"},
			{"Somebody calls and says that your money must go to a safe account.", "guides/opened/bank", "that your money must go to a safe account"},
		},
		Looks: []string{"start"},
	},
	"phone": {
		Name: "Phone malware", Heading: "Malware on your phone", Search: "Malware on your phone: the signs, and what to do now",
		Lead: "Malware on a phone can read your text messages with login codes, and lay a false window over your bank app.",
		Does: []fact{
			{"It lays a false window over your bank app.", "malware/phone/ginp", "Shows fake windows on Android to take your bank login"},
			{"It reads your messages, also the codes for a login.", "malware/phone/abstractemu", "reads your messages to catch the codes for two-step login"},
			{"Some watch you: calls, photos, contacts and the place where you are.", "malware/phone/androrat", "reads text messages, call lists and the location, takes photos and videos"},
			{"Some only show ads, and earn money with them.", "malware/phone/agent-smith", "show ads, so its makers earn money"},
		},
		Gets: []fact{
			{"As an app from outside of the official store. That is how it mostly comes.", "guides/opened/phone", "It mostly comes as an app from outside of the official store"},
			{"With a link in a text message.", "malware/phone/flubot", "with a link in a text message"},
			{"Sometimes from Google Play too, inside an app that works.", "malware/phone/anatsa", "Hides in PDF or QR code apps, also on Google Play"},
			{"On a cheap device that has it from the start.", "malware/phone/badbox", "Is often already on cheap TV boxes"},
		},
		Signs: []fact{
			{"Your phone bill is higher.", "malware/phone/bread", "Makes your phone bill higher"},
			{"Your contacts get messages that you didn't write.", "guides/opened/phone", "Such malware often sends messages in your name"},
			{"Ads come by themselves.", "malware/phone/android-addisplay-ashas", "Shows ads on the phone by itself"},
			{"There is an app that you don't know, or that you can't remove.", "guides/opened/phone", "that you don't know. If you can't"},
			{"Your iPhone has a profile that you don't know.", "guides/opened/phone", "If there is a profile that you don't know"},
		},
		Limit: "Oopsdex runs on Windows, macOS and Linux, but not on phones. So it can't look for this malware. On Android, Google Play Protect can.",
	},
	"miner": {
		Name: "Miners", Heading: "Crypto miner malware", Search: "Crypto miner malware: the signs, and what to do now",
		Lead: "A miner uses your computer to make money for somebody else.",
		Does: []fact{
			{"It makes crypto coins with your computer, often Monero.", "malware/miner/lucifer", "Uses Windows computers to mine the cryptocurrency Monero"},
			{"It mostly doesn't want your files.", "guides/opened/miner", "it mostly doesn't want your files"},
			{"Some also steal passwords, and turn off protection.", "malware/miner/lemonduck", "steals passwords and turns off protection"},
			{"Some go quiet when somebody looks.", "malware/miner/perfctl", "goes quiet when somebody logs in"},
		},
		Gets: []fact{
			{"With cracked games.", "malware/miner/starydobry", "Came with cracked games"},
			{"With illegal copies of other programs.", "malware/miner/loudminer", "Hides in illegal copies of VST software"},
			{"By email, or on a USB stick.", "malware/miner/lemonduck", "spreads with emails and USB sticks"},
			{"Through a hole that had no update.", "malware/miner/wannamine", "spreads by itself to other Windows computers without updates"},
			{"On servers, through a weak password.", "malware/miner/kinsing", "guesses SSH passwords"},
		},
		Signs: []fact{
			{"The computer is loud and slow.", "guides/opened/miner", "It is loud and slow"},
			{"It comes back after you removed it and started the computer again.", "guides/opened/miner", "Miners like to come back at the next start"},
			{"The bill of your cloud is higher, or has machines that you didn't start.", "guides/opened/miner", "Attackers often start new ones with your money"},
		},
		Looks: []string{"start"},
	},
	"worm": {
		Name: "Worms", Heading: "Computer worms", Search: "Computer worms: how they spread, and what to do now",
		Lead: "A worm goes from one computer to the next by itself, through the network or on USB sticks.",
		Does: []fact{
			{"It copies itself to other computers in the network.", "malware/worm/conficker", "Copies itself from one Windows computer to the next"},
			{"Some send themselves to all your contacts.", "malware/worm/iloveyou", "sent itself to all Outlook contacts"},
			{"Some bring more malware.", "malware/worm/koobface", "It brought more malware"},
			{"Some steal passwords.", "malware/worm/dorkbot", "It steals passwords"},
		},
		Gets: []fact{
			{"Through a hole that had no update. Nobody has to click on anything.", "malware/worm/sasser", "Nobody had to click anything"},
			{"On a USB stick.", "malware/worm/agent-btz", "Copies itself to USB sticks"},
			{"By email, as an attachment.", "malware/worm/bagle", "Came as an email attachment"},
			{"With a link in a chat.", "malware/worm/dorkbot", "links in chats and social networks"},
			{"Through a weak password in the network.", "guides/opened/worm", "Worms also try weak passwords"},
		},
		Signs: []fact{
			{"The files on a USB stick are hidden, and there is one that you don't know.", "malware/worm/hiupan", "It hides all other files on the drive"},
			{"Websites about security don't open.", "malware/worm/dorkbot", "blocks websites about security"},
			{"It comes back, because another computer in the network still has it.", "guides/opened/worm", "The others give it back"},
		},
		Looks: []string{"start"},
	},
	"wiper": {
		Name: "Wipers", Heading: "Wiper malware", Search: "Wiper malware: what it destroys, and what to do now",
		Lead: "A wiper destroys files. Some look like ransomware and ask for money, but nobody has a key.",
		Does: []fact{
			{"It writes random data over your files, so that nobody can bring them back.", "malware/wiper/lazywiper", "Overwrites files on Windows with random data, so that nobody can restore them"},
			{"Many destroy the part of the disk that the computer needs to start.", "malware/wiper/bfg-agonizer", "Destroys the part of the disk that the computer needs to start"},
			{"Some show a false message about money.", "malware/wiper/whispergate", "the message about money is fake"},
			{"Some turn off the backup copies of Windows.", "malware/wiper/hermeticwiper", "turns off the Windows service for backup copies"},
		},
		Gets: []fact{
			{"From attackers who were in the computer before.", "guides/opened/wiper", "Whoever brought the wiper was probably in the computer before"},
			{"From another computer in the network.", "malware/wiper/notpetya", "It spreads by itself through a network"},
			{"In pirated programs.", "malware/wiper/thiefquest", "It came in pirated programs"},
		},
		Signs: []fact{
			{"The computer doesn't start any more.", "malware/wiper/killdisk", "the computer can't start anymore"},
			{"Files are gone, or no program can open them.", "malware/wiper/dynowiper", "it fills them with random data and then deletes them"},
			{"The desktop shows another picture, and you are logged out.", "malware/wiper/meteor", "log people off and show its own picture on the desktop"},
		},
		Looks: []string{"start"},
	},
	"server": {
		Name: "Servers and routers", Heading: "Malware on servers and routers", Search: "Malware on servers and routers: the signs, and what to do",
		Lead: "Malware on a server or a router means that somebody found a way in. If you only delete the file, they come back the same way.",
		Does: []fact{
			{"A web shell is a small page on your server that lets attackers come back.", "malware/server/aspxspy", "so they can come back into the server later"},
			{"It can write down the passwords of everybody who logs in.", "malware/server/versamem", "catches the passwords of people who log in"},
			{"It makes routers and cameras part of a network that attacks websites.", "malware/server/bashlite", "Takes over cameras, video recorders and routers and uses them to flood websites"},
			{"Some sell the use of your internet line.", "malware/server/themoon", "criminals sell the use of your internet line"},
		},
		Gets: []fact{
			{"Through a security hole that had no update.", "malware/server/upstyle", "came in through a security hole"},
			{"Through the password that the device had when it was new.", "malware/server/mirai", "still have their factory password"},
			{"Through an old router that gets no updates any more.", "malware/server/themoon", "old routers that get no more updates"},
			{"Through a plugin of your website, or an open page for the admin.", "guides/opened/server", "plugins of your website, weak passwords, and an open admin page"},
		},
		Signs: []fact{
			{"There are users, SSH keys or cron jobs that you didn't make.", "guides/opened/server", "Look for new users, new SSH keys and new cron jobs too"},
			{"The device says that an update worked, but it is still the old version.", "malware/server/phasejam", "shows a false message that the update worked"},
			{"On a router or a firewall, you mostly see nothing. No antivirus program runs there.", "malware/server/quietexit", "on which antivirus programs usually can't run"},
		},
		Looks: []string{"start"},
		Limit: "It can look at a server with Linux or Windows. It can't look into routers, cameras and firewalls.",
	},
	"hidden": {
		Name: "Rootkits", Heading: "Rootkits and bootkits", Search: "Rootkits and bootkits: how they hide, and what to do now",
		Lead: "A rootkit hides below the system, where programs can't see it. A bootkit even starts before the system.",
		Does: []fact{
			{"It can start before Windows.", "malware/hidden/blacklotus", "Starts before Windows"},
			{"It hides other malware, also from the programs that look for it.", "malware/hidden/hidedrv", "Hides other malware deep in Windows, so that people and programs can't see it"},
			{"It opens a way in for the attackers.", "malware/hidden/pandora", "Hides in the core of Windows and opens a backdoor"},
			{"A few live in a chip, and are still there after a new installation.", "malware/hidden/cosmicstrand", "It stays even after a new Windows or a new hard disk"},
		},
		Gets: []fact{
			{"With a false installer of a known program.", "malware/hidden/purple-fox", "Comes with fake Telegram installers"},
			{"Together with other malware, which it hides.", "malware/hidden/hidedrv", "It was used together with a malware called Downdelph"},
		},
		Signs: []fact{
			{"Mostly there is none. The computer looks normal.", "guides/opened/hidden", "a computer can look normal and still have it"},
			{"Parts of your antivirus program are off.", "malware/hidden/splatcloak", "Turns off parts of the security programs"},
			{"“Nothing found” means very little here, because it can hide from every program on the computer.", "guides/opened/hidden", "\"Nothing found\" means very little here"},
		},
		Looks: []string{"start"},
		Limit: "Such malware can hide from every program that runs on this computer, also from Oopsdex. The steps show how to look from outside.",
	},
	"factory": {
		Name: "Factory malware", Heading: "Malware that attacks machines", Search: "Malware in factories: what it does, and what to do now",
		Lead: "This malware attacks the computers that control machines, water or power. People can get hurt.",
		Does: []fact{
			{"It changes how the machines work, and shows false values.", "malware/factory/stuxnet", "changes how the machines work and shows false values to the operators"},
			{"It can turn off what stops a machine in an emergency.", "malware/factory/triton", "the machines that must stop a plant when there is danger"},
			{"Some attack the machines that control electricity.", "malware/factory/industroyer", "Attacks the machines that control electricity stations"},
		},
		Gets: []fact{
			{"On a USB stick.", "malware/factory/stuxnet", "It spreads through USB sticks"},
			{"In the installer of a real maker whose website was hacked.", "malware/factory/backdoor-oldrea", "infected installers on the websites of real software makers"},
			{"Through a weak password in the network.", "malware/factory/incontroller", "guesses their passwords"},
		},
		Signs: []fact{
			{"A machine does something else than its screen says.", "guides/opened/factory", "Don't trust the numbers on the screen"},
			{"Sensors send nothing any more.", "malware/factory/fuxnet", "The sensors can't send their data anymore"},
		},
		Looks: []string{"start"},
		Limit: "It only looks at the computers with Windows or Linux, and never into the controllers of the machines.",
	},
}

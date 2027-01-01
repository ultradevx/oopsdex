# Made by scripts/homebrew.sh from packaging/homebrew/oopsdex-app.rb. Please change it there.
cask "oopsdex-app" do
  version "0.30.0"
  sha256 "89a822479f3e2927481df1744c6febec4aaf109670d60f5407211270e53b2bb2"

  url "https://github.com/ultradevx/oopsdex/releases/download/v#{version}/Oopsdex.dmg"
  name "Oopsdex"
  desc "Shows signs of malware and what is new on the computer, and explains errors"
  homepage "https://oopsdex.com/"

  auto_updates true
  depends_on macos: :ventura

  app "Oopsdex.app"

  uninstall launchctl: "dev.ultradevx.oopsdex",
            quit:      "dev.ultradevx.oopsdex",
            delete:    "~/Library/LaunchAgents/dev.ultradevx.oopsdex.plist"

  # Not ~/Library/Application Support/oopsdex: the files in the quarantine are there.
  zap trash: [
    "~/Library/Caches/dev.ultradevx.oopsdex",
    "~/Library/HTTPStorages/dev.ultradevx.oopsdex",
    "~/Library/Preferences/dev.ultradevx.oopsdex.plist",
    "~/Library/Saved Application State/dev.ultradevx.oopsdex.savedState",
    "~/Library/WebKit/dev.ultradevx.oopsdex",
  ]

  caveats <<~EOS
    Oopsdex has no paid signature yet, so macOS blocks the first start:
      1. Open Oopsdex once, and choose "Done".
      2. Open System Settings, then Privacy & Security, and choose "Open Anyway".
  EOS
end

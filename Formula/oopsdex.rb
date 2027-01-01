# Made by scripts/homebrew.sh from packaging/homebrew/oopsdex.rb. Please change it there.
class Oopsdex < Formula
  desc "Finds possible security problems and signs of malware, and explains errors"
  homepage "https://oopsdex.com"
  license "MIT"

  on_macos do
    on_arm do
      url "https://github.com/ultradevx/oopsdex/releases/download/v0.30.0/oopsdex_darwin_arm64"
      sha256 "a4423308c6b620f0ce7c276adb3744e968588ab90c8acdd2ba12915d2f92a06c"
    end
    on_intel do
      url "https://github.com/ultradevx/oopsdex/releases/download/v0.30.0/oopsdex_darwin_amd64"
      sha256 "b3b3c89242d821e57b9ce7460a43b74502db02bbfcb64cc553681677f10f3555"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/ultradevx/oopsdex/releases/download/v0.30.0/oopsdex_linux_arm64"
      sha256 "7fc89891fecf1b87e8853e682489083c17bf405392d569c4b85fab70692ff607"
    end
    on_intel do
      url "https://github.com/ultradevx/oopsdex/releases/download/v0.30.0/oopsdex_linux_amd64"
      sha256 "6f4288a02df4508cf7888c02cf3a28ef1765f2e17830c8988d8bccc511fe682b"
    end
  end

  def install
    bin.install Dir["oopsdex_*"].first => "oopsdex"
    chmod 0755, bin/"oopsdex"
    generate_completions_from_executable(bin/"oopsdex", "completion", shells: [:bash, :fish])
    # zsh reads the file at the first Tab, as the function _oopsdex. So it must also call it.
    script = Utils.safe_popen_read(bin/"oopsdex", "completion", "zsh")
    (buildpath/"_oopsdex").write "#compdef oopsdex\n#{script}_oopsdex \"$@\"\n"
    zsh_completion.install "_oopsdex"
  end

  test do
    assert_equal "oopsdex v#{version}", shell_output("#{bin}/oopsdex version").strip
    (testpath/"app.js").write "db.query(\"SELECT * FROM users WHERE id=\" + req.query.id);\n"
    assert_match "security/js/node/sql-injection", shell_output("#{bin}/oopsdex check --json", 1)
  end
end

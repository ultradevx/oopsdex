# Made by scripts/homebrew.sh from packaging/homebrew/oopsdex.rb. Please change it there.
class Oopsdex < Formula
  desc "Finds possible security problems and signs of malware, and explains errors"
  homepage "https://oopsdex.com"
  license "MIT"

  on_macos do
    on_arm do
      url "https://github.com/ultradevx/oopsdex/releases/download/v0.32.0/oopsdex_darwin_arm64"
      sha256 "e0ecfe432e8d4c76e4d82f9999e6e363fd6ddb4b91848e01f8f813c9fb09e5c9"
    end
    on_intel do
      url "https://github.com/ultradevx/oopsdex/releases/download/v0.32.0/oopsdex_darwin_amd64"
      sha256 "6767a84fbcc0ffaaa21b807207b73896a158f11a2df44bc8de0aaf7a216f7ac7"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/ultradevx/oopsdex/releases/download/v0.32.0/oopsdex_linux_arm64"
      sha256 "35efe975640684cc60e912db74bfa57513850adf21c5e96faa132391a34faeb3"
    end
    on_intel do
      url "https://github.com/ultradevx/oopsdex/releases/download/v0.32.0/oopsdex_linux_amd64"
      sha256 "82266658c1279a40fa743e4d0ab355a78847a27c8fda9d4b030427be71d9bb6b"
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

# Made by scripts/homebrew.sh from packaging/homebrew/oopsdex.rb. Please change it there.
class Oopsdex < Formula
  desc "Finds possible security problems and signs of malware, and explains errors"
  homepage "https://oopsdex.com"
  license "MIT"

  on_macos do
    on_arm do
      url "https://github.com/ultradevx/oopsdex/releases/download/v0.31.0/oopsdex_darwin_arm64"
      sha256 "7002752e4dcb2433a51a250137a77ad1076e7a9ab21d24a5eb10393efdcf30c9"
    end
    on_intel do
      url "https://github.com/ultradevx/oopsdex/releases/download/v0.31.0/oopsdex_darwin_amd64"
      sha256 "9928a4adb867e88e27932797bd2f02d39e29cf45abee98108e3d48d512ff8af1"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/ultradevx/oopsdex/releases/download/v0.31.0/oopsdex_linux_arm64"
      sha256 "458ce0f1c82cb885979473b421c6110a4bc58d42b6d6713238af6202b2ddb0d7"
    end
    on_intel do
      url "https://github.com/ultradevx/oopsdex/releases/download/v0.31.0/oopsdex_linux_amd64"
      sha256 "67e03ede8d957cfd3198b6cfb92bfe2e46c30bcbaa5ace52ee78624ff89d17c1"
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

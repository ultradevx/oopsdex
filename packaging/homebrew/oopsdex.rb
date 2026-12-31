# Made by scripts/homebrew.sh in https://github.com/ultradevx/oopsdex. Please change it there.
class Oopsdex < Formula
  desc "Finds security problems in your code and signs of malware, and explains errors"
  homepage "https://oopsdex.ultradevx.dev"
  license "MIT"

  on_macos do
    on_arm do
      url "https://github.com/ultradevx/oopsdex/releases/download/v{VERSION}/oopsdex_darwin_arm64"
      sha256 "{SHA256_darwin_arm64}"
    end
    on_intel do
      url "https://github.com/ultradevx/oopsdex/releases/download/v{VERSION}/oopsdex_darwin_amd64"
      sha256 "{SHA256_darwin_amd64}"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/ultradevx/oopsdex/releases/download/v{VERSION}/oopsdex_linux_arm64"
      sha256 "{SHA256_linux_arm64}"
    end
    on_intel do
      url "https://github.com/ultradevx/oopsdex/releases/download/v{VERSION}/oopsdex_linux_amd64"
      sha256 "{SHA256_linux_amd64}"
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

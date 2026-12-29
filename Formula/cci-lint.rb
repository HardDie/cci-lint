# Written by scripts/release. Do not edit.
class CciLint < Formula
  desc "Fast linters runner for C and C++"
  homepage "https://github.com/HardDie/cci-lint"
  version "0.3.0"
  license "GPL-3.0-only"

  on_macos do
    on_arm do
      url "https://github.com/HardDie/cci-lint/releases/download/v0.3.0/cci-lint-0.3.0-darwin-arm64.tar.gz"
      sha256 "530c7a4d1412632c19a41a1c12bb216d2fbdddf001580fe0f1677aea0e3b45e8"
    end
    on_intel do
      url "https://github.com/HardDie/cci-lint/releases/download/v0.3.0/cci-lint-0.3.0-darwin-amd64.tar.gz"
      sha256 "9841de0977fd0e157a394043e2d2926bf84763ca7069255bd96fa7e59cbce8cc"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/HardDie/cci-lint/releases/download/v0.3.0/cci-lint-0.3.0-linux-arm64.tar.gz"
      sha256 "b0c89f2808299ca828114839a35c027429cc8c4c51cff4c367eca18b7ad235f7"
    end
    on_intel do
      url "https://github.com/HardDie/cci-lint/releases/download/v0.3.0/cci-lint-0.3.0-linux-amd64.tar.gz"
      sha256 "912f518c324971d5054df188b406f04016655bc2683a3ca88cb0242a50c0e74a"
    end
  end

  def install
    bin.install "cci-lint"
    generate_completions_from_executable(bin/"cci-lint", "completion")
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/cci-lint version")
  end
end

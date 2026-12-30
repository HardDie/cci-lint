# Written by scripts/release. Do not edit.
class CciLint < Formula
  desc "Fast linters runner for C and C++"
  homepage "https://github.com/HardDie/cci-lint"
  version "0.3.2"
  license "GPL-3.0-only"

  on_macos do
    on_arm do
      url "https://github.com/HardDie/cci-lint/releases/download/v0.3.2/cci-lint-0.3.2-darwin-arm64.tar.gz"
      sha256 "27b7ce22100857af8adaa92a7470540f96d65d37084c513cbd8388b406acb343"
    end
    on_intel do
      url "https://github.com/HardDie/cci-lint/releases/download/v0.3.2/cci-lint-0.3.2-darwin-amd64.tar.gz"
      sha256 "40120068f499abbcb76c0870621235d7c88750c351aebdbd25954319eeeaf7d2"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/HardDie/cci-lint/releases/download/v0.3.2/cci-lint-0.3.2-linux-arm64.tar.gz"
      sha256 "4bc987f3d636c111808b6225cc5fe3c501475db54d3e168e4d660f100823e13c"
    end
    on_intel do
      url "https://github.com/HardDie/cci-lint/releases/download/v0.3.2/cci-lint-0.3.2-linux-amd64.tar.gz"
      sha256 "6828b9cde57eb49c634f844f7a57adbbd128931ffc68b9372ae6295e1c060b7a"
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

# Written by scripts/release. Do not edit.
class CciLint < Formula
  desc "Fast linters runner for C and C++"
  homepage "https://github.com/HardDie/cci-lint"
  version "0.2.0"
  license "GPL-3.0-only"

  on_macos do
    on_arm do
      url "https://github.com/HardDie/cci-lint/releases/download/v0.2.0/cci-lint-0.2.0-darwin-arm64.tar.gz"
      sha256 "a29afeb239858a556744a534adc00dad74bfecf739c5e6f2b294a0e67409cf94"
    end
    on_intel do
      url "https://github.com/HardDie/cci-lint/releases/download/v0.2.0/cci-lint-0.2.0-darwin-amd64.tar.gz"
      sha256 "104a11f9d483fb93db780d02a7fc931ad60328b35f98714a8df66b05e3aa1311"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/HardDie/cci-lint/releases/download/v0.2.0/cci-lint-0.2.0-linux-arm64.tar.gz"
      sha256 "2a7c0b6240dd219905098676ee0252b05458e2ee9b39821b6e0aab4c38583db9"
    end
    on_intel do
      url "https://github.com/HardDie/cci-lint/releases/download/v0.2.0/cci-lint-0.2.0-linux-amd64.tar.gz"
      sha256 "7dd9787fc14f2899314d16f6d84bc4bb5f60eac7ad1c46c31be343d6a3499fad"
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

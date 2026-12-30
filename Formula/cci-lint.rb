# Written by scripts/release. Do not edit.
class CciLint < Formula
  desc "Fast linters runner for C and C++"
  homepage "https://github.com/HardDie/cci-lint"
  version "0.3.4"
  license "GPL-3.0-only"

  on_macos do
    on_arm do
      url "https://github.com/HardDie/cci-lint/releases/download/v0.3.4/cci-lint-0.3.4-darwin-arm64.tar.gz"
      sha256 "f408a8a724e314009602288eba21981e1beac1a12ae05b6e76a988290bf5c405"
    end
    on_intel do
      url "https://github.com/HardDie/cci-lint/releases/download/v0.3.4/cci-lint-0.3.4-darwin-amd64.tar.gz"
      sha256 "01728dd34e54ebb5f6d2df395c0e31ab26345eea8dcf1d17b78a23603ca090b1"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/HardDie/cci-lint/releases/download/v0.3.4/cci-lint-0.3.4-linux-arm64.tar.gz"
      sha256 "bb4fa961fc710c355441026ec768f58b98a7287e9279a449dcd43b513aaf74b4"
    end
    on_intel do
      url "https://github.com/HardDie/cci-lint/releases/download/v0.3.4/cci-lint-0.3.4-linux-amd64.tar.gz"
      sha256 "8df6bb0259928475d0a3ff0039ccadc8026a278726ef75a877b1cb3e36ac9f44"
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

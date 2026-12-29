# Written by scripts/release. Do not edit.
class CciLint < Formula
  desc "Fast linters runner for C and C++"
  homepage "https://github.com/HardDie/cci-lint"
  version "0.3.1"
  license "GPL-3.0-only"

  on_macos do
    on_arm do
      url "https://github.com/HardDie/cci-lint/releases/download/v0.3.1/cci-lint-0.3.1-darwin-arm64.tar.gz"
      sha256 "37655c153620de1be342d3263489b975ae5547f8c20acda1e3bec1a4a5c1b0bd"
    end
    on_intel do
      url "https://github.com/HardDie/cci-lint/releases/download/v0.3.1/cci-lint-0.3.1-darwin-amd64.tar.gz"
      sha256 "e4d54960da75f6e5978538bf292565267f23b00f529608bcfc36cf279e84edff"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/HardDie/cci-lint/releases/download/v0.3.1/cci-lint-0.3.1-linux-arm64.tar.gz"
      sha256 "88564fac8ae50596595b00a4d71e1775fe251d0ac377bf8c4e2ae59a0b1b9cfe"
    end
    on_intel do
      url "https://github.com/HardDie/cci-lint/releases/download/v0.3.1/cci-lint-0.3.1-linux-amd64.tar.gz"
      sha256 "9088f84b3f19a493c49a311d78894737da5ab0954468dee35caaf7dbf117e655"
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

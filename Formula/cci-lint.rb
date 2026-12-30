# Written by scripts/release. Do not edit.
class CciLint < Formula
  desc "Fast linters runner for C and C++"
  homepage "https://github.com/HardDie/cci-lint"
  version "0.3.5"
  license "GPL-3.0-only"

  on_macos do
    on_arm do
      url "https://github.com/HardDie/cci-lint/releases/download/v0.3.5/cci-lint-0.3.5-darwin-arm64.tar.gz"
      sha256 "ca5b6491619be500dc4e9eb704d658e99c1e3f2235fbc211d907e222452d0382"
    end
    on_intel do
      url "https://github.com/HardDie/cci-lint/releases/download/v0.3.5/cci-lint-0.3.5-darwin-amd64.tar.gz"
      sha256 "0602117a8f9b835665a0d24dd888e01f5ca99e4691fe8fbf8679f07c4289bcdb"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/HardDie/cci-lint/releases/download/v0.3.5/cci-lint-0.3.5-linux-arm64.tar.gz"
      sha256 "c9e7598afb72b60e6f8b7d2d622d8bf3970fb07cfcabfb6f167ba8df6fc404a2"
    end
    on_intel do
      url "https://github.com/HardDie/cci-lint/releases/download/v0.3.5/cci-lint-0.3.5-linux-amd64.tar.gz"
      sha256 "898af1ef4dcabbaa3d5020f3e3a8dd1d7a8524118dd1ba709d2b52b9415373e9"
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

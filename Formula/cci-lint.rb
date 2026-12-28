# Written by scripts/release. Do not edit.
class CciLint < Formula
  desc "Fast linters runner for C and C++"
  homepage "https://github.com/HardDie/cci-lint"
  version "0.2.3"
  license "GPL-3.0-only"

  on_macos do
    on_arm do
      url "https://github.com/HardDie/cci-lint/releases/download/v0.2.3/cci-lint-0.2.3-darwin-arm64.tar.gz"
      sha256 "b6b06eda18297c848af34b328eb8051d9652de0406db2f6e8db840bc9f2470c5"
    end
    on_intel do
      url "https://github.com/HardDie/cci-lint/releases/download/v0.2.3/cci-lint-0.2.3-darwin-amd64.tar.gz"
      sha256 "aa4911b9dbd2396648344f63db3c19a48b06d56962da182f282f8edf7682c361"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/HardDie/cci-lint/releases/download/v0.2.3/cci-lint-0.2.3-linux-arm64.tar.gz"
      sha256 "42db4b9b951839acdaab4e750aced52988ec5b1c1ca009047fd38c617eb4a49d"
    end
    on_intel do
      url "https://github.com/HardDie/cci-lint/releases/download/v0.2.3/cci-lint-0.2.3-linux-amd64.tar.gz"
      sha256 "04244c5ddfc4f23da6184b3c75ed9527737a3f2d299180660ec1d30021858a5d"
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

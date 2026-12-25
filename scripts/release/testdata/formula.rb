# Written by scripts/release. Do not edit.
class CciLint < Formula
  desc "Fast linters runner for C and C++"
  homepage "https://github.com/HardDie/cci-lint"
  version "1.2.3"
  license "GPL-3.0-only"

  on_macos do
    on_arm do
      url "https://github.com/HardDie/cci-lint/releases/download/v1.2.3/cci-lint-1.2.3-darwin-arm64.tar.gz"
      sha256 "1a349b12b50ad5b43740e0952adc33c7805ce06f091074be977624d09ed9d432"
    end
    on_intel do
      url "https://github.com/HardDie/cci-lint/releases/download/v1.2.3/cci-lint-1.2.3-darwin-amd64.tar.gz"
      sha256 "5fc18e80e71334e0ced23b751a1b626ad0a806e097ba20202032db5e05923e3f"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/HardDie/cci-lint/releases/download/v1.2.3/cci-lint-1.2.3-linux-arm64.tar.gz"
      sha256 "17d46d4991b2edd5e445342a72ba0cb7cf09e4849b5e98c16408ce11e05c7388"
    end
    on_intel do
      url "https://github.com/HardDie/cci-lint/releases/download/v1.2.3/cci-lint-1.2.3-linux-amd64.tar.gz"
      sha256 "abb35c616421af72198ad7c2aeeef38516f08f6a7afb2a728cf0068a8a712ddc"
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

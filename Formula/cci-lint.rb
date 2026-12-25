# Written by scripts/release. Do not edit.
class CciLint < Formula
  desc "Fast linters runner for C and C++"
  homepage "https://github.com/HardDie/cci-lint"
  version "0.1.0"
  license "GPL-3.0-only"

  on_macos do
    on_arm do
      url "https://github.com/HardDie/cci-lint/releases/download/v0.1.0/cci-lint-0.1.0-darwin-arm64.tar.gz"
      sha256 "13d70edeadcb61692cd673887985ee1d27ba99d8a41bbc33a899816fb9b06e78"
    end
    on_intel do
      url "https://github.com/HardDie/cci-lint/releases/download/v0.1.0/cci-lint-0.1.0-darwin-amd64.tar.gz"
      sha256 "60bfd04b4b6547bfcf8d8ae0a11d8fa4606361b5a26fe58b456da0146dbcc288"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/HardDie/cci-lint/releases/download/v0.1.0/cci-lint-0.1.0-linux-arm64.tar.gz"
      sha256 "805fa9288d553a4e9cf64f5d67df03873bafbc3f7d765b241410705353b4c793"
    end
    on_intel do
      url "https://github.com/HardDie/cci-lint/releases/download/v0.1.0/cci-lint-0.1.0-linux-amd64.tar.gz"
      sha256 "8803e19e0c817ad218120ad27a03c1f6d7179ff6da3ec30189f439ab1ee109da"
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

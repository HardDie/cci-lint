# Written by scripts/release. Do not edit.
class CciLint < Formula
  desc "Fast linters runner for C and C++"
  homepage "https://github.com/HardDie/cci-lint"
  version "0.3.3"
  license "GPL-3.0-only"

  on_macos do
    on_arm do
      url "https://github.com/HardDie/cci-lint/releases/download/v0.3.3/cci-lint-0.3.3-darwin-arm64.tar.gz"
      sha256 "6be358bd1f8ebc746c68681133bb8176251f4cd6ced8493550ed5fa152de2160"
    end
    on_intel do
      url "https://github.com/HardDie/cci-lint/releases/download/v0.3.3/cci-lint-0.3.3-darwin-amd64.tar.gz"
      sha256 "56b8c77b273e680063de52b6fa39db5c321e9a067761e1f03ad097a7c89935da"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/HardDie/cci-lint/releases/download/v0.3.3/cci-lint-0.3.3-linux-arm64.tar.gz"
      sha256 "f2ed11fcb676470f23236231b493b105bd307426d46464ffec0d7aacd31e2773"
    end
    on_intel do
      url "https://github.com/HardDie/cci-lint/releases/download/v0.3.3/cci-lint-0.3.3-linux-amd64.tar.gz"
      sha256 "c49c08a9ac665f119caff30ef46fdeefc8d79af6b44303fe9a5e2532c76b63af"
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

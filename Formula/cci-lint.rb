# Written by scripts/release. Do not edit.
class CciLint < Formula
  desc "Fast linters runner for C and C++"
  homepage "https://github.com/HardDie/cci-lint"
  version "0.2.2"
  license "GPL-3.0-only"

  on_macos do
    on_arm do
      url "https://github.com/HardDie/cci-lint/releases/download/v0.2.2/cci-lint-0.2.2-darwin-arm64.tar.gz"
      sha256 "fbc0d8f6ae5cef6114089c7e80eb2c9716fc844e107c395fca8104a7ca98a0cc"
    end
    on_intel do
      url "https://github.com/HardDie/cci-lint/releases/download/v0.2.2/cci-lint-0.2.2-darwin-amd64.tar.gz"
      sha256 "4b83826b47d5b185340238799cf6223a1e4e83a3f5b5e0f4f518f0a6926e2c3d"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/HardDie/cci-lint/releases/download/v0.2.2/cci-lint-0.2.2-linux-arm64.tar.gz"
      sha256 "d63f19eee335ddf96ed29e5047ad5a1f17e2cf70cc7b186719762aca1207df72"
    end
    on_intel do
      url "https://github.com/HardDie/cci-lint/releases/download/v0.2.2/cci-lint-0.2.2-linux-amd64.tar.gz"
      sha256 "c5ce1efd2cb02e9ab9fb992ab4a132d3435cfca91c79f0d70d071d7f69820b15"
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

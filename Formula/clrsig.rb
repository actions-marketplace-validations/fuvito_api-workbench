class Clrsig < Formula
  desc "Contract Validation and Spec Conformance CLI"
  homepage "https://github.com/fuvito/api-workbench"
  version "0.28.8"
  license "MIT"

  on_macos do
    if Hardware::CPU.arm?
      url "https://github.com/fuvito/api-workbench/releases/download/v#{version}/clrsig-darwin-arm64"
      sha256 "aa5b32ce365ec320f187a49fc245ad776030b60335e5008d7154372a4e9a2ae0"
    else
      url "https://github.com/fuvito/api-workbench/releases/download/v#{version}/clrsig-darwin-amd64"
      sha256 "55d3090ce346c422274103624a60a8bf454c71700f08a4672400d321654fa989"
    end
  end

  on_linux do
    url "https://github.com/fuvito/api-workbench/releases/download/v#{version}/clrsig-linux-amd64"
    sha256 "ca9d731497fc1841aa5c4e0279d39b238af35ab7f1bb8cf2d36617833d04cb62"
  end

  def install
    if OS.mac?
      arch = Hardware::CPU.arm? ? "arm64" : "amd64"
      bin.install "clrsig-darwin-#{arch}" => "clrsig"
    elsif OS.linux?
      bin.install "clrsig-linux-amd64" => "clrsig"
    end
  end

  test do
    system "#{bin}/clrsig", "--help"
  end
end

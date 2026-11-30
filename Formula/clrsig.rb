class Clrsig < Formula
  desc "Contract Validation and Spec Conformance CLI"
  homepage "https://github.com/fuvito/api-workbench"
  version "0.19.0"
  license "MIT"

  on_macos do
    if Hardware::CPU.arm?
      url "https://github.com/fuvito/api-workbench/releases/download/v#{version}/clrsig-darwin-arm64"
      sha256 "fb71804d1b967e9913c6ffb11e013747549b16daa71c3499223ba8d8842da0b5"
    else
      url "https://github.com/fuvito/api-workbench/releases/download/v#{version}/clrsig-darwin-amd64"
      sha256 "c4bdcbffa95d271da503b6f69cc6c6ed09d361539d45846e9bd87a16e5ef93a7"
    end
  end

  on_linux do
    url "https://github.com/fuvito/api-workbench/releases/download/v#{version}/clrsig-linux-amd64"
    sha256 "90248c767111920d5473135b2ba76898a3b5d26e43b1a3d2e97ff9c2ded8cb3c"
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

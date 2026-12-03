class Clrsig < Formula
  desc "Contract Validation and Spec Conformance CLI"
  homepage "https://github.com/fuvito/api-workbench"
  version "0.28.4"
  license "MIT"

  on_macos do
    if Hardware::CPU.arm?
      url "https://github.com/fuvito/api-workbench/releases/download/v#{version}/clrsig-darwin-arm64"
      sha256 "ae4b46c67ef34fd286d1ca8724ff871a69f9cd34047b3982bdb917b7b47230bb"
    else
      url "https://github.com/fuvito/api-workbench/releases/download/v#{version}/clrsig-darwin-amd64"
      sha256 "e1519a5bfd016993590caedb4d4cab587f59fbf7af72b1a2765e52b1ec644ae4"
    end
  end

  on_linux do
    url "https://github.com/fuvito/api-workbench/releases/download/v#{version}/clrsig-linux-amd64"
    sha256 "9db6f2916f726ad550311e036380de5cd45f5bc3116901a673d3393a3cb97ea2"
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

class Clrsig < Formula
  desc "Contract Validation and Spec Conformance CLI"
  homepage "https://github.com/fuvito/api-workbench"
  version "0.28.3"
  license "MIT"

  on_macos do
    if Hardware::CPU.arm?
      url "https://github.com/fuvito/api-workbench/releases/download/v#{version}/clrsig-darwin-arm64"
      sha256 "6c53b0eea8ddc5205c2e24d1b89e23272f1848ee516a24c8f8df5a5f5f73b724"
    else
      url "https://github.com/fuvito/api-workbench/releases/download/v#{version}/clrsig-darwin-amd64"
      sha256 "45ee397783177886e013957a3da37e0112859099a7a1cc43c12ea66bf0ce1446"
    end
  end

  on_linux do
    url "https://github.com/fuvito/api-workbench/releases/download/v#{version}/clrsig-linux-amd64"
    sha256 "86900cc420dbdc63ec8abdf3b755e9bee866f41ff1470e14e7c73b168c91232b"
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

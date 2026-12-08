# Homebrew formula. This file is the source of truth. The release workflow
# copies it to the tap repo AvogadroSG1/homebrew-sesame-street-reader:
#
#   brew tap avogadrosg1/sesame-street-reader
#   brew install sesame-street-reader
#
# The release-prepare workflow rewrites the tag below. See docs/releasing.md.
class SesameStreetReader < Formula
  desc "Cognitive load and readability metrics for Markdown and English text"
  homepage "https://github.com/AvogadroSG1/sesame-street-reader"
  url "https://github.com/AvogadroSG1/sesame-street-reader.git", tag: "v0.1.1"
  license "MIT"
  head "https://github.com/AvogadroSG1/sesame-street-reader.git", branch: "main"

  depends_on "go" => :build
  depends_on "uv"

  def install
    pkg = "github.com/AvogadroSG1/sesame-street-reader/cmd"
    ldflags = "-s -w -X #{pkg}.version=#{version} -X #{pkg}.sidecarRoot=#{sidecar_root}"
    system "go", "build", *std_go_args(ldflags:)
  end

  # The binary carries the locked Python project. It builds the environment
  # and caches the pinned models under var, so an upgrade reuses them.
  def post_install
    sidecar_root.mkpath
    system bin/"sesame-street-reader", "sidecar", "install"
  end

  def sidecar_root
    var/"sesame-street-reader"
  end

  def caveats
    <<~EOS
      The Python sidecar and its models live in:
        #{sidecar_root}
      They take several GB. `brew uninstall` leaves them in place; remove
      that directory to free the space.

      If the sidecar step failed, the seven pure-Go metrics still work. Run
      this to try again:
        sesame-street-reader sidecar install
    EOS
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sesame-street-reader --version")
    (testpath/"doc.txt").write "The cat sat on the mat."
    assert_match "flesch_reading_ease", shell_output("#{bin}/sesame-street-reader analyze doc.txt")
  end
end

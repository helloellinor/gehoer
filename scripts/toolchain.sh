# The toolchain the browser build is made with, in one place:
# scripts/build-wasm.sh reads this (`. scripts/toolchain.sh`) and stops
# on any other version, and CI (.github/workflows/wasm.yml) installs
# this TinyGo and Homebrew's Emscripten, which build-wasm.sh checks.
# TINYWEB_ANY_TOOLCHAIN=1 builds with whatever is installed, to try
# another version; what is published is built with these.
#
# These built the live release (1.0.1023623, commit 8627002, built
# 2026-12-13): both were installed with Homebrew on 2026-12-12, the
# only versions on the Mac since, and that commit built again with them
# on 2026-12-19 gave the same page and, save a few instructions, the
# same wasm. Homebrew's Emscripten calls itself 7.0.5-git: the same
# release, built from its source.
TINYGO_VERSION=0.45.0
EMSCRIPTEN_VERSION=7.0.5

# the sha256 of tinygo$TINYGO_VERSION.linux-amd64.tar.gz from TinyGo's
# releases on GitHub, which CI unpacks (as GitHub gives it, checked
# 2026-12-19)
TINYGO_LINUX_SHA256=a8557e525b8b125b02ca52b6ece5ec3b\
d9bda8e6d9a04321a3b3a9c5c82bc8a8

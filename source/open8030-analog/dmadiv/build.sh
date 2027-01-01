#!/bin/sh
# Builds the VRX Pro's analog radio image and checks it: build.sh WORKDIR
# WORKDIR must not exist yet. Needs git, python3 and the build setup of Open8030's README ("Source build setup"),
# told by the environment; it fetches nothing itself but Open8030, and with a local OPEN8030_URL not even that:
#   ZEPHYR, TOOLCHAIN, PYTHON   Zephyr's tree, .../riscv64-zephyr-elf, a python with Zephyr's requirements
#   OPEN8030_URL   a clone or bundle of https://github.com/gehee/Open8030 holding the commit below
set -eu
here=$(cd "$(dirname "$0")" && pwd)
base=61f4dc7093f61049491fa8732141c7b1a8f32ad5
work=$1
aa=$here/open8030-analog.patch                                    # AnalogAscention's: beside this in the source package,
[ -e "$aa" ] || aa=$here/../../funk-analog-p1/0003-analogascention.patch   # the same change in the ground app's tree
: "${ZEPHYR:?}" "${TOOLCHAIN:?}" "${PYTHON:?}"
[ ! -e "$work" ] || { echo "$work is there already" >&2; exit 1; }
git clone -q --no-checkout "${OPEN8030_URL:-https://github.com/gehee/Open8030}" "$work"
cd "$work"
git checkout -q --detach "$base"
for p in "$aa" "$here/transmit-hold.patch"; do git apply --whitespace=nowarn "$p"; done
mkdir -p .local
python3 ./open8030 image --profile profiles/ascent-vrx-pro.c --output .local/analogascention-dmadiv.img \
	"--cflags=-DAR_FORCE_USB -DAR_RECEIVE_ONLY" --zephyr "$ZEPHYR" --toolchain "$TOOLCHAIN" --python "$PYTHON"
cd .local
sha256sum -c "$here/analogascention-dmadiv.img.sha256"
python3 -I "$here/check_image.py" analogascention-dmadiv.img
echo "image: $work/.local/analogascention-dmadiv.img"

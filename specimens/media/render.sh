#!/usr/bin/env bash
# Regenerate the silent specimen. Frame values use the dark surface and gold/cyan accents.
set -eu
cd "$(dirname "$0")"
wave='abs(Y-H/2-55*sin(X/72-N/10)*sin(PI*X/W))'
pulse='exp(-pow((X-W*N/120)/32,2))'
channel() {
  echo "$1+($2-$1+($3-$2)*$pulse)*(0.2*exp(-$wave/9)+0.8*exp(-pow($wave/2,2)))"
}
ffmpeg -loglevel error -y -f lavfi -i "nullsrc=s=640x360:r=24:d=5,format=gbrp,geq=r='$(channel 4 67 255)':g='$(channel 14 228 202)':b='$(channel 23 250 112)'" \
  -an -pix_fmt yuv420p -c:v libvpx-vp9 -threads 2 -crf 24 -b:v 0 signal.webm

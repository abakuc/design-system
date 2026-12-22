#!/bin/sh
# Rebuild the terminal derivatives from the approved public master.
set -eu
cd "$(dirname "$0")"
echo '27f4f8af5f7d495ed68ba5ad998a8483baf0ba3f80a9376a0a770f364d1c4822  origin.mp4' | sha256sum -c -
render() {
  ffmpeg -nostdin -v error -threads 2 -ss "$4" -t "$5" -i origin.mp4 -filter_threads 1 -map_metadata -1 \
    -vf "$2,scale=160:90:flags=area,setsar=1" -af "$3" \
    -c:v libx264 -threads 2 -pix_fmt yuv420p -crf 15 -c:a aac -b:a 128k -movflags +faststart -y "$1"
}
render terminal.mp4 'trim=duration=37,setpts=PTS-STARTPTS,fps=12' 'atrim=duration=37,asetpts=PTS-STARTPTS' 0 37
# Encode the accelerated tracks separately so buffering in one stream
# cannot block the decoder for the other.
tmp=$(mktemp -d)
trap 'rm -f "$tmp/clip.mp4" "$tmp/score.m4a"; rmdir "$tmp"' EXIT
ffmpeg -nostdin -v error -threads 2 -ss 16 -t 16 -i origin.mp4 -an -filter_threads 1 \
  -vf 'setpts=(PTS-STARTPTS)/4,fps=15,scale=160:90:flags=area,setsar=1' \
  -c:v libx264 -threads 2 -pix_fmt yuv420p -crf 15 "$tmp/clip.mp4"
ffmpeg -nostdin -v error -ss 16 -t 16 -i origin.mp4 -vn -filter_threads 1 \
  -af 'atempo=2,atempo=2,apad=pad_dur=0.2,atrim=duration=4,afade=t=in:d=0.12,afade=t=out:st=3.65:d=0.35' \
  -c:a aac -b:a 128k "$tmp/score.m4a"
ffmpeg -nostdin -v error -i "$tmp/clip.mp4" -i "$tmp/score.m4a" -map_metadata -1 \
  -c copy -movflags +faststart -y dive.mp4

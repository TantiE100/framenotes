import { execFileSync } from "node:child_process";
import { mkdirSync } from "node:fs";
import { dirname, resolve } from "node:path";
import { fileURLToPath } from "node:url";

const root = resolve(dirname(fileURLToPath(import.meta.url)), "..");
const output = resolve(root, "e2e/.media");
const font = "/System/Library/Fonts/Helvetica.ttc";

mkdirSync(output, { recursive: true });

function video(name: string, size: string, seconds: number, hue: string) {
  const timecode = `drawtext=fontfile=${font}:text='%{pts\\:hms}':fontsize=h/9:fontcolor=white:x=(w-text_w)/2:y=(h-text_h)/2`;
  const bar = "drawbox=x=0:y=ih-10:w=iw:h=10:color=0x2f4bd8:t=fill";
  execFileSync(
    "ffmpeg",
    [
      "-y",
      "-loglevel",
      "error",
      "-f",
      "lavfi",
      "-i",
      `color=c=${hue}:s=${size}:r=10:d=${seconds}`,
      "-f",
      "lavfi",
      "-i",
      `sine=frequency=220:sample_rate=44100:duration=${seconds}`,
      "-vf",
      `${bar},${timecode}`,
      "-c:v",
      "libx264",
      "-preset",
      "veryfast",
      "-crf",
      "34",
      "-pix_fmt",
      "yuv420p",
      "-c:a",
      "aac",
      "-b:a",
      "32k",
      "-shortest",
      "-movflags",
      "+faststart",
      resolve(output, name),
    ],
    { stdio: "inherit" },
  );
}

video("landscape.mp4", "640x360", 480, "0x1f2a4d");
video("vertical.mp4", "360x640", 60, "0x23352c");
video("clip.mp4", "640x360", 20, "0x3a2a2a");
execFileSync(
  "ffmpeg",
  [
    "-y",
    "-loglevel",
    "error",
    "-f",
    "lavfi",
    "-i",
    "sine=frequency=330:sample_rate=44100:duration=180",
    "-c:a",
    "aac",
    "-b:a",
    "32k",
    resolve(output, "audio.m4a"),
  ],
  { stdio: "inherit" },
);

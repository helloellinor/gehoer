"""Makes the voice lines of Gehør: one mp3 per line in assets/stemme.

A tool for making assets, not part of the game. It reads the lines from
cmd/voicelines and speaks them with Finn, Microsoft's Norwegian neural
voice (through edge-tts; only the fixed lines of the game are sent). Finn
is deep by nature, so he is only made warmer with ffmpeg: a fuller chest,
softer highs, compressed close to the microphone, and a little room.

  go run ./cmd/voicelines | <venv>/bin/python packaging/stemme.py [--alt]

--alt makes every line again; otherwise only the missing ones are made.
The service sometimes hangs up; each line is tried a few times, and a line
that still fails is left for the next run.
"""
import asyncio, os, subprocess, sys, tempfile, time

import edge_tts

OUT = "assets/stemme"
VOICE = NB = "nb-NO-FinnNeural"
EN = "en-US-AndrewNeural"  # the en- lines: warm, low, unhurried
RATE, PITCH = "-6%", "-3Hz"  # a touch slower and lower: close, not reading
FILTER = ",".join([
    "highpass=f=50",
    "equalizer=f=110:t=q:w=0.9:g=3.5",  # chest
    "equalizer=f=420:t=q:w=1.2:g=-2",   # less box
    "equalizer=f=3200:t=q:w=1.5:g=-2",  # softer edge
    "equalizer=f=9000:t=q:w=1:g=1.5",   # breath
    "acompressor=threshold=-22dB:ratio=3:attack=4:release=140:makeup=2",
    "aecho=0.85:0.5:28|55:0.08|0.05",   # a small warm room
    "apad=pad_dur=0.12",
    "loudnorm=I=-15:TP=-1.5:LRA=7",
])

# lines said together with a sound (Feil!, Kjapp deg! with the knock), and
# single words (a word to a tone, as an interval is played), start on the word
AT_ONCE = {"feil", "kjapp-deg", "en-wrong", "en-hurry-up"}
LEAD = "silenceremove=start_periods=1:start_threshold=-40dB:start_silence=0.005"


async def spoken(text, path, pitch):
    """Says text into path; gives when each word starts, in seconds."""
    comm = edge_tts.Communicate(text, VOICE, rate=RATE, pitch=pitch, boundary="WordBoundary")
    starts = []
    with open(path, "wb") as f:
        async for chunk in comm.stream():
            if chunk["type"] == "audio":
                f.write(chunk["data"])
            elif chunk["type"] == "WordBoundary":
                starts.append(chunk["offset"] / 1e7)
    return starts


def speak(text, path, pitch=PITCH):
    """Says text into path. A text with « | » in it is said whole, and only
    what comes after the bar is kept: a word said last in a sentence falls
    and settles, «Det var ein | oktav.», where said alone it rises, as a
    question."""
    before, bar, after = text.partition(" | ")
    head, keep_head, tail = text.partition(" <| ")
    for wait in (0, 2, 5, 10, 20):
        time.sleep(wait)
        try:
            if keep_head:
                # «Bra, <| rein kvint.»: the sentence said whole, only what
                # comes before the bar kept, with the pause after its comma
                whole = path + ".heil.mp3"
                starts = asyncio.run(spoken(head + " " + tail, whole, pitch))
                end = starts[len(head.split())] - 0.03
                subprocess.run(["ffmpeg", "-v", "error", "-y", "-i", whole, "-t", f"{end:.3f}",
                                "-c:a", "libmp3lame", "-q:a", "2", path], check=True)
                os.remove(whole)
                return
            if not bar:
                asyncio.run(edge_tts.Communicate(text, VOICE, rate=RATE, pitch=pitch).save(path))
                return
            whole = path + ".heil.mp3"
            starts = asyncio.run(spoken(before + " " + after, whole, pitch))
            keep = starts[len(before.split())] - 0.03  # a breath before the kept word
            subprocess.run(["ffmpeg", "-v", "error", "-y", "-ss", f"{max(0, keep):.3f}", "-i", whole,
                            "-c:a", "libmp3lame", "-q:a", "2", path], check=True)
            os.remove(whole)
            return
        except Exception as e:  # the service hung up: wait and try again
            err = e
    raise err


def make(text, out, pitch=PITCH):
    """One recording of text into out, as the game's own are made."""
    with tempfile.NamedTemporaryFile(suffix=".mp3") as tmp:
        speak(text, tmp.name, pitch)
        subprocess.run(["ffmpeg", "-v", "error", "-y", "-i", tmp.name, "-af", FILTER,
                        "-ar", "44100", "-ac", "1", "-c:a", "libmp3lame", "-q:a", "3", out], check=True)
    if " " not in text or " | " in text or " <| " in text:  # no breath before it: it lands with a sound
        trimmed = out + ".tmp.mp3"
        subprocess.run(["ffmpeg", "-v", "error", "-y", "-i", out, "-af", LEAD,
                        "-ar", "44100", "-ac", "1", "-c:a", "libmp3lame", "-q:a", "3", trimmed], check=True)
        os.replace(trimmed, out)


def main():
    if len(sys.argv) == 4 and sys.argv[1] == "--prov":
        # one try, for the pronunciation tool (cmd/pronounce): --prov TEXT OUT
        make(sys.argv[2], sys.argv[3])
        return
    again = "--alt" in sys.argv
    os.makedirs(OUT, exist_ok=True)
    for line in sys.stdin:
        # slug, text, and perhaps a pitch of its own (a word high, or falling)
        cols = line.rstrip("\n").split("\t")
        slug, text = cols[0], cols[1]
        pitch = cols[2] if len(cols) > 2 else PITCH
        out = os.path.join(OUT, slug + ".mp3")
        if os.path.exists(out) and not again:
            continue
        global VOICE
        VOICE = EN if slug.startswith("en-") else NB
        with tempfile.NamedTemporaryFile(suffix=".mp3") as tmp:
            try:
                speak(text, tmp.name, pitch)
            except Exception as e:  # leave it for the next round
                print("feila:", slug, e.__class__.__name__, file=sys.stderr, flush=True)
                continue
            subprocess.run(["ffmpeg", "-v", "error", "-y", "-i", tmp.name, "-af", FILTER,
                            "-ar", "44100", "-ac", "1", "-c:a", "libmp3lame", "-q:a", "3", out], check=True)
        if slug in AT_ONCE or " " not in text or " | " in text or " <| " in text:  # no breath before it
            trimmed = out + ".tmp.mp3"
            subprocess.run(["ffmpeg", "-v", "error", "-y", "-i", out, "-af", LEAD,
                            "-ar", "44100", "-ac", "1", "-c:a", "libmp3lame", "-q:a", "3", trimmed], check=True)
            os.replace(trimmed, out)
        print(slug, text, flush=True)
        time.sleep(1.5)


if __name__ == "__main__":
    main()

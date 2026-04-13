
<div align="center">

```
  █████╗ ███████╗███████╗██╗███████╗████████╗ █████╗ ███╗   ██╗████████╗      ██████╗ ███████╗
 ██╔══██╗██╔════╝██╔════╝██║██╔════╝╚══██╔══╝██╔══██╗████╗  ██║╚══██╔══╝     ██╔═══██╗██╔════╝
 ███████║███████╗███████╗██║███████╗   ██║   ███████║██╔██╗ ██║   ██║        ██║   ██║███████╗
 ██╔══██║╚════██║╚════██║██║╚════██║   ██║   ██╔══██║██║╚██╗██║   ██║        ██║   ██║╚════██║
 ██║  ██║███████║███████║██║███████║   ██║   ██║  ██║██║ ╚████║   ██║        ╚██████╔╝███████║
 ╚═╝  ╚═╝╚══════╝╚══════╝╚═╝╚══════╝   ╚═╝   ╚═╝  ╚═╝╚═╝  ╚═══╝   ╚═╝         ╚═════╝ ╚══════╝
```

### claudio-assistant-os — macOS personal assistant plugin for [Claudio](https://github.com/Abraxas-365/claudio)

**Reminders · Mail · Calendar · Obsidian Notes · Audio Transcription**

[![Go Version](https://img.shields.io/badge/go-1.21%2B-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![License](https://img.shields.io/badge/license-MIT-green.svg)](#license)
[![Platform](https://img.shields.io/badge/platform-macOS-lightgrey)](#requirements)
[![Pure Go](https://img.shields.io/badge/CGO-free-success)](#)

</div>

---

## What it does

`claudio-assistant-os` is a first-party [Claudio](https://github.com/Abraxas-365/claudio) plugin that gives the AI direct access to your macOS personal productivity apps — Apple Reminders, Apple Mail, Apple Calendar, your Obsidian vault, and audio/video transcription via OpenAI.

**Typical workflow:**

```
You: what meetings do I have this week?

→ AI calls plugin_claudio_assistant_os: cal ls --week
→ Plugin queries Apple Calendar via AppleScript
→ AI reads your events and gives you a clean summary

You: transcribe this meeting recording

→ AI calls plugin_claudio_assistant_os: transcribe file standup.m4a --lang es --diarize
→ Plugin sends file to OpenAI, returns speaker-labeled transcript
→ AI summarises action items
```

---

## Requirements

- [Claudio](https://github.com/Abraxas-365/claudio) installed
- macOS (uses AppleScript for Reminders, Mail, Calendar)
- [Obsidian](https://obsidian.md) (optional — required for `note` commands)
- Go 1.21+ (to build from source)
- `OPENAI_API_KEY` environment variable (required only for `transcribe`)

---

## Installation

**Build from source:**

```bash
git clone https://github.com/Abraxas-365/claudio-assistant-os
cd claudio-assistant-os
make install   # builds and copies binary into ~/.claudio/plugins/
```

**Or manually:**

```bash
go build -o ~/.claudio/plugins/claudio-assistant-os ./cmd/claudio-assistant-os
codesign --force --sign - ~/.claudio/plugins/claudio-assistant-os
```

Restart Claudio. The tool `plugin_claudio_assistant_os` will be auto-discovered.

---

## Commands

All commands use the format `plugin_claudio_assistant_os command=<domain> <subcommand> args="<args>"`.

---

### `rem` — Apple Reminders

#### `rem lists` — list all reminder lists

```
plugin_claudio_assistant_os command="rem lists"
```

#### `rem ls` — list reminders

```
plugin_claudio_assistant_os command="rem ls"
plugin_claudio_assistant_os command="rem ls" args="Personal"   # specific list
```

#### `rem add` — add a reminder

```
plugin_claudio_assistant_os command="rem add" args="Buy groceries Personal"
plugin_claudio_assistant_os command="rem add" args="Doctor appointment Work --date 2026-04-20 --time 10:00"
```

#### `rem done` — mark a reminder complete

```
plugin_claudio_assistant_os command="rem done" args="Buy groceries Personal"
```

---

### `mail` — Apple Mail

#### `mail accounts` — list configured mail accounts

```
plugin_claudio_assistant_os command="mail accounts"
```

#### `mail ls` — list inbox messages

```
plugin_claudio_assistant_os command="mail ls"
plugin_claudio_assistant_os command="mail ls" args="--unread --limit 10"
plugin_claudio_assistant_os command="mail ls" args="--account work@example.com"
```

#### `mail read` — read a message by index

```
plugin_claudio_assistant_os command="mail read" args="3"
```

Index refers to the position from the last `mail ls` result.

#### `mail search` — search all mail

```
plugin_claudio_assistant_os command="mail search" args="invoice January"
```

#### `mail send` — send an email

```
plugin_claudio_assistant_os command="mail send" args="--to bob@example.com --subject 'Hello' --body 'Hi Bob'"
plugin_claudio_assistant_os command="mail send" args="--to bob@example.com --subject 'Hi' --from me@work.com"
```

---

### `cal` — Apple Calendar

#### `cal calendars` — list all calendars

```
plugin_claudio_assistant_os command="cal calendars"
```

#### `cal ls` — list events

```
plugin_claudio_assistant_os command="cal ls"              # today (default)
plugin_claudio_assistant_os command="cal ls" args="--week"
plugin_claudio_assistant_os command="cal ls" args="--week --cal Work"
```

#### `cal next` — next upcoming event

```
plugin_claudio_assistant_os command="cal next"
```

#### `cal add` — add a calendar event

```
plugin_claudio_assistant_os command="cal add" args="Team standup --date 2026-04-15 --time 09:00"
plugin_claudio_assistant_os command="cal add" args="Sprint review --date 2026-04-20 --time 14:00 --duration 90 --cal Work"
```

---

### `note` — Obsidian Vault

#### `note today` — open or create today's daily note

```
plugin_claudio_assistant_os command="note today"
```

#### `note new` — create a new note

```
plugin_claudio_assistant_os command="note new" args="project-kickoff --project --tags planning,q2"
plugin_claudio_assistant_os command="note new" args="book idea --inbox"
```

Destination flags: `--area`, `--inbox`, `--project`, `--notes` (default).

#### `note ls` — list notes

```
plugin_claudio_assistant_os command="note ls"
plugin_claudio_assistant_os command="note ls" args="projects"
```

#### `note find` — search across the vault

```
plugin_claudio_assistant_os command="note find" args="meeting notes"
```

#### `note open` — open a note in Obsidian

```
plugin_claudio_assistant_os command="note open" args="project-kickoff"
```

---

### `transcribe` — Audio / Video Transcription

Requires `OPENAI_API_KEY`. Supported formats: `mp3`, `mp4`, `m4a`, `wav`, `webm`, `mpeg`, `mpga` (max 25 MB).

#### `transcribe file` — transcribe a file

```
plugin_claudio_assistant_os command="transcribe file" args="meeting.mp4"
plugin_claudio_assistant_os command="transcribe file" args="standup.m4a --lang es --diarize"
plugin_claudio_assistant_os command="transcribe file" args="interview.mp3 --prompt 'Claudio, AI, plugin' --format srt"
plugin_claudio_assistant_os command="transcribe file" args="audio.mp3 --model whisper-1 --format verbose"
```

**Options:**

| Flag | Description |
|------|-------------|
| `--lang <code>` | Language code (e.g. `en`, `es`). Omit for auto-detect |
| `--model <model>` | Model to use (see table below) |
| `--prompt <text>` | Context hint — domain terms, names, acronyms for better accuracy |
| `--format <fmt>` | Output format: `text` (default), `json`, `srt`, `vtt`, `verbose` |
| `--diarize` | Enable speaker labels (uses `gpt-4o-transcribe-diarize`) |

**Available models:**

| Model | Notes |
|-------|-------|
| `gpt-4o-transcribe-diarize` | Default — best accuracy + speaker labels |
| `gpt-4o-transcribe` | High accuracy, no diarization |
| `gpt-4o-mini-transcribe` | Faster, lower cost |
| `whisper-1` | Legacy; supports `verbose` word-level timestamps |

**Transcribe examples:**

```bash
# Basic transcript, auto-detect language
transcribe file meeting.mp4

# Spanish meeting with speaker labels
transcribe file standup.m4a --lang es --diarize

# SRT subtitles for a video
transcribe file video.mp4 --format srt

# Word-level timestamps (whisper-1 only)
transcribe file audio.mp3 --model whisper-1 --format verbose
```

---

## Makefile targets

```bash
make build    # build binary to ./claudio-assistant-os
make install  # build, copy to ~/.claudio/plugins/, and codesign
make clean    # remove build artifacts
```

---

## License

MIT

# Clip Harbor
<p align="center">
  <a href="https://github.com/gh4buzyan/ClipHarbor/releases/download/v3.0.0/ClipHarbor-v3.0.0-Win64.zip">
    <img src="https://img.shields.io/badge/Download_for_Windows-0078D4?style=for-the-badge&logo=windows&logoColor=white" alt="Download for Windows" height="45">
  </a>
</p>

<p align="center">
  <img src="https://img.shields.io/badge/version-3.0.0-6ce3cb?style=flat-square">
  <img src="https://img.shields.io/badge/platform-Windows_10%2F11-blue?style=flat-square">
  <img src="https://img.shields.io/badge/license-MIT-green?style=flat-square">
  <img src="https://img.shields.io/badge/built_with-Go-00ADD8?style=flat-square">
</p>

**A Windows desktop interface for yt-dlp.** Paste several video links, save just the segment you need, or turn the available captions into a searchable text file.

![Clip Harbor 3.0 download screen with video, MP3 and text options](docs/home.png)

## First launch

1. Download the Windows x64 ZIP from **Releases**, extract it and start **ClipHarbor-3.0.exe**. The build is unsigned. Review the source and verify the release before running it.
2. Open **Settings**. Clip Harbor looks for yt-dlp, FFmpeg, ffprobe and Deno. If any are missing, choose **Install missing tools** and review the confirmation. Windows may request approval.
3. Choose an existing writable folder. Save your preferred quality and caption language.
4. Paste one link per line and click **Download**. Keep the window open until the queue finishes. You can cancel an active job or retry a failed one.

Use only media you have permission to save. Availability depends on each site. Clip Harbor does not import cookies, provide account access or remove DRM.

## What you can save

| Output | How it works |
| --- | --- |
| Video | Choose the best available version or prefer 2160p, 1080p, 720p or 480p. The source determines actual quality. |
| MP3 | Convert audio at 192 kbps. |
| Subtitles | Save a separate SRT file in English, German, Armenian, Russian, French, Spanish, Italian or Arabic when offered. |
| Transcript | Save plain text from existing captions, including automatic captions. Select **Text only** to skip the media. |
| Clip | Set start and end times like `01:20` and `02:45`. Subtitle times shift to the new starting point. |

Preview can show the title, thumbnail, duration and estimated full-source size. Some sites omit these fields. A playlist link selects one item. For a batch, supply individual links. Each job uses the settings selected when it enters the queue.

## Setup and updates

![Settings panel with an example folder, language preferences and tool status](docs/settings.png)

Clip Harbor runs on **Windows 10 or 11 x64**. It uses Edge or Chrome for its window and falls back to the default browser. End users do not need Go, Node.js or a terminal.

[WinGet](https://learn.microsoft.com/windows/package-manager/winget/) handles installation and updates. Only three package IDs are requested.

| Package | Role |
| --- | --- |
| `yt-dlp.yt-dlp` | Finds and downloads media |
| `Gyan.FFmpeg` | Provides FFmpeg and ffprobe for processing |
| `DenoLand.Deno` | Supports JavaScript processing by yt-dlp |

Setup can install additional dependencies declared by WinGet packages. Installation and updates accept WinGet source and package agreements after confirmation. These are shared installations. Updating them can affect other applications. **Weekly updates** are off by default. When enabled, Clip Harbor requests upgrades at launch if at least seven days have passed since the last successful check. This does not update Clip Harbor itself or schedule a background service.

## Troubleshooting

| Symptom | Try this |
| --- | --- |
| WinGet unavailable | Install or update Microsoft App Installer, then restart Clip Harbor. You can also install the tools yourself and put them on PATH. |
| Tool still missing | Reopen the app after installation. Check that the command is on PATH. WinGet may not manage a manually installed tool. |
| Video unavailable | Verify the direct public link and update the tools. Login, region and rate restrictions can still apply. |
| Missing captions | Try another language. The app does not transcribe speech or translate text. |
| Trim fails | Try the complete video. Range support and frame accuracy depend on the stream. |
| Cannot save | Choose an existing writable local folder. Canceled jobs may leave partial files. |

## Privacy and architecture

The Go executable embeds the HTML, CSS and JavaScript. A local HTTP server listens on a random loopback port and checks the session token and origin for actions. The browser sends jobs to Go, which launches yt-dlp directly with an argument list. yt-dlp invokes FFmpeg as needed. The server exits after roughly 2½ minutes without contact when idle.

Settings and up to 200 successful jobs are saved under `%APPDATA%\ClipHarbor`. A history entry contains a filename, date and optional note. Turning history off stops new entries. Use **History → Clear history** to remove previous entries without deleting downloads. The queue stays in memory. Preview and downloads contact the requested sites and thumbnail hosts. Software setup contacts WinGet and its package sources.

## Build and contribute

Install Go 1.25 or newer, Node.js 22 or newer, npm and Git Bash. From a clean checkout run

```bash
go test ./...
go vet ./...
bash build.sh
```

The build produces a Windows x64 executable, instructions, notices and checksum in `dist/`. GitHub Actions runs tests on Windows and uploads the folder as a build artifact. Publishing a release is a separate manual step. See [release checks](docs/RELEASING.md) and [changes](CHANGELOG.md).

Development used OpenAI ChatGPT and Codex for design, code, icon artwork, tests and documentation. The interface screenshots were captured in a Chromium test session with simulated WinGet responses and an example download path.

Clip Harbor is distributed under the [MIT License](LICENSE). See [third-party notices](THIRD_PARTY_NOTICES.md) for Go and the separate tools.

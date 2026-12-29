# Third-party notices

Clip Harbor runs separate programs installed on your computer. The releases
do not include those programs. Their terms apply independently.

- [yt-dlp](https://github.com/yt-dlp/yt-dlp#license) handles extraction and downloads. See the licensing notes for the particular executable.
- [FFmpeg and ffprobe](https://ffmpeg.org/legal.html) handle media processing. Terms vary by build.
- [Deno](https://github.com/denoland/deno/blob/main/LICENSE.md) provides a JavaScript runtime.
- [WinGet](https://github.com/microsoft/winget-cli) optionally manages installed packages.
- The build uses [resedit](https://github.com/jet2jet/resedit-js) and pe-library to embed the icon. These packages run only at build time.

## Go runtime and standard library

The Windows executable includes Go code under the following terms from [the Go project](https://go.dev/LICENSE).

```
Copyright 2009 The Go Authors.

Redistribution and use in source and binary forms, with or without
modification, are permitted provided that the following conditions are
met:

   * Redistributions of source code must retain the above copyright
notice, this list of conditions and the following disclaimer.
   * Redistributions in binary form must reproduce the above
copyright notice, this list of conditions and the following disclaimer
in the documentation and/or other materials provided with the
distribution.
   * Neither the name of Google LLC nor the names of its
contributors may be used to endorse or promote products derived from
this software without specific prior written permission.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
"AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
(INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
```

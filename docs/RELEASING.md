# Release checklist

## First push

Create an empty GitHub repository named ClipHarbor. Extract the source archive, including the hidden .github directory. Open a terminal in the folder containing go.mod. Replace YOUR-USERNAME in the remote URL.

```bash
git init -b main
git add .
git status
git commit -m "Prepare Clip Harbor 3.0 for Windows"
git remote add origin https://github.com/YOUR-USERNAME/ClipHarbor.git
git push -u origin main
```

Review staged files before committing. Exclude downloads, credentials, personal settings and compiled binaries. Confirm the MIT licensing choice and rights to publish. Use the GitHub Actions artifact for distribution after the Windows build passes.

## Windows checks before release

- [ ] Start the unsigned executable on a Windows x64 test machine. Confirm the icon, app window and no PowerShell console.
- [ ] Test with tools already installed and with a clean Windows profile. Confirm setup requests only missing tools and handles an unavailable WinGet.
- [ ] Cancel setup before confirmation. Try a manual upgrade and verify the already-current case. Check that automatic upgrades require opt-in.
- [ ] Browse to a folder containing spaces. Save, relaunch and verify the path, quality and language.
- [ ] Preview a permitted public YouTube video and Instagram Reel. Queue both, cancel a job and retry.
- [ ] Verify playback, MP3, clip duration, SRT timestamps and TXT contents. Test missing subtitles.
- [ ] Disable history, then clear existing records and confirm downloaded files remain.
- [ ] Extract the release archive and compare the EXE hash to SHA256SUMS.txt.

## GitHub Releases

Create a draft tagged `v3.0.0` from the tested commit. Use the title **Clip Harbor 3.0 for Windows**. Copy the 3.0 section of the changelog and mention the unsigned executable, WinGet requirement for setup and known limitations. Attach the Windows ZIP containing the EXE, notices, instructions and checksum. Review the draft before publishing. Report which Windows builds and sources were tested.

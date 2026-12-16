# Encrypted Notepad II

This is a spiritual successor to the "Encrypted Notepad" app [previously developed on SourceForge](https://sourceforge.net/projects/enotes/) by the same author. The goal is still the same: *"Encrypted Notepad II" does only one thing, but aims to do it perfectly - a Notepad-like simple text editor where files are saved (and later loaded) encrypted with industrial strength algorithms*. No ads, no network connection required, no bloat, just run it. If you know how to use the Windows Notepad app, you know how to use this app. It's a Notepad clone where the file format is PGP's symmetrically encrypted ASCII-armoured (`.asc`) data.

![Screenshot of the Windows app](screenshot.png)

![Screenshot of the Android app](screenshot-android.png)


This app works on old-fashioned files - not internal databases, not proprietary storage, not even SQLite. There's nothing to import or export. Each document is its own file, saved in the encrypted OpenPGP ASCII-armoured format. That's it.

# Current Status

Alpha version 0.7 - encryption is complete; the desktop UI now includes theming, Find & Replace, Markdown preview, and session lock.

# An Experiment in Sustainable Open Source

*Note from the author*

> I am an Open Source veteran. I've put my code out there since before GitHub existed, and you can see my (early and embarrasing) work on SourceForge. All this time, I did it because I made something I want to share with the world, without expecting anything in return. But that isn't really sustainable. Software needs to be maintained. Bitrot is real. Operating systems get updated and move on, and once published, apps might not even run in a decade. That's what's happened with the original Encrypted Notepad.

> Encrypted Notepad II is my experiment in combining Open Source with a business model. The source code in its entirety is on GitHub, but the binaries are not. If you want to build them yourself, you are welcome to. If Linux distro maintainers want to include it, they are also welcome to. But if you want to download binaries for Windows, Android, or even Linux (and possibly MacOS and IOS too) - I'm going to charge for that. Not as a subscription, but as a one-time payment with a lifetime of upgrades.

The experiment has failed. There's not enough interest for this type of paid software. So I've set up automated CI releases. GitHub issues is the only support available.

# The Android version

The Android version doesn't share source with the main desktop one, but is otherwise compatible with it. Since the paid experiment has failed, I have no plans to pay for the Google Play Store to host the app. You're on your own.

# Building Encrypted Notepad II

You will need Go 1.27+ installed. After cloning the repo, run:

```
go build
```

On Windows, build as a GUI app (no console window):

```
go build -ldflags="-H windowsgui" -o EncryptedNotepad2.exe
```

and run:

```
./EncryptedNotepad2
```

You can open a file from the command line (`EncryptedNotepad2 notes.asc`). Desktop settings are stored in the user config directory (`EncryptedNotepad2/config.json`).

## Note: Linux dependancies

For Linux builds, you'll also need the following packages installed before building:

* `xorg-dev`

## CI builds

GitHub Actions builds Linux and Windows binaries on every push/PR to `master` (only the latest CI artifacts are kept). Pushing a version tag (`v*`, e.g. `v0.6`) publishes a permanent [GitHub Release](https://github.com/ivoras/EncryptedNotepad2/releases) with those binaries.

# Encryption

The files are encrypted using AES-256 and stored in the PGP/OpenPGP `.asc` format, that is interoperable with any other tool using the same standard. The OpenPGP and general crypto libraries used are:

* [ProtonMail's libraries](https://github.com/ProtonMail)
* [CloudFlare's circl](https://github.com/cloudflare/circl)
* [Golang's x/crypto](https://golang.org/x/crypto)

Feel free to inspect `go.mod` for details.

# Compatible Tools

## OpenPGP - gpg / pgp

Example to encrypt this readme from command line:

    gpg --pinentry-mode loopback --no-tty --no-verbose --fixed-list-mode --batch --with-colons --symmetric --cipher-algo AES256 --armor --passphrase test README.md

This will create README.md.asc, use `-o-` for stdout.

Alternatively prompt for password by removing `--passphrase`

To decrypt file above (to stdout), or any `*.asc` files from EncryptedNotepad2 issue:

    gpg --pinentry-mode loopback --no-verbose --decrypt --passphrase test  README.md.asc
    gpg --pinentry-mode loopback --no-verbose --decrypt README.md.asc


## OpenKeychain

[OpenKeychain (for Android)](https://github.com/open-keychain/open-keychain)

Mobile options, can encrypt/decrypt files and the clipboard, as well as Share-To Intent.

## GpgFrontend

Cross platform desktop (QT) from [GpgFrontend](https://github.com/saturneric/GpgFrontend/)

## EncryptPad

[EncryptPad](https://github.com/evpo/EncryptPad) Cross platform desktop (QT)
this is similar to EncryptedNotepad2 but doesn't have mobile support


## Puren Tonbo

[Puren Tonbo](https://github.com/clach04/puren_tonbo) is a cross platform
suite of tools. The main features are grep-like tool(s) for searching
encrypted files, along with some integrations with text editors
([Vim](https://www.vim.org/) and [SciTE](https://scintilla.org/SciTE.html))
and [Git](https://git-scm.com/) for diff'ing encrypted files.

To search plain text files, use standard `grep` or `ptgrep`

    grep cipher *
    ptgrep cipher .

To search for encrypted and plain text files:

    ptgrep cipher . -e -p test
    ptgrep cipher . -e

Remove the `-p` flag to manually type in password.


# F.A.Q.

## Will you support other encryption algorithms?

No. Really, there's no need to. Either you trust AES, and in that case this is what you want, or you don't, in which case you most likely don't need this tool.

## Will you support more file formats (other than OpenPGP ASCII-armoured messages)?

Maybe - depends if there's a good use case and enough people want it.

## What is the actual cipher mode of AES-256 used in Encrypted Notepad II?

When saving in OpenPGP's message format (the `.asc`) files, the mode is dictated by the OpenPGP spec. It is [OCFB-MDC](https://web.archive.org/web/20231230093732/https://articles.59.ca/doku.php?id=pgpfan:mdc). It is an AEAD mode, providing tamper protection as well as encryption.

## Why is the UI not native?

The desktop app is written in Go with Tk 9 (the Azure light/dark theme). That keeps a single portable binary without a JRE or Chromium runtime. Native menus, a compact toolbar, Find & Replace, Markdown highlighting/preview, and Light/Dark/System themes are built in.

# Changelog

* v0.7 - Desktop UI overhaul: menu bar, Azure light/dark/system themes, Find & Replace, line numbers, zoom, persistent settings, Markdown highlighting and split preview, password strength meter, Change Password, and session lock / auto-lock
* v0.6 - Require Go 1.27; wipe session passwords from memory; Windows GUI build (no console); fix Find crash; focus editor on startup; dependency updates
* v0.5 - Rewritten the desktop app with the TK UI, rewritten the Android app to be native
* v0.4 - If the filename isn't given a file extension while saving, the default ".asc" extension will be used.

# Stargazing

<a href="https://www.star-history.com/?type=date&repos=ivoras%2FEncryptedNotepad2">
 <picture>
   <source media="(prefers-color-scheme: dark)" srcset="https://api.star-history.com/chart?repos=ivoras/EncryptedNotepad2&type=date&theme=dark&legend=top-left" />
   <source media="(prefers-color-scheme: light)" srcset="https://api.star-history.com/chart?repos=ivoras/EncryptedNotepad2&type=date&legend=top-left" />
   <img alt="Star History Chart" src="https://api.star-history.com/chart?repos=ivoras/EncryptedNotepad2&type=date&legend=top-left" width="100%" />
 </picture>
</a>

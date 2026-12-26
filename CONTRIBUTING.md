# Contributing - TarkovMapTracker

> [!WARNING]  
> **No vibe coded pull requests.** I do not endorse vibe coded (fully AI generated) code: my app was handmade, and I won't accept those kinds of PRs. If you want a feature, please [open an issue](https://github.com/M4elstr0m/TarkovMapTracker/issues) so I can add it to my app.

## Requirements

- [Go](https://go.dev/), [Node.js](https://nodejs.org/) and the [Wails v3 CLI](https://v3.wails.io/) (`wails3`)
- [just](https://github.com/casey/just) and `zip`
- Linux: `gtk3` and `webkit2gtk-4.1`
- Docker with the `wails-cross` image (`wails3 task setup:docker`), only to build for macOS from another OS

## Commands

Develop with live reload:

```sh
wails3 dev
```

Run:

```sh
just run
```

Build for every OS:

```sh
just build
```

Package the `.zip` files under `dist/`:

```sh
just dist
```

Release (dry run unless `--draft` or `--publish` is given, from `main` only):

```sh
just release vX.Y.Z
```

> [!IMPORTANT]  
> A release needs its notes in `docs/release-notes/vX.Y.Z.md`, and it syncs `version.go` and the executable details

## Forks exist to contribute back

This repository is licensed under the PolyForm Strict License, forking it does not grant you the right to distribute or maintain your own version, modified or not. Fork it to prepare a change, open a pull request against this repository, then delete your fork once it is merged or closed.

## How to contribute

1. Fork the repository and create a branch off `main`.
2. Make your change.
3. Open a pull request describing what it does and why.
4. A maintainer will review it. There's no guarantee of acceptance, feedback and iteration are part of the process.

You can also request a feature by opening a discussion or an issue on Github. This is a good way to contribute to this project.

## Contributor agreement

By submitting a pull request, or otherwise contributing code, documentation, or any other material to this repository ("Contribution"), you agree to the following, without needing to sign anything separately:

1. **Grant of rights.** You grant M4elstr0m a perpetual, worldwide, irrevocable, royalty-free license to use, reproduce, modify, distribute, sublicense, and relicense your Contribution, in whole or in part, for any purpose, including commercial purposes.
2. **Originality.** You confirm the Contribution is your own original work, or that you otherwise have the right to submit it under these terms.
3. **No obligation.** M4elstr0m is not obligated to use, merge, or maintain your Contribution.

Opening a pull request against this repository constitutes your agreement to these terms.

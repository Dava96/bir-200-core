# BIR-200 Core

[![Release v1.0.0](https://img.shields.io/badge/release-v1.0.0-blue)](https://github.com/Dava96/bir-200-core/releases/tag/v1.0.0)
[![Go 1.27.4 or newer](https://img.shields.io/badge/Go-1.27.4%2B-00ADD8?logo=go&logoColor=white)](go.mod)
[![Go CI](https://github.com/Dava96/bir-200-core/actions/workflows/go.yml/badge.svg?branch=main)](https://github.com/Dava96/bir-200-core/actions/workflows/go.yml)

BIR-200 Core is the Go library behind the BIR-200 desktop editor for the BOSS IR-200 amp and cabinet pedal. [Desktop editor](https://github.com/Dava96/bir-200)

## Install

Use Go 1.27.4 or later and configure Git access to this private repository. Include `github.com/Dava96/bir-200-core` in `GOPRIVATE`. From your Go project, run the following command to pin the library.

```sh
go get github.com/Dava96/bir-200-core@v1.0.0
```

## Choose a workflow

| If you want to | Start here |
| --- | --- |
| Edit an `.alb` backup, share patches, or import WAV impulse responses | [Work with backup files](docs/library-guide.md) |
| Audition and save patches, change settings, or back up and restore a connected pedal | [Work with a pedal over USB MIDI](pedal/README.md) |
| Capture the pedal's audio response | [Measure the response](response/README.md) |
| Preview the amp and cabinet response without a pedal | [Estimate the response](response/estimate/README.md) |
| Verify a desktop edit through a saved bank or a connected pedal | [Run a patch round-trip test](tools/patch-roundtrip/README.md) |

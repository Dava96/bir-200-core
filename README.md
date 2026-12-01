# BIR-200 Core

[![Release v1.0.0](https://img.shields.io/badge/release-v1.0.0-blue)](https://github.com/Dava96/bir-200-core/releases/tag/v1.0.0)
[![Go 1.27.4 or newer](https://img.shields.io/badge/Go-1.27.4%2B-00ADD8?logo=go&logoColor=white)](go.mod)
[![Go CI](https://github.com/Dava96/bir-200-core/actions/workflows/go.yml/badge.svg?branch=main)](https://github.com/Dava96/bir-200-core/actions/workflows/go.yml)

BIR-200 Core is the Go library behind the [BIR-200 desktop editor](https://github.com/Dava96/bir-200) for the BOSS IR-200 amp and cabinet pedal.

- Read, validate and edit `.alb` backups, exchange patches and import WAV impulse responses. [Library guide](docs/library-guide.md)
- Audition and save patches, edit device settings and back up or restore the pedal over USB MIDI. [Pedal guide](pedal/README.md)
- Measure the pedal’s audio response or estimate it offline from amp and cabinet settings. [Response guide](response/README.md)

## Install

With Git access to this repository, include `github.com/Dava96/bir-200-core` in your `GOPRIVATE` setting, then run

```sh
go get github.com/Dava96/bir-200-core@v1.0.0
```

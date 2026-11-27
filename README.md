# BIR-200 Core

Shared Go library for the [BIR-200 desktop editor](https://github.com/Dava96/bir-200) and future preset-sharing API.

## Planned scope

- Read and write IR-200 .alb banks while preserving unmapped data.
- Organize parameter handling by domain, including amp, EQ, cabinet, noise suppressor, and send/return, with shared hexadecimal decoding.
- Import and export one or more presets.
- Reserve the IR domain for future WAV conversion and IR transfer. Preserve existing IR data during ordinary bank edits.

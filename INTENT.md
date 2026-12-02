# Project intent

This fork of `barnabasJ/sctui` provides a SoundCloud terminal client for personal
use. Its established scope is search, audio playback, and access to the signed-in
account's playlists and favorites through an existing Firefox session.

Users should be able to navigate large libraries with the keyboard and mouse,
seek and switch tracks, and receive accurate feedback when playback or account
operations fail. The executable is named `sctui-go` so it can coexist with the
separate Rust implementation.

Nix supplies reproducible builds and the complete `./test` entry point. Network
behavior should have deterministic fixtures; a passing fixture does not establish
that a live browser session can perform the same operation. DRM-only playback
is unsupported and must report that limitation without extracting keys or media.

These intentions are recovered from the README and the existing plan at d7d484e.
Favorite mutation through the recovered browser session remains unresolved.
Text-input replacement, virtual-terminal tests, dependency upgrades, and library
filters retain their explicit deferral until reprioritized.

See [PLAN.md](PLAN.md) for work and [prior context](docs/plan_context/legacy-plan.md)
for acceptance criteria and recorded alternatives.

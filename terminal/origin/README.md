# Origin for command-line tools

Use this source component independently of the browser bundle. Pin the reviewed
design-system commit in your build and commit the consumer lockfile. The
component requires Rust 1.85.1 or later and Ratatui 0.29. No application
repository, video decoder or network connection is needed for playback.

## Rust

From the consuming crate run the following with a full reviewed commit SHA.

```sh
cargo add abakuc-origin --git https://github.com/abakuc/design-system.git --rev "$DESIGN_SYSTEM_REV"
```

```rust
fn main() -> std::io::Result<()> {
    abakuc_origin::Project {
        name: env!("CARGO_PKG_NAME"),
        version: env!("CARGO_PKG_VERSION"),
        revision: option_env!("BUILD_REVISION").unwrap_or("unknown"),
        description: env!("CARGO_PKG_DESCRIPTION"),
        website: "https://abakuc.com",
        repository: env!("CARGO_PKG_REPOSITORY"),
    }.standalone(None)
}
```

Use `project.show(&mut terminal, None)` inside an existing Ratatui session.
For plain output use `project.lines().join("\n")`. Supply the application
version without a leading v and a short build revision. Use printable ASCII.
The full layout needs 48 columns and 18 rows. Wider metadata may be clipped
in the terminal. Plain output keeps all fields.

## Go and other hosts

Build the helper from this directory with `cargo build --locked --release`.
Ship the executable with the host. Pass six arguments directly and inherit
the terminal. Use the host's build values, including its actual licence if shown.

```go
cmd := exec.Command(helperPath, name, version, revision, description, website, repository)
cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
return cmd.Run()
```

The first key skips to the wave. The next key dismisses it.
Set REDUCE_MOTION=1 for a still screen or NO_COLOR=1 for monochrome.
When either stdin or stdout is redirected the helper prints plain details
and exits immediately. For optional audio, supply the verified local
[terminal.mp4](../../media/origin/v1/README.md) path via ABAKUC_ORIGIN_SCORE
or pass Some(path) in Rust. FFplay plays the 37-second score at double speed.
The caller controls acquisition and checksum verification.

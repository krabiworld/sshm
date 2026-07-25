# sshm

Blazingly fast SSH manager written on [Bubble Tea](https://github.com/charmbracelet/bubbletea).

## Installation

You can download the binary from the [GitHub Releases](https://github.com/krabiworld/sshm/releases).

### Homebrew (macOS/Linux)

```sh
brew install --cask krabiworld/tap/sshm
```

## Building from source

```sh
CGO_ENABLED=0 go build -ldflags="-s -w" -trimpath -o sshm ./cmd/sshm
```

## Supported platforms

- macOS
- Windows
- Linux (with [Secret Service](https://specifications.freedesktop.org/secret-service/latest/))

## Dependencies (if you want to use passwords)

### macOS/Linux

- sshpass

### Windows

- [xhcoding/sshpass-win32](https://github.com/xhcoding/sshpass-win32), or
- [Cygwin](https://cygwin.com/) with [sshpass](https://cygwin.com/packages/summary/sshpass.html), or
- [MSYS2](https://www.msys2.org/) with [sshpass](https://packages.msys2.org/packages/sshpass)

## License

See [LICENSE](LICENSE) file.

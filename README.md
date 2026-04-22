# Tunnel Engine

Userspace Go implementation of the Aqua packet tunnel transport with
built-in DPI-evasion features. Compiled into a C static archive
(`libpt-go.a`) and linked into the iOS/macOS Network Extension of the
Potok VPN client at build time.

## Building

```
make
```

Produces `libpt-go.a` for the current `$GOOS`/`$GOARCH`.  Host Xcode
projects set `ARCHS` and `PLATFORM_NAME` via their build pipeline.

## License

Copyright © 2026 Potok VPN. All rights reserved.

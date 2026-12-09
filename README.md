# winswx

A native Windows service manager built with [MyGo](https://github.com/egoist/mygo)
and [WinSW](https://github.com/winsw/winsw). The interface is drawn natively
by MyGo, with no web view or embedded browser. Each directory under the user
data's `services` directory is a service, and holds its WinSW XML
configuration.

The app shows in English or Chinese, following the system language by
default; the globe button in the title bar switches between them.

[中文说明](README.zh-Hans.md)

## Build

The WinSW executable the app ships is not in the repository: `.gitignore`
keeps `resources/bin/winsw.exe` out, so fetch it before building or testing:

```sh
go run ./scripts/fetch-winsw    # or: go generate ./...
```

The script downloads WinSW v3.0.0-alpha.11 from its GitHub release, checks
its SHA-256 and writes it to `resources/bin/winsw.exe`. It does nothing
when the file is already there.

Building needs Go 1.27.3 or later (the minimum `go.mod` names). Develop and
build with the MyGo CLI pinned there:

```sh
go tool mygo dev
go tool mygo build
```

Tests:

```sh
go test ./...
```

## Updates

Installed apps update themselves from the signed releases on GitHub: they
check ten seconds after launch, then once a day, and offer to install a
newer version. `mygo build` signs the update with the key in the
`MYGO_UPDATER_PRIVATE_KEY` secret of the repository, which must match
`updates.publicKey` in `mygo.json`. Keep that key: installed apps accept
only updates signed with it. Apps installed before the feature existed
need one manual install of a version that has it. The update window
follows the app's language; its release notes are the version's section
in `CHANGELOG.md`, written in Chinese. Add the version's `## <version>`
section before releasing.

## Data

The app keeps its data in `%AppData%\winswx`:

```
%AppData%\winswx\
├── bin\
│   └── winsw.exe          the wrapper services are installed from
└── services\
    └── <name>\
        ├── <name>.xml    the WinSW configuration
        └── *.log         the service's logs
```

Services run from `bin\winsw.exe` in the user data directory, not from the
app's own files, so a running service does not keep the app from being
updated or uninstalled. Services installed by earlier versions registered
the app's own copy; reinstall them once to move them over.

The app also keeps small state files there: `locale` (the language it
shows), `window-state.json` (the window's position and size),
`updater.json` (when it last checked for updates), and `firewall-notice`
(an empty marker that the first-run notice was shown).

winswx does not change firewall rules. On first launch it explains that a
service which must accept connections from other computers can be run once
so Windows can ask for permission, or be given an allow rule in Windows
Firewall.

Installing, starting and stopping services needs administrator rights; run
the app elevated for those operations.

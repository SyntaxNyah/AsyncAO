# Where your data is

| System | Folder |
|---|---|
| Windows | `config-qt`, next to `asyncao.exe` |
| Linux, AppImage | `~/.local/share/AsyncAO-Qt` |
| Linux, Flatpak | `~/.var/app/io.github.SyntaxNyah.AsyncAO.Qt/data/AsyncAO-Qt` |
| macOS | `~/Library/Application Support/AsyncAO-Qt` |

On Windows the program and everything of yours are in one folder, which you can copy to another computer.

| In it | |
|---|---|
| `settings.json` | the settings, with your saved servers and hotkeys |
| `wardrobe.json` | your favourite characters |
| `inventories` | your own evidence, in the format of AO2-Client |
| `themes` | your themes, and the sizes you gave to panels |
| `logs` | what was said on servers, and the demos of your visits |
| `cache` | downloaded files. You can delete it while AsyncAO is closed |
| `asyncao.log`, `asyncao.previous.log` | what the program did, for bug reports. They can hold names of servers and folders |

The folders `packages` and `fonts` for your own files are next to `asyncao.exe` on Windows, and in the folder above on
Linux and macOS.

Close AsyncAO before you change `settings.json`. Passwords are not in it: they are in the password store of your system.

## After AsyncAO 2

This version does not read the settings of AsyncAO 2. When AsyncAO 2 updated itself to this version on Windows or macOS,
the first start moves it into the folder `asyncao-2` next to the program, with its settings, themes, logs, recordings,
screenshots and playlists. **Nothing is deleted.**

- On Windows AsyncAO 2 still starts from there: open `asyncao.exe` in `asyncao-2`.
- On macOS its updater deletes the old program itself. Download version 2.3.0 from the
  [release page](https://github.com/SyntaxNyah/AsyncAO/releases/tag/v2.3.0) and unpack it into `asyncao-2`.
- `packages` stays where it is, because this version uses it too. For AsyncAO 2, copy it into `asyncao-2`.
- Settings and downloads that AsyncAO 2 kept in your user folder stay there, and it still finds them.

Delete `asyncao-2` when you no longer need it. Its downloads are in `%LOCALAPPDATA%\AsyncAO` on Windows and in
`~/Library/Caches/AsyncAO` on macOS.

When another program is in the same folder, such as AO2-Client, everything stays where it is, and AsyncAO 2 is
`asyncao-2.exe` there. Nothing is touched when AsyncAO 2 is in another folder, or on Linux, where its updater only opens
the release page.

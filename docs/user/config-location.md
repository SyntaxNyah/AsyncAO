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

AsyncAO 2 keeps its data in other folders. This version neither reads nor changes them.

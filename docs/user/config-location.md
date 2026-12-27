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
the first start

- moves everything of yours into the folder `asyncao-2-data` next to the program: its settings, themes, logs,
  recordings, screenshots, playlists and exported settings. Nothing in it is deleted; remove the folder when you no
  longer need it;
- deletes its libraries, its downloaded files, and its entry for notifications in Windows.

`packages` stays where it is, because this version uses it too. A folder that you chose for the downloads yourself also
stays.

Otherwise nothing of AsyncAO 2 is touched. That is so when it is in another folder, and on Linux, where its updater only
opens the release page.

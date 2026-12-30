AsyncAO, Qt preview
===================

A preview of the new AsyncAO, a client for Attorney Online 2. Things are missing and there will be bugs.

Start: unpack the whole folder to a place of your own, such as the desktop, and start asyncao.exe.
Windows may warn about an unknown publisher, because the program is not signed: "More info", then "Run anyway".
It needs a 64-bit Windows 10 (1809 or newer) or Windows 11.

- It connects only to servers with WebSocket.
- Settings, favourites and logs are in the folder config-qt next to the program. If AsyncAO 2 updated itself to this
  version, all of it is in the folder asyncao-2, where it can still be started. This version does not read its settings.
- Your own characters, sounds and more go into the folder packages next to the program, each package a folder.
- Fonts belong to the theme; "OpenDyslexic" is a variant of it in the settings, under Theme. Fonts that chatboxes of
  characters ask for go into the folder fonts next to the program.
- Edges of panels can be pulled to another size; a double click takes that back, and "Reset UI"
  in the settings takes back all of them. The sizes are in config-qt/themes, in the folder of the theme in use, as
  user.css, where you can add style rules of your own.
- To make your own theme: Settings, Theme, choose "Starter", then "Copy this theme". The folder of the copy opens.
  What you save there shows at once, and its README.md explains everything, with pictures in a Markdown viewer.
  Should a theme make the program unusable, start it with: asyncao.exe --theme default
- Visits to servers can be watched again and saved as MP4 videos: "Logs" in the server list. They are kept in
  config-qt/logs with everything that was said, so think of the others before you share one.
- When something goes wrong, config-qt/asyncao.log and asyncao.previous.log help. They can hold names of
  servers and folders on your computer, so read them before you share them.
- To remove it, delete the folder. Saved passwords stay in the Windows Credential Manager, unless you
  forget them first: Settings, Accounts.

AsyncAO is free software under the GNU General Public License, version 3 or later (licenses/AsyncAO-GPL-3.0.txt,
there after the first start).
Its source is at https://github.com/SyntaxNyah/AsyncAO. The libraries it uses and their licences are listed in
licenses/THIRD-PARTY-LICENSES.md.
The sources of Qt are at https://download.qt.io and those of FFmpeg at https://ffmpeg.org.
The libraries are separate .dll files, which you may replace with your own builds.

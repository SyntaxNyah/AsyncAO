# Discord presence

Your Discord profile can show that you play AsyncAO. It is **off** until you turn it on under
**Settings > General > Discord**.

| Field | At first |
|---|---|
| The server | shown. A server you joined by its address is never named |
| Your character | shown |
| Your showname | shown |
| The area you are in | not shown |

Each has a switch of its own. What is off is not sent at all.

It needs the Discord desktop app on the same computer; Discord in a browser cannot do it. AsyncAO contains no code from
Discord: it talks to the app through its local connection (`discord-ipc-0` to `discord-ipc-9`), and nothing else is sent
anywhere. When Discord is not running, AsyncAO tries again now and then and is otherwise the same.

Name and icon come from the application "AsyncAO", registered with Discord by the maintainer. A fork that wants its own
changes the id in `src/app/presence.cpp`.

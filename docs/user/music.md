# Music

Songs play while they download.

- **Fade out** lets the old song become quieter while the new one starts, **Fade in** starts the new one quietly.
- **Synchronize** starts the new song where the old one was, for other versions of the same song.
- **Play once** does not repeat the song.
- The star keeps songs under **Favorites**.

## Loop points

A song repeats from its start, unless there is a text file next to it with the same name and `.txt` at the end:
`sounds/music/trial.opus` and `sounds/music/trial.opus.txt`. As in AO2-Client:

```
loop_start = 123456
loop_end = 654321
```

`loop_length` can stand in for `loop_end`. The numbers are samples. After a line `seconds = true` they are seconds:

```
seconds = true
loop_start = 5.5
loop_end = 30.2
```

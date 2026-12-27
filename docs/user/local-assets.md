# Your own files

AsyncAO looks for characters, backgrounds, sounds and music in this order, and takes the first file it finds:

1. what it has downloaded already
2. your folders, from top to bottom
3. your packages
4. the server's own address for its files
5. extra asset hosts that you added for that server

**Settings > Assets** turns folders, packages and the internet on and off.

## Folders

Add a folder of AO2, such as `C:\AO2\base`, as it is. Files have to be where the server has them, for example
`characters/phoenix/char.ini`. Their format may differ: a `.png` of yours also stands in for a `.webp`.

Because downloads come first, a file of yours does not replace one that was downloaded before. The downloads are in the
folder `cache`, see [Where your data is](config-location.md).

## Packages

Each folder in `packages` is a package with the same structure. `sorting.txt` in `packages` can say in which order they
are searched. See [Where your data is](config-location.md) for the place of the folder.

## Extra asset hosts

A web address with files that a server is missing. Each server has its own list, which is asked in order after the
server itself.

## Formats

A server can say in `extensions.json` which formats it has; AsyncAO then asks for exactly those. From other servers it
tries `.webp`, `.png`, `.apng`, `.gif` and `.jpg` for pictures, and `.opus`, `.ogg`, `.mp3` and `.wav` for sounds.

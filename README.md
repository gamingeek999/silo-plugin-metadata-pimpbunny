# PimpBunny metadata for Silo

Fills in title and performer for files with "PimpBunny" in the name, read from the file name itself. No account
or key is needed.

The site turns away automated requests and the plugin does not try to get around that. Where Pornhub has a
video with the same title, its date, length, tags and picture are used; otherwise there is no picture.

A file without "PimpBunny" in its name is never matched by itself. In Silo's Match dialog the plugin still
offers its title, marked "(PimpBunny)", for any search.

## Install

1. In Silo's admin plugin page, add this repository:
   `https://raw.githubusercontent.com/gamingeek999/silo-plugin-metadata-pimpbunny/main/index.json`
2. Install **PimpBunny Metadata** from the catalog. Silo then updates it from here.
3. In the library's movie provider chain, turn it on and turn TMDB, TVDB and other general providers off.
   If one of them returns anything at all for a file, Silo ignores this plugin's results.
4. Refresh the library's unmatched items.

It is off by default in other libraries.

## Related plugins

They divide the files by name, so they can be on in the same library.

- [ThePornDB](https://github.com/gamingeek999/silo-plugin-metadata-theporndb)
- [Pornhub](https://github.com/gamingeek999/silo-plugin-metadata-pornhub)
- [JAV](https://github.com/gamingeek999/silo-plugin-metadata-jav)

## Develop

`go test ./...` runs offline. `sh build.sh` builds `dist/` and writes `index.json`, the catalog Silo reads.
To release, raise `version` in `manifest.json`, commit, and run `sh release.sh`.

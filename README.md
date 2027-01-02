# wowhead-tui

A Hacker News–style terminal reader for [Wowhead](https://www.wowhead.com/news) news, built with Bubble Tea and Lip Gloss.

![preview](docs/img/wowhead-tui.png)

- Browse news page by page, with tabs for each game and filters for games and tags
- Read articles in the terminal, with item, spell and NPC names coloured like in-game links
- Threaded comments with HN-style next/prev navigation
- Comment counts in the list, and blue posts highlighted

## Install

Download a binary from [Releases](../../releases), or build from source with Go 1.27+:

```sh
go build -o wowhead-tui .
./wowhead-tui                 # all news
./wowhead-tui -game forever   # start on a tab: all, wow, retail, classic, forever, diablo, overwatch, hearthstone, other
```

## Uninstall

```sh
wowhead-tui uninstall         # add -yes to skip the confirmation prompt
```

This removes the binary and your saved options. On Windows it also removes the `PATH` entry added by the install script.

## Keys

| Key            | Action                                                                |
| -------------- | --------------------------------------------------------------------- |
| `j` / `k`      | move or scroll                                                        |
| `enter` / `c`  | read article / comments                                               |
| `n` / `p`      | next / previous page (in comments: `n` / `N` next / previous comment) |
| `[` / `]`      | previous / next story while reading                                   |
| `1`–`9`, `tab` | game tabs                                                             |
| `f`            | filter games and tags                                                 |
| `/`            | search this page (`author:` `tag:` `game:`)                           |
| `o`            | open in browser                                                       |
| `,`            | options                                                               |
| `?`            | all keys                                                              |

## How it works

Wowhead has no public news API, so the app reads the JSON that wowhead.com embeds in its own pages, and item names come from Wowhead's tooltip service.

## Website

The project site lives in `site/` (Astro + TypeScript) and deploys to GitHub Pages on every push to `main`. Run it locally with `cd site && pnpm install && pnpm dev`.

## Security

See [SECURITY.md](SECURITY.md) for how to report a vulnerability.

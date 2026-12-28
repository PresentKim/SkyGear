<p align="center">
  <img src="docs/images/logo-1024.png" alt="Sky Gear" width="112" height="112">
</p>

# Sky Gear

**One oak tree. A 3×3×3 island. How far can you automate it?**

Sky Gear is a self-hosted factory game for **Minecraft: Bedrock Edition**. Dig pebbles out of dirt, sift gravel for metals and build a production line that keeps working while you expand the island. Play solo or share the same factory and research with friends.

[Download the server](https://github.com/PresentKim/SkyGear/releases/latest) · [Start playing](#start-playing) · [Explore the code](#how-it-works) · [한국어 플레이 가이드](docs/play.md) · [기술별 구현 안내](docs/tech/README.md)

[![An in-game island with a wheat field, workbench, solar array and processing machines](docs/images/play/factory.jpg)](docs/images/play/factory.jpg)

*An example factory staged in a test save. Screenshots use the English Windows Bedrock client. Sky Gear also supports Korean. Reading a release archive? [View the illustrations and source on GitHub](https://github.com/PresentKim/SkyGear).*

## Start playing

**Joining a friend?** Ask for the server address and port. In Bedrock, go to **Play → Servers → Add Server**, connect and accept the resource packs. The server sends the textures, menus and music. You only need a compatible Bedrock client. The [server download](https://github.com/PresentKim/SkyGear/releases/latest) is for the host.

**Hosting?** Extract the Windows x64 ZIP or Linux x64 tarball into its own folder. From that folder run `.\skygear.exe` in PowerShell or `./skygear` on Linux. Join at `127.0.0.1` on the same PC, or use the host's address from another device. The default port is **19132**. See [server settings](#running-a-server) for network and save details.

| Pick a save | Make your first discovery |
| --- | --- |
| [![Lobby with a save card and Play button](docs/images/play/lobby.jpg)](docs/images/play/lobby.jpg) | [![Researching sticks for four oak planks](docs/images/play/research.jpg)](docs/images/play/research.jpg) |
| Close the guide, choose **New Game**, name your save and select **Enter**. Each of your three slots holds a separate world. | Replant the sapling. Craft two Crafting Tables and combine them into a Research Table. Spend four more Oak Planks to unlock **Stick**. |

Use a stick on grass or dirt to collect pebbles. Save four stone pebbles for research, then combine another four into cobblestone. The last hotbar slot or `/menu` opens **Advancements** for your next goal. Lost your last sapling? Try `/sapling`.

**Playing together** · The host opens **Island** in `/menu` and enables a six-digit invite code. Friends connect to the same server and use `/join 123456` in the lobby with the actual code. The island runs while its host is inside. Leaving the island pauses production and invalidates the code.

## Build a factory

| From a hammer to a production line | From a chest to a warehouse |
| --- | --- |
| [![Two rows of machines sharing conduits beside solar generators](docs/images/play/conduits.jpg)](docs/images/play/conduits.jpg) | [![A fence recipe filled from a chest east of the crafting table](docs/images/play/workbench.jpg)](docs/images/play/workbench.jpg) |
| Feed cobblestone to a Crusher. Send gravel to an Auto Sieve fitted with a mesh. Route power, items, fluids and storage through the same block. | Place a chest against a Crafting Table. Use stored ingredients straight from the recipe book. Later, link drawers and disks to a searchable terminal and request crafts from patterns. |

- **Find a material.** Use `/codex` to see sources, uses and [sieve drops by mesh](docs/images/play/sieve.jpg). Turn processed metals into alloys, circuits and machine upgrades.
- **Find a bottleneck.** Aim at a [working machine](docs/images/play/waila.jpg) to read its energy and contents. Check `/stats` for throughput, then [set the port colours](docs/images/play/ports.jpg) to separate delivery routes.
- **Make room.** Buy neighbouring chunks with cobblestone, preview a wall with a construction wand, set up automatic harvesting and grow magical flowers. Recover items that fall into the void via **Lost and Found**.
- **Hear the island change.** Each in-game day brings one of four 20-second loops. Try [Cloudmill](assets/resourcepack/skygear/sounds/cloudmill.ogg) or open [`tools/bgm/index.html`](tools/bgm/index.html) in a local copy of this repository to play all six tracks and [compare encodings by ear](docs/tech/sound.md).

[Illustrated walkthrough in Korean](docs/play.md) · [All features and commands](docs/features.md) · [Release notes](https://github.com/PresentKim/SkyGear/releases)

## How it works

Sky Gear is also a working example of Bedrock techniques documented with [mcbe-dev/wiki](https://github.com/mcbe-dev/wiki). The wiki explains client behaviour and experiments. The links below lead to the Go server, JSON UI and resource packs that work together here.

| Try it in game | Read the Bedrock experiments | Follow the implementation |
| --- | --- | --- |
| Pick a save against a live island backdrop | [Camera and input](https://wiki.mcbe.dev/en/server/camera-and-input/) | [Stage the lobby](platform/lobby.go) → [build its menu](platform/home.go) → [map the buttons](common/ui/menu.go#L429) |
| Browse research without leaving the menu | [Entity inventory UI](https://wiki.mcbe.dev/en/design/invui/entity-inventory-ui/) | [Research screen](content/skygear/screens/research.go) → [InvUI window](common/invui/window.go#L73) → [UI generator](tools/invuigen/main.go) |
| Look at a machine to see its status (WAILA) | [HUD and titles](https://wiki.mcbe.dev/en/server-ui/hud-and-titles/) | [Target](content/skygear/look/look.go) → [machine lines](content/skygear/machine/look.go) → [title data](common/waila/waila.go#L112) → [HUD](assets/resourcepack/waila/ui/waila/tile.json) |
| Process a stack and open the machine | [Chest UI](https://wiki.mcbe.dev/en/server-ui/chest-ui/) | [Machine tick](content/skygear/machine/machine.go#L1810) → [storage](common/chestui/chestui.go) → [gauges and slots](assets/resourcepack/skygear/ui/sg_machine.json) |
| Combine four conduit types in one block | [Block rendering](https://wiki.mcbe.dev/en/rendering/block-rendering/) | [Block states](content/skygear/conduit/bundlestate.go) · [network graph](common/netgraph/graph.go) → [transfer steps](content/skygear/network/subscribe.go) |
| Unlock recipes for everyone on an island | [Crafting data](https://wiki.mcbe.dev/en/server/crafting-data/) | [Research costs](content/skygear/catalog/research.go) → [filter](content/skygear/progress/recipes.go) → [session recipes](third_party/dragonfly/server/session/player.go#L246) |
| Sort a backpack or an open chest | [Inventory buttons](https://wiki.mcbe.dev/en/design/invui/inventory-buttons/) | [Button slots](common/invext/layout.go) → [callbacks](content/skygear/screens/inventory.go) · [client controls](assets/resourcepack/inventoryui/ui/sg_quick.json) |
| Craft from a neighbouring chest | [Inventory size](https://wiki.mcbe.dev/en/design/invui/player-inventory-slot-count/) | [Chest selection](content/skygear/screens/inventory.go) → [linked slots](assets/resourcepack/inventoryui/ui/sg_linked.json) → [batch crafting](third_party/dragonfly/server/session/handler_crafting.go#L100) |
| Switch looping music by save and day | [Sound and music](https://wiki.mcbe.dev/en/rendering/sounds/) | [Daily shuffle](content/skygear/bgm/music.go) → [playback events](common/sghook/music.go) · [track definitions](assets/resourcepack/skygear/sounds/sound_definitions.json) |

The [implementation guide](docs/tech/README.md) pairs each example with tests, dependencies and smaller pieces you can reuse. Start with [shared packages](common/README.md), [accounts and instances](platform/README.md) or [game features](content/skygear/README.md). The [Dragonfly fork](third_party/README.md) carries the session and world changes these examples use.

## Running a server

This repository builds a standalone [Dragonfly](https://github.com/df-mc/dragonfly) server. Release archives include the executable and embedded packs.

- **Client compatibility** · The bundled server targets Bedrock 1.26.70. The screenshots were captured with Windows 1.26.71.1. Check [release notes](https://github.com/PresentKim/SkyGear/releases) when choosing a build.
- **Networking** · The first run writes `config.toml`. NetherNet uses TCP for signalling (`Network.Address`) and UDP for gameplay (`Network.NetherNet.UDPPorts`). Both default to 19132. Players enter the signalling port. Keep the server identity in `keys/` across restarts.
- **Worlds** · `platform.toml` controls instance limits, autosaves, backups, pack options and runtime limits. By default `data/platform.db` stores accounts and save state, `data/saves/<id>/world` stores terrain, and `data/backups/` holds [backups](docs/tech/backup.md). If you enable pack encryption, preserve `data/resourcepack.secret` too. Stop with **Ctrl+C** to save active instances.
- **Operators** · Put your Xbox XUID in `platform.toml` under `[Admin]` as `Operators = ["YOUR_XUID"]` and restart. Prefer XUIDs because names can change hands. Test servers with authentication disabled can only match names. See [operator commands](docs/tech/admin.md) for `/sgadmin`, `/sgdebug` and `/copysave`.

### Build from source

Use the Go version in [go.mod](go.mod) (1.26.11 or later). From the repository root, run `go run ./cmd/skygear` or build with `go build -o skygear ./cmd/skygear` (`skygear.exe` on Windows). Rebuild after changing embedded assets.

```sh
go vet ./...
go test ./...
gofmt -l .
```

[Contributing](CONTRIBUTING.md) · [Design documents](docs/design/README.md) · [Technical guide](docs/tech/README.md) · [Open checks](docs/TODO.md)

## Licence

[MIT](LICENSE). Third-party code and assets retain their own licences. See [NOTICE.md](NOTICE.md) and [asset credits](docs/tech/asset-credits.md).

Minecraft is a trademark of Mojang Synergies AB / Microsoft. This project is not affiliated with Mojang or Microsoft.

<p align="center">
  <img src="docs/images/logo-1024.png" alt="Sky Gear" width="112" height="112">
</p>

# Sky Gear

**From a handful of pebbles to a Dragon Egg.**

Sky Gear is a self-hosted skyblock factory game for **Minecraft: Bedrock Edition**, inspired by [SkyFactory](https://github.com/DarkPacks/SkyFactory-4) and [All the Mods 10: To the Sky](https://www.curseforge.com/minecraft/modpacks/all-the-mods-10-sky). Start with one oak on a 3×3×3 island. There is no mine beneath you. To get iron, you’ll have to make the gravel it comes from.

[Download the server](https://github.com/PresentKim/SkyGear/releases/latest) · [Start playing](#start-playing) · [Build your first line](#build-a-factory) · [Finish the island](#the-dragon-egg) · [Explore the code](#how-it-works) · [한국어 플레이 가이드](docs/play.md) · [기술별 구현 안내](docs/tech/README.md)

[![A wheat farm and a powered factory sharing a wooden sky island](docs/images/play/factory.jpg)](docs/images/play/factory.jpg)

*An example factory staged in a test save on Windows Bedrock in English. Sky Gear also supports Korean. Reading a release archive? [View the illustrated guide online](https://github.com/PresentKim/SkyGear).*

**What would you build first?** A line that turns a regenerating block into a steady supply of metal, a greenhouse that grows gems, or a warehouse that crafts on request? They all feed the same goal. Complete three island projects, unlock the egg and find a place of honour for it. Play solo or divide the work with friends. Every research unlock is shared across the island.

## Start playing

**Joining a friend?** Ask for the server address and port. In Bedrock, go to **Play → Servers → Add Server**, connect and accept the resource packs. The server sends the textures, menus and music. You only need a compatible Bedrock client. The [server download](https://github.com/PresentKim/SkyGear/releases/latest) is for the host.

**Ray tracing on Windows.** On a supported GPU, enable in-game graphics mode switching under Settings → Video on the main menu. Join the server, accept its packs, then select Ray Tracing under Settings → Video. SkyGear advertises the [raytraced capability](https://learn.microsoft.com/en-us/minecraft/creator/documents/deferredlighting/pbrresourcepacks) and leaves graphics mode to the client. Custom block textures include material maps for metals, glass, stone, wood and light sources. After changing block artwork, run `go run ./tools/pbrtex` from the repository root, then `go test ./tools/pbrtex ./assets`. Use `oxipng -o max --nx` on generated PNGs to preserve their channel formats.

**Hosting?** Extract the Windows x64 ZIP or Linux x64 tarball into its own folder. From that folder run `.\skygear.exe` in PowerShell or `./skygear` on Linux. Join at `127.0.0.1` on the same PC, or use the host's address from another device. The default port is **19132**. See [server settings](#running-a-server) for network and save details.

| Pick a save | Make your first discovery |
| --- | --- |
| [![Lobby with a save card and Play button](docs/images/play/lobby.jpg)](docs/images/play/lobby.jpg) | [![Researching sticks for four oak planks](docs/images/play/research.jpg)](docs/images/play/research.jpg) |
| Close the guide, choose **New Game**, name your save and select **Enter**. Each of your three slots holds a separate world. | Replant the sapling. Craft two Crafting Tables and combine them into a Research Table. Spend four more Oak Planks to unlock **Stick**. |

Use a stick on grass or dirt to collect pebbles. Save four stone pebbles for research, then combine another four into cobblestone. Open the menu from the last hotbar slot or `/menu` and choose **Advancements** for your next goal. Lost your last sapling? Try `/sapling`.

**Playing together** · The island owner opens **Island** in `/menu` and enables a six-digit invite code. Friends connect to the same server and use `/join 123456` in the lobby with the actual code. When the owner leaves the island, production pauses and the code expires.

## Build a factory

### 1. Make iron where there is no ore

Use a Crook on leaves to find a Silkworm. Infest another tree and harvest the mature leaves for string. Fit a String Mesh to a Sieve, hammer cobblestone into gravel and sift it. Once you've researched the furnace and sieve, spend your first 16 Iron Ore Chunks on **Iron Processing**. Combine the next four into one ore block.

| Choose what to sift | Decide what to unlock |
| --- | --- |
| [![Codex comparing gravel drops with six mesh tiers](docs/images/play/sieve.jpg)](docs/images/play/sieve.jpg) | [![Advancements showing the branches out of the starting chapter](docs/images/play/tree.jpg)](docs/images/play/tree.jpg) |
| In `/codex`, compare gravel, sand and dust. Gravel can yield diamonds starting with an Iron Mesh. Keep some gravel for metals before crushing the rest into sand. | Track a goal in **Advancements** and follow its ingredients back through the Codex. Spend materials at the **Research Table** to open recipes for everyone. |

### 2. Build a line that runs without you

**Tired of collecting pebbles?** Turn 32 spare leaves or saplings into a bucket of water in an oak barrel. Melt four cobblestone in a Stone Barrel with a torch directly underneath. Take the lava out with an iron bucket. Let the flowing lava meet water, mine the cobblestone and watch it grow back.

**Get power to your first machine.** Smelt sand for glass and sift dust for redstone. Research **Glasswork** and the **Combustion Generator** to reach the **Essence Extractor**. Place the extractor against a fuelled generator to power it before you have conduits. The extractor draws 40 RE/t while working, so put a second generator against another face to run it continuously.

Use one glass bottle, one iron ingot and two redstone dust to make two Essences of Engineering. Spend those and 16 iron ingots on **Energy Conduit** research. Now you can move machines away from the generator.

[![Two banks of machines connected by bundled conduits alongside solar generators](docs/images/play/conduits.jpg)](docs/images/play/conduits.jpg)

**Can you get a chest to fill with ore chunks while you're planting wheat?** Research the Auto Miner before the Crusher. Unlock the Auto Sieve and Item Conduit, then test one connection at a time. New item conduit ports start **off**. Open each conduit to set the direction and colour of the faces touching your machines.

| Stage | How to connect it | What to watch |
| --- | --- | --- |
| Cobblestone generator → Auto Miner | Place the miner on top of the cobblestone so it faces down. | The miner breaks the block it faces. Check that the cobblestone reforms. |
| Auto Miner → Crusher | Connect the miner's item **Output** to the Crusher's **Input** on one colour. | The [Crusher](docs/images/play/crusher.jpg) turns cobblestone into gravel. A second pass produces sand. |
| Crusher → Auto Sieve → chest | Use a second colour for gravel and a third for sieve drops. Fit a mesh, match each pair of [port colours](docs/images/play/ports.jpg) and turn off unused directions. | A full output stops the sieve. Route its drops into storage so it can keep working. |

**Why does it keep stopping?** At base speed the miner and Crusher each draw 20 RE/t while working, and the Auto Sieve draws 10. One Combustion Generator supplies 20. Try three fuelled generators for this line, or build solar panels and buffer power in an Energy Cell. Aim at a [machine to read its status](docs/images/play/waila.jpg) and compare production and consumption in `/stats`. Energy, item, fluid and storage conduits can share one block.

### 3. Get more out of the same gravel

The Industry Project asks for 32 steel ingots. Do you build more sieves or get more iron out of each ore block? Here's what **one iron ore block** can produce.

| Route | Yield after smelting |
| --- | --- |
| Smelt it directly | **1 ingot** |
| Place it and break it with a hammer | **2 ingots** from two dust |
| Crush it, then wash every raw iron with 250 mB of water each | **6–10 ingots**, eight on average. The Crusher gives three raw iron plus two independent 50% chances for one extra each. Each wash gives two dust. |

Feed an **Alloy Smelter** one iron ingot and four coal per steel ingot. A batch of 32 takes **32 iron and 128 coal**. Can your coal supply keep up if the generators burn it too? Try placing a Hydro Generator beside flowing water to free up coal for steel.

For your next upgrade, smelt three copper ingots with one tin ingot to make four bronze. Combine bronze and invar in the extractor with a glass bottle to brew Essence of Alchemy. Research the Advanced, Precision and Ultimate kits to speed up your machines, then check which part of the line falls behind. [Ore processing](content/skygear/sgitem/ore.go#L17) · [Alloy recipes](content/skygear/machinerecipe/alloy.go) · [Machine tiers](content/skygear/machine/tier.go)

### 4. Give your island a warehouse

| Craft from one chest | Craft from a whole network |
| --- | --- |
| [![Fence ingredients drawn from the chest east of the crafting table](docs/images/play/workbench.jpg)](docs/images/play/workbench.jpg) | [![Network Terminal browsing 65 types of stored items](docs/images/play/terminal.jpg)](docs/images/play/terminal.jpg) |
| Put a chest against a Crafting Table. Leave planks and sticks in it and pick a fence in the recipe book. The right-hand panel shows the connected chest. | Power a Network Controller, connect a Disk Drive with a disk and add a Network Terminal. Attach bulk drawers through External Storage. Encode patterns for intermediate parts and put them in an Autocrafter. |

Once you've researched **Woodwork**, use the Pattern Encoder to teach the network to make sticks, then oak fences. Request fences with only oak planks in stock and check how the crafting plan accounts for the missing sticks. Use a Config Copier to repeat your favourite port settings as your factory grows.

## The Dragon Egg

[![Essence Extractor with the Engineering recipe and a completed batch](docs/images/play/lab.jpg)](docs/images/play/lab.jpg)

**Why grow six crops when wheat already feeds you?** One Essence of Farming takes wheat, a carrot, a potato, a beetroot, a pumpkin, a melon slice and a glass bottle. You'll need a steady supply for the final research. Here are three projects your island can work on in parallel and some of the supplies worth setting aside.

| Project | Build towards it |
| --- | --- |
| **Industry** | Stockpile 32 ingots each of steel, electrum, invar and bronze. Split your alloy production between the project and the Essence Extractor. |
| **Botanist** | Automate a six-crop harvest for Essence of Farming. Grow magic flowers for petals, then raise Diamond and Emerald Gem Blooms. Save four seeds of each for the project. |
| **Hunter** | Combine hunting with the Mob Simulator to supply bones, slimeballs and spider eyes. Keep 16 blaze rods and 16 ender pearls for the project. |

Complete all three at the Research Table. The final **Dragon Egg** research costs 32 diamonds, 32 emeralds, four netherite ingots, 32 steel ingots and **32 of each of the five research essences**. Once unlocked, craft the egg with eight obsidian and an Eye of Ender. **Place it on the island** to celebrate the finish with everyone. [Full project costs in Korean](docs/play.md#드래곤-알을-놓기까지)

### Make the island yours

- **Build upwards.** Spend cobblestone on neighbouring chunks, use a construction wand to preview and extend a wall, then link floors with matching coloured elevators. Lost a stack over the edge? Check **Lost and Found**.
- **Build a better tool.** Combine a tool head and handle, earn levels and fit modifiers. Try mining a vein at once and see what your tool durability and hunger can sustain.
- **Change the weather.** Meet the night-time gift fairy, collect dust and use the Fairy Board to call rain for your crops or snow for faster machines.
- **Hear the island change.** Each in-game day brings one of four 20-second loops. Try [Cloudmill](assets/resourcepack/skygear/sounds/cloudmill.ogg) or open [`tools/bgm/index.html`](tools/bgm/index.html) in a local copy of this repository to play all six tracks and [compare encodings by ear](docs/tech/sound.md).

[Illustrated walkthrough in Korean](docs/play.md) · [All features and commands](docs/features.md) · [Release notes](https://github.com/PresentKim/SkyGear/releases)

## How it works

Sky Gear is also a working example of Bedrock techniques documented with [mcbe-dev/wiki](https://github.com/mcbe-dev/wiki). The wiki explains client behaviour and experiments. The links below lead to the Go server, JSON UI and resource packs that work together here.

[All registered game features](docs/tech/gameplay.md#기능별-코드-표) · [Client UI and rendering](docs/tech/interaction.md) · [Worlds and saves](docs/tech/saves.md) · [Server internals and tests](docs/tech/runtime.md) · [Technical documentation index](docs/tech/README.md#주제별-상세-문서)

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
| Buy a chunk from a bird's-eye map | [Fake blocks and chunks](https://wiki.mcbe.dev/en/server/fake-blocks-and-chunks/) | [Flatten terrain](content/skygear/expand/expandmap.go#L103) → [send per-player chunks](third_party/dragonfly/server/session/fake_chunk.go) · [pay with compressed blocks](content/skygear/island/pay.go) |
| Preview a wall before placing it | [Block ghosts](https://wiki.mcbe.dev/en/rendering/block-ghosts/) | [Plan placements](content/skygear/wand/build.go#L285) → [resolve overlapping previews](content/skygear/preview/preview.go#L112) → [render ghosts](assets/resourcepack/skygear/entity/block_ghost.entity.json) |
| Read a tool's tier and rarity | [Item rendering](https://wiki.mcbe.dev/en/json-ui/renderers/item/) | [Item traits](content/skygear/decor/decor.go) → [slot markers](common/slotdeco/slotdeco.go) → [overlays](assets/resourcepack/slotdeco/ui/slotdeco/slotdeco.json) |
| See a machine start and stop | [Textures and atlases](https://wiki.mcbe.dev/en/rendering/textures-and-atlases/) | [Active state](content/skygear/machine/animate.go) → [frame strips](tools/animtex/main.go) → [flipbooks](assets/resourcepack/skygear/textures/flipbook_textures.json) |

### Inside the server

These examples cover rules and engineering choices specific to Sky Gear. Each row links the mechanism to a test you can read or run.

| Problem | Implementation | Check |
| --- | --- | --- |
| How does the game know you've finished? | [Project requirements](content/skygear/catalog/research.go#L188) → [essence costs](content/skygear/progress/essence.go#L51) → [egg placement](content/skygear/progress/subscribe.go#L52) | [Unlock and completion](content/skygear/project_test.go#L17) |
| Where did the gravel go? | [Mine the facing block](content/skygear/machine/machine.go#L2020) → [process it](content/skygear/machine/machine.go#L1902) → [move drops through hoppers](content/skygear/hopper/itemlink.go#L28) | [A working production line](content/skygear/machine_test.go#L19) |
| Can a crafting request use another pattern? | [Plan from a stock snapshot](content/skygear/netstore/craft.go#L351) → [resolve dependencies](common/storagenet/calc.go#L160) → [reserve materials](common/storagenet/task.go#L84) | [Cycles and alternatives](common/storagenet/calc_test.go) · [reload jobs](content/skygear/netstore/craft_test.go#L128) |
| What grows while the island is active? | [Island clock](platform/instance/clock.go) → [weather](content/skygear/climate/climate.go) → [queue due crops](content/skygear/farm/crops.go#L193) | [Growth and weather](content/skygear/climate/fairyspell_test.go) |
| Can a friend enter a closed island? | [Invitations](platform/invite.go#L139) → [membership and activation](platform/instance/manager.go#L209) → [per-save inventory](common/playerstate/state.go) | [Guest and host lifecycle](platform/instance/manager_test.go#L193) |
| What happens when a stored item gets a new ID? | [Stable NBT keys](common/nbtcanon/nbtcanon.go) · [chunk palettes](common/nbtrewrite/nbtrewrite.go#L110) · [disk key conversion](content/skygear/migrate/diskkeys.go) | [Merged stacks and overflow](content/skygear/migrate/diskkeys_test.go) |
| How do features share events? | [Feature registry](content/skygear/features.go) → [priorities and cancellation](content/skygear/core/hook.go) · [persistent state](content/skygear/core/saved.go) | [Event order](content/skygear/pin_order_test.go) · [package boundaries](content/skygear/layers_test.go) |
| What reaches a joining client? | [Packet compression](common/netcompress/flate.go#L40) → [connection hooks](common/sghook/sghook.go#L127) → [test client](common/sghook/hooktest/hooktest.go#L40) | [Registry and recipe snapshots](content/skygear/wire/wire_test.go#L65) |
| How do large saves spread out disk writes? | [Tick statistics](third_party/dragonfly/server/world/tick_stats.go) · [incremental saves](third_party/dragonfly/server/world/world.go#L1332) | [Save and close](third_party/dragonfly/server/world/save_test.go#L63) · [unchanged chunks](third_party/dragonfly/server/world/mcdb/skipwrite_test.go) |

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

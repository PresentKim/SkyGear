# 스카이기어 구현 안내

[게임 소개](../../README.md) · [사진으로 보는 플레이](../play.md) · [mcbe-dev/wiki](https://github.com/mcbe-dev/wiki) · [공용 패키지](../../common/README.md) · [게임 기능 목록](../../content/skygear/README.md)

[MCBE Dev Wiki](https://wiki.mcbe.dev/)에서 Bedrock의 동작과 실험 조건을 확인하고, 여기서 같은 기술을 서버에 적용한 코드를 따라갈 수 있습니다. 예를 들어 **상자에 버튼을 붙이는 방법**은 위키에서, **정렬 버튼을 눌렀을 때 실제 보관함을 찾아 정리하는 과정**은 이 저장소에서 읽습니다. 기계의 처리 순서와 도관의 분배 규칙은 스카이기어가 정합니다.

[분야별 구현과 테스트](#분야별-구현과-테스트) · [기능별 코드 표](gameplay.md#기능별-코드-표) · [주제별 상세 문서](#주제별-상세-문서)

| 관심 있는 장면 | 먼저 열어 볼 코드 | 확인할 것 |
| --- | --- | --- |
| [접속 직후의 섬과 메뉴](#로비와-invui) | [로비 연출](../../platform/lobby.go#L89) | 카메라, 입력 잠금, 메뉴 칸 배치 |
| [분쇄기를 바라볼 때](#waila와-hud) | [시선 추적](../../content/skygear/look/look.go#L38) | 블록 정보와 화면 표시 분리 |
| [상자 정렬과 제작대](#정렬-버튼과-연결-상자) | [플레이어별 인벤토리 확장](../../content/skygear/screens/inventory.go#L25) | 버튼과 실제 아이템 칸의 차이 |
| [연구로 열리는 조합법](#연구와-레시피) | [연구 완료](../../content/skygear/progress/research.go#L180) | 세이브별 필터와 제작 검증 |
| [분쇄기와 정수 추출기](#기계-한-대의-처리-과정) | [기계 틱](../../content/skygear/machine/machine.go#L1810) | 전력, 진행도, 결과가 들어갈 공간 |
| [같은 칸에 겹친 네 가지 도관](#도관과-저장망) | [블록 변경 감지](../../content/skygear/conduit/events.go) | 연결망 분할, 운송 주기, 화면 표현 |
| [섬에서 반복되는 음악](#짧은-루프-bgm) | [곡 선택](../../content/skygear/bgm/music.go#L37) | Ogg 용량, 청취 비교, 플레이어별 재생 |
| [다른 기능과 운영](#기능을-옮길-때) | [서버 조립](../../cmd/skygear/main.go) | 코드, 팩, Dragonfly 패치의 경계 |

## 분야별 구현과 테스트

| 만들고 싶은 것 | 코드에서 따라갈 동작 |
| --- | --- |
| [게임 기능 전체 찾아보기](gameplay.md#기능별-코드-표) | 등록부의 각 기능을 실제 구현과 테스트에 연결합니다. [철광석 수율](gameplay.md#철광석-하나의-수율이-바뀌는-과정), [주문 제작](gameplay.md#서랍에서-주문-제작까지), [드래곤 알 완주](gameplay.md#연구를-완주-조건으로-쓰기)를 예로 살펴보세요. |
| [플레이어마다 다른 화면](interaction.md) | 섬 확장 지도, 가상 청크, 지팡이와 광맥 미리보기, 클릭·드래그, 단말, 초성 검색, 아이콘과 생성 도구 |
| [한 서버 안의 여러 섬](saves.md) | 친구 초대와 권한, 월드 이동, 개인 인벤토리, 만료 시각, NBT 아이템 키, 저장 데이터 변환 |
| [서버 접속과 부하 관리](runtime.md) | 팩 전달, 압축, 패킷 훅, 로딩 종료, 틱 대상 캐시, 증분 저장, 가상 클라이언트와 회귀 검사 |

## 주제별 상세 문서

| 주제 | 상세 문서 |
| --- | --- |
| 게임 구성 | [애드온의 역할 분담](addon.md) · [기능 등록과 구독](extension.md) · [Dragonfly 확장](dragonfly.md) · [패킷별 구현과 관찰](new-packets.md) |
| 화면과 입력 | [JSON UI](json-ui.md) · [UI 스타일](ui-style.md) · [바닐라 화면 분석](vanilla-ui.md) · [엔티티 상자](chestui.md) · [슬롯 장식](slotdeco.md) · [WAILA](waila.md) |
| 연구와 안내 | [연구 화면](research-screen.md) · [레시피 잠금](recipes.md) · [발전과제 트리](advancement-tree.md) · [도감과 검색](codex-jei.md) · [업적과 칭호](achievements.md) |
| 자동화 | [기계](machines.md) · [생산 통계](monitor.md) · [아이템 입출력](itemio.md) · [도관](conduits.md) · [서랍](drawer.md) · [스토리지 망](storagenet.md) |
| 리소스팩 | [팩 처리](resourcepack.md) · [텍스처 출처](asset-credits.md) · [블록 애니메이션](block-animation.md) · [번역](i18n.md) · [사운드와 BGM](sound.md) |
| 저장과 운영 | [기간제 아이템](timed-items.md) · [저장 데이터 패치](migrate.md) · [백업](backup.md) · [운영자 도구](admin.md) · [성능 측정](performance.md) |

## 로비와 InvUI

[![섬을 배경으로 프로필과 세이브를 보여 주는 메인 메뉴](../images/play/lobby.jpg)](../images/play/lobby.jpg)

위키에서 [카메라와 입력 잠금](https://wiki.mcbe.dev/server/camera-and-input/), [엔티티 인벤토리로 메뉴 만들기](https://wiki.mcbe.dev/design/invui/entity-inventory-ui/), [상자 칸 누름 비교](https://wiki.mcbe.dev/design/invui/menu-press-probes/)를 함께 봅니다.

1. **배경** · [`showLobbyScene`](../../platform/lobby.go#L89)이 실제 섬을 향해 카메라를 고정하고 HUD와 다른 플레이어를 숨깁니다. [로비 동작](../../platform/lobbymotion.go)과 [첫 입장 연출](../../content/skygear/intro/intro.go)은 별개입니다. 세이브에 들어갈 때 로비의 입력 잠금과 카메라를 해제합니다.
2. **화면 구성** · [`showLobbyMenu`와 `home`](../../platform/home.go)이 프로필, 친구, 세이브 카드와 버튼 동작을 정합니다. [`HomeScreen`](../../common/ui/home.go#L155)이 버튼에 ID를 붙이고 [`homePage`](../../common/ui/menu.go#L429)가 이름과 아이콘을 메뉴 칸에 배치합니다. 세이브 이름 같은 글 입력은 [별도 폼](../../common/formui/formui.go)으로 받습니다.
3. **화면 전환** · [`openMenu`](../../common/ui/menu.go#L683)가 칸 번호를 동작에 연결합니다. [`invui.Show`](../../common/invui/window.go#L73)는 같은 창에 담을 수 있는 화면끼리 바뀐 칸만 다시 씁니다. [호환되는 배치](../../common/invui/layout.go#L258)를 벗어나면 창을 새로 엽니다.
4. **누르는 동안 글자 유지** · 칸을 누를 때 다른 칸의 `#hover_text`까지 잠깐 비는 조건은 위키의 [누름 실험 4절](https://wiki.mcbe.dev/design/invui/menu-press-probes/)과 [바인딩 규칙](https://wiki.mcbe.dev/json-ui/bindings/)을 참고하세요. [생성기](../../tools/invuigen/main.go)가 만든 [`sg_menu.latch`](../../assets/resourcepack/inventoryui/ui/sg_menu.json)는 아이템이 남아 있는 동안 직전 이름을 유지합니다.

**다른 메뉴에 적용하기** · 먼저 [게임 메뉴](../../content/skygear/screens/screens.go#L67)나 [연구 창](../../content/skygear/screens/research.go#L47)처럼 기존 화면을 조합해 보세요. 새 칸 배치가 필요하면 [배치 정의](../../common/invui/layout.go)와 생성기를 함께 고치고 루트에서 `go run ./tools/invuigen`으로 JSON을 다시 만듭니다.

[JSON UI 설계](json-ui.md) · [엔티티 상자](chestui.md) · [칸 배치 테스트](../../common/invui/layout_test.go) · [가방이 꽉 찬 경우](../../common/invui/room_test.go)

## WAILA와 HUD

[![분쇄기의 남은 조약돌과 전력은 위쪽에, 발전과제는 오른쪽에 표시된다](../images/play/waila.jpg)](../images/play/waila.jpg)

위쪽 정보창과 오른쪽 퀘스트는 서로 다른 경로로 갱신합니다. 위키의 [HUD와 타이틀 채널](https://wiki.mcbe.dev/server-ui/hud-and-titles/)과 [HUD 아이템 아이콘](https://wiki.mcbe.dev/design/hud-item-icons/)에서 클라이언트에 값을 전달하는 방법을 볼 수 있습니다.

- **조준한 블록** · [`LookedAt`](../../content/skygear/look/look.go#L38)이 대상을 찾습니다. [`Info`](../../content/skygear/look/look.go#L194)가 기본 정보를 만들고 [`Describe`](../../common/waila/provider.go#L38)가 블록의 `Waila` 메서드와 등록된 어댑터를 호출합니다. [`Machine.Waila`](../../content/skygear/machine/look.go#L21)에 기계별 표시 규칙이 있습니다.
- **표시** · [`Format`과 `Show`](../../common/waila/waila.go#L112)가 제목과 부제목으로 인코딩하고 중복 전송을 줄입니다. 팩의 [제목과 배치](../../assets/resourcepack/waila/ui/waila/main.json), [아이콘과 내용물](../../assets/resourcepack/waila/ui/waila/tile.json)이 짝을 이룹니다.
- **퀘스트와 시간** · [사이드바](../../content/skygear/screens/sidebar.go)와 [퀘스트](../../content/skygear/screens/quest.go)는 [점수판](../../common/hud/hud.go)과 [점수판 UI](../../assets/resourcepack/sgui/ui/scoreboards.json)로 보냅니다. 아이템 칸에 덧붙인 등급과 단계는 [별도 장식](slotdeco.md)입니다.

새 블록에 줄을 추가할 때는 [제공자 인터페이스](../../common/waila/provider.go#L20)를 구현하세요. 외부 패키지의 블록은 `RegisterAdapter`로 연결할 수 있습니다. [패널 규격](waila.md)과 [실제 블록별 기대 출력](../../content/skygear/testdata/pin/look.golden)을 대조하면 어느 단계에서 글자가 달라졌는지 찾기 쉽습니다.

## 정렬 버튼과 연결 상자

[![제작대 오른쪽에 동쪽 상자의 재료가 표시되고 울타리 조합법이 채워진 모습](../images/play/workbench.jpg)](../images/play/workbench.jpg)

위키 실험은 [인벤토리 칸 수 변경](https://wiki.mcbe.dev/design/invui/player-inventory-slot-count/), [독립 버튼의 입력](https://wiki.mcbe.dev/design/invui/inventory-buttons/), [컨테이너별 적용 범위](https://wiki.mcbe.dev/design/invui/container-button-scope/) 순서로 읽으면 됩니다. 다음 번호는 스카이기어가 배정한 절대 인덱스입니다.

| 칸 | 화면에서 하는 일 | 서버와 리소스팩 |
| --- | --- | --- |
| 0–35 | 핫바와 개인 보관함 | [가방 정렬](../../content/skygear/handwork/stickchest.go)은 핫바를 보존합니다. |
| 36, 37 | 가방 정렬, 열린 보관함 정렬 | [`Layout.Button`](../../common/invext/layout.go#L38)과 [`sg_quick.json`](../../assets/resourcepack/inventoryui/ui/sg_quick.json)이 번호를 공유합니다. [`sortOpen`](../../content/skygear/screens/inventory.go#L95)이 열린 창과 실제 블록의 인벤토리가 같은지 검사합니다. |
| 38–64 또는 38–91 | 인접 상자 한 개의 27칸 또는 54칸 | [`adjacentChest`](../../content/skygear/screens/inventory.go#L114)가 접근 가능한 상자를 찾습니다. 37번 이름에 실은 크기와 방향을 [`sg_linked.json`](../../assets/resourcepack/inventoryui/ui/sg_linked.json)이 읽어 세 열로 그립니다. |

**정렬 버튼**은 한 개 버리기 요청을 신호로 씁니다. [`rejectTail`](../../third_party/dragonfly/server/session/inventory_extension.go#L92)은 동작 수, 버릴 개수와 네트워크 ID를 확인하고 콜백을 부릅니다. 버리기 자체는 거절해 버튼이 사라지지 않게 합니다. 반면 기계 창의 **모두 꺼내기**는 출력 칸만 빠르게 옮깁니다. [출력 칸 대조 테스트](../../content/skygear/quickbar_test.go)가 두 목록을 비교합니다.

**연결 상자**에서는 실제 아이템이 이동합니다. [`Layout.Crafting`](../../common/invext/layout.go#L49)이 인벤토리와 실제 칸을 연결하고 [`autoCraftSources`](../../third_party/dragonfly/server/session/inventory_extension.go#L156)가 재료를 찾는 순서를 정합니다. [일괄 제작](../../third_party/dragonfly/server/session/handler_crafting.go#L100)과 [요청 처리](../../third_party/dragonfly/server/session/handler_item_stack_request.go)는 재료를 검사하고 실패하면 변경한 칸을 복구합니다. 단순히 화면에 칸을 더하는 것만으로는 이 동작을 구현할 수 없습니다.

[Dragonfly 패치 설명](dragonfly.md) · [버튼과 상자 선택 테스트](../../content/skygear/screens/inventory_test.go) · [제작 실패와 슬롯 복구 테스트](../../third_party/dragonfly/server/session/inventory_extension_test.go)

## 연구와 레시피

위키의 [CraftingData와 창작 목록](https://wiki.mcbe.dev/server/crafting-data/)을 [첫 막대기 연구 화면](../images/play/research.jpg)과 함께 보세요.

1. [기본 해금 목록](../../content/skygear/progress/recipes.go)에는 참나무 판자, 제작대, 연구대가 들어갑니다. [연구대 조합법](../../content/skygear/progress/table.go)은 제작대 두 개, [막대기 연구 비용](../../content/skygear/catalog/research.go)은 참나무 판자 네 개입니다.
2. [`Do`와 `Complete`](../../content/skygear/progress/research.go#L154)가 재료와 선행 조건을 확인하고 섬의 연구 상태를 갱신합니다. [`RecipeFilter`와 `SendRecipes`](../../content/skygear/progress/recipes.go)가 열린 결과를 기준으로 섬의 모든 플레이어에게 목록을 다시 보냅니다.
3. [패치한 세션](../../third_party/dragonfly/server/session/player.go#L246)이 제작 요청에 쓰는 레시피 표도 함께 바꿉니다. [`recipeunlock.go`](../../common/sghook/recipeunlock.go)가 클라이언트에 알릴 해금 목록의 차이를 계산합니다.
4. **만들 수 있는데 책에 없다면** [창작 목록](../../content/skygear/catalog/creative.go)과 [결과 등록 검사](../../content/skygear/creative_test.go)를 확인하세요. 화로와 자체 기계 가공은 각각의 실행 경로를 확인해야 합니다. [도감 검색](../../content/skygear/codex/codexsearch.go)과 [체 드롭 표](../../content/skygear/sievetable/sievetable.go)는 재료를 어디서 얻는지 안내합니다.

[레시피 잠금](recipes.md) · [연구 화면](research-screen.md) · [발전과제 트리](advancement-tree.md) · [도감](codex-jei.md)

## 기계 한 대의 처리 과정

| 분쇄기 | 정수 추출기 |
| --- | --- |
| [![분쇄기 입력과 진행도, 출력 칸](../images/play/crusher.jpg)](../images/play/crusher.jpg) | [![정수 추출기의 레시피 선택과 실제 입출력 칸](../images/play/lab.jpg)](../images/play/lab.jpg) |

위키의 [엔티티 상자](https://wiki.mcbe.dev/server-ui/chest-ui/)는 창이 열리는 원리를 설명합니다. 그 창을 사용하는 스카이기어 기계는 다음 순서로 동작합니다.

1. [기계 정의](../../content/skygear/machine/machine.go#L303)에서 분쇄기(`KindCrusher`)의 입력 11번, 진행 13번, 출력 15번과 작업 주기를 정합니다. [`ShowMachine`](../../content/skygear/machine/screen.go#L22)과 [`OpenWindow`](../../content/skygear/machine/machine.go#L785)가 [실제 저장소](../../common/chestui/chestui.go)에 연결된 창을 엽니다.
2. [`Machine.Tick`](../../content/skygear/machine/machine.go#L1810)이 틱과 강화 상태를 반영해 [`runMachine`](../../content/skygear/machine/machine.go#L1902)을 부릅니다. [`process`](../../content/skygear/machine/machine.go#L1963)는 작업이 끝나면 결과가 들어갈 자리를 확인한 뒤 투입물을 차감합니다. 출력이 막혀도 재료를 잃지 않는 이유입니다.
3. [창의 진행 표시](../../content/skygear/machine/machine.go#L1152)와 [기계별 JSON UI](../../assets/resourcepack/skygear/ui/sg_machine.json)가 게이지와 칸을 그립니다. [생산 감시](../../content/skygear/machine/monitor.go)는 기계가 왜 멈췄는지 판단하고 [통계 화면](../../content/skygear/machine/stats.go)에 쓸 기록을 모읍니다.
4. 여러 재료를 쓰는 기계라면 정수 추출기의 [배합표](../../content/skygear/machinerecipe/lab.go), [한 번 분량과 일괄 투입](../../content/skygear/machine/labui.go#L131), [실제 가공](../../content/skygear/machine/lab.go#L96), [재료 부족과 출력 공간 테스트](../../content/skygear/machine/lab_test.go)를 차례로 보세요.

[기계 구조](machines.md) · [입출력 인터페이스](itemio.md) · [생산 통계](monitor.md) · [블록 애니메이션](block-animation.md)

## 도관과 저장망

[![에너지와 아이템을 나르는 도관이 두 줄의 기계를 연결한다](../images/play/conduits.jpg)](../images/play/conduits.jpg)

**모양과 전송을 따로 읽으세요.** 위키의 [블록 렌더링](https://wiki.mcbe.dev/rendering/block-rendering/), [커스텀 블록 등록](https://wiki.mcbe.dev/server/custom-items-and-blocks/), [서버 성능](https://wiki.mcbe.dev/server/performance/)이 배경입니다.

- **모양** · [`Bundle`](../../content/skygear/conduit/bundle.go#L57)은 종류별 단계와 면 설정을 보관합니다. [블록 상태](../../content/skygear/conduit/bundlestate.go)는 에너지와 아이템, 액체와 저장망을 두 쌍으로 묶습니다. [레이어 갱신](../../content/skygear/conduit/events.go)과 [모델](../../assets/resourcepack/skygear/models/blocks/conduit_bundle.geo.json)이 한 칸 안에서 필요한 팔만 그립니다.
- **연결** · [`BlockChanged`](../../content/skygear/conduit/events.go)가 놓거나 부순 블록을 반영합니다. [`Graph.Add`와 `Remove`](../../common/netgraph/graph.go#L113)가 이어진 망을 합치거나 나눕니다. [저장과 언로드](../../content/skygear/conduit/subscribe.go) 때는 공유 버퍼의 몫을 각 블록에 기록합니다.
- **전송** · [`network.step`](../../content/skygear/network/subscribe.go)이 [에너지](../../common/energy/grid.go#L313)는 4틱, [액체](../../common/fluidnet/fluidnet.go#L506)는 8틱, [아이템](../../common/itemnet/itemnet.go#L519)은 20틱마다 처리합니다. 도관 블록마다 별도 틱을 돌리지 않습니다.
- **방향** · [연결판 화면](../images/play/ports.jpg)의 Input과 Output은 인접 블록 기준입니다. [`SetPlateState`](../../content/skygear/conduit/conduitform.go#L101)가 면별 추출과 삽입을 구분합니다. 아이템이 안 가면 [채널과 분배 코드](../../common/itemnet/itemnet.go)에서 출발지의 추출 색과 목적지의 삽입 색을 비교하세요.
- **저장망** · 망 도관은 [저장 장치의 연결](../../content/skygear/netstore/network.go)을 담당합니다. [단말](../../content/skygear/netstore/terminal.go)은 저장량과 이동 가능한 스택을 다룹니다. [`storagenet.Calculate`](../../common/storagenet/calc.go#L160)는 재고와 패턴으로 제작 계획을 구하고 [게임 쪽 제작 코드](../../content/skygear/netstore/craft.go)가 실행을 맡습니다.

[도관 설계](conduits.md) · [연결망 분할 테스트](../../common/netgraph/graph_test.go) · [언로드와 재연결 테스트](../../content/skygear/conduit/events_test.go) · [스토리지 망](storagenet.md) · [제작 계획 테스트](../../common/storagenet/calc_test.go)

## 짧은 루프 BGM

위키의 [사운드와 음악 채널](https://wiki.mcbe.dev/rendering/sounds/)과 [리소스팩 전달](https://wiki.mcbe.dev/server/resource-pack-delivery/)을 함께 보면 접속할 때 받는 파일과 재생할 때 받는 이벤트를 구분할 수 있습니다.

- **접속할 때** · [팩에 포함한 여섯 곡](../../assets/resourcepack/skygear/sounds/)은 15~22.5초 길이입니다. [사운드 정의](../../assets/resourcepack/skygear/sounds/sound_definitions.json)에 각 곡의 음량, 스트리밍, 채널을 지정합니다.
- **섬에 있을 때** · [`Island`](../../content/skygear/bgm/music.go#L37)가 세이브 ID와 일차로 곡을 고릅니다. 같은 섬의 같은 날에는 재접속해도 곡이 같습니다. [`Set`](../../content/skygear/bgm/music.go#L71)이 곡이 바뀔 때만 [음악 이벤트](../../common/sghook/music.go)를 보내고, 반복은 클라이언트가 맡습니다.

[곡별 원본 Ogg와 청취 비교 방법](sound.md) · [이벤트 바이트 검사](../../common/sghook/music_test.go) · [날짜별 선곡 테스트](../../content/skygear/bgm/music_test.go)

## 기능을 옮길 때

| 필요한 기능 | 재사용할 코드 | 스카이기어 적용 예 |
| --- | --- | --- |
| 제작 계획만 계산 | [`common/storagenet`](../../common/storagenet) | [패턴](../../content/skygear/netstore/pattern.go)과 [아이템 키](../../content/skygear/netstore/keys.go)를 준비합니다. 계획 계산에는 Dragonfly가 필요 없습니다. |
| 세이브별 월드와 인벤토리 | [플레이어 상태](../../common/playerstate/state.go) | [입장과 로비 복귀](../../platform/instance/manager.go) · [게임 인터페이스](../../platform/instance/game.go) · [백업](backup.md) |
| 블록을 놓기 전 미리보기 | [클라이언트별 표시](../../common/sghook/view.go) | [건축 지팡이](../../content/skygear/wand/build.go) · [고스트](../../content/skygear/preview/ghost.go) · [기계 범위](../../content/skygear/machine/rangeview.go) |
| 한국어·영어 메뉴와 검색 | [언어 선택](../../common/i18n/i18n.go) · [초성 검색](../../common/textsearch/textsearch.go) | [서버 번역](../../content/skygear/locales) · [클라이언트 아이템 이름](../../assets/resourcepack/skygear/texts) · [번역 안내](i18n.md) |
| 커스텀 블록과 아이템 | [블록](../../common/clientdef/blocks.go) · [아이템](../../common/clientdef/items.go) | [클라이언트 항목 편집](../../content/skygear/core/feature.go#L143) · [접속 데이터 검사](../../content/skygear/wire/wire_test.go) |
| 팩을 담은 실행 파일 | [임베딩](../../assets/assets.go) · [팩 읽기](../../common/resourcepack/pack.go#L32) | [팩 순서와 필수 다운로드](../../cmd/skygear/main.go) · [버전과 캐시](resourcepack.md) |

**의존성 확인** · [`go.mod`](../../go.mod)의 Dragonfly는 [이 저장소의 패치본](../../third_party/README.md)입니다. 특히 인벤토리 확장과 레시피 필터는 세션 패치에 의존합니다. InvUI와 WAILA는 대응하는 팩을 함께 로드해야 합니다. 다른 서버에 옮길 때는 위키의 [서버별 구현 비교](https://wiki.mcbe.dev/server/implementation-matrix/)와 [팩별 출처와 라이선스](asset-credits.md)를 먼저 확인하세요.

**검증** · 루트에서 관심 있는 줄을 실행합니다. 마지막 검사는 별도 Go 모듈인 Dragonfly 안에서 실행합니다.

```sh
go test ./common/invui ./common/chestui ./common/waila ./common/invext ./content/skygear/screens
go test ./content/skygear -run 'TestPinLook|TestEveryGameRecipeResultIsCreative|TestQuickBar'
go test ./content/skygear/machine ./content/skygear/conduit ./common/netgraph ./common/storagenet
go test ./common/sghook ./content/skygear/bgm ./content/skygear/wire
go -C third_party/dragonfly test ./server/session
```

[새 기능 등록과 테스트](extension.md) · [패치 관리](dragonfly.md) · [성능 측정](performance.md) · [전체 테스트와 기여 규칙](../../CONTRIBUTING.md)

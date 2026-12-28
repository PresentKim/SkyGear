# Dragonfly 확장

서버는 `third_party/dragonfly` 의 패치본 Dragonfly 위에서 돈다. 패치는 작게 두고, 클라이언트에 보내는 데이터와 세션 훅은 패치 밖에서 더한다.
패치 목록과 업그레이드 절차는 [third_party/README.md](../../third_party/README.md) 에 있다.

## 층

| 층 | 위치 | 하는 일 |
|---|---|---|
| Dragonfly 패치 | `third_party/dragonfly.patch` | Dragonfly 의 동작 자체(블록 규칙, 저장, 틱, 청크 전송, 월드 훅) |
| `sghook` | `common/sghook` | 세션과 패킷에 닿는 훅. 서버가 클라이언트에 보내는 패킷을 가로채 고치고, 세션의 비공개 메서드와 필드를 쓴다. Dragonfly 내부는 여기서만 건드린다 |
| `clientdef` | `common/clientdef` | 클라이언트가 접속 때 받는 아이템·블록 항목에 더하는 컴포넌트. 공개 레지스트리만 쓰고 게임을 모른다 |
| 게임 | `content/skygear` | 아이템과 블록이 `clientdef` 의 인터페이스를 구현한다. `content/skygear/core` 의 `core.EditEntries` 가 항목 고치기를 한 번 건다. 그 위의 기능 커널, 기능 패키지, 루트의 층과 이벤트가 기능에 닿는 길은 [extension.md](extension.md) |

위에서 아래로 시도한다. 패킷을 가로채거나 세션 내부를 읽고 쓰는 것으로 되면 `sghook` 에 둔다. 클라이언트 쪽 컴포넌트만 더하면 되면 `clientdef` 에 둔다.
Dragonfly 의 동작 자체를 바꿔야 하거나, 패치 없이 같은 결과를 내는 것을 이 환경에서 증명할 수 없을 때만 패치한다.

## 패치에 두는 것

- 저장, 청크 캐시, 틱 성능, 월드 트랜잭션의 panic 회복처럼 Dragonfly 안쪽의 일.
- 훅이 없는 곳에 훅을 다는 일(`HopperTransfer`, `BlockChangeHook`, `ColumnHandler`).
- 실제 클라이언트에서만 맞는지 볼 수 있는 일: 가짜 청크(`ViewFakeChunk`), `Activate` 뒤 두 번의 재전송, 커스텀 블록의 서버 쪽 부수기, 잔디 퍼짐 검사. 대체 방법이 맞는지 [docs/TODO.md](../TODO.md) 의 "실기 확인" 에서 본다.
- 같은 결과임을 증명할 수 없는 일: 퇴비통 규칙, 나뭇잎, NetherNet `LocalIP`·`PublicIP`, 레시피 필터, 창작 항목 맞춤, 로딩 중 틱당 청크 수, 값이 바뀔 때만 보내는 날씨 패킷.

패치한 곳에는 `skygear patch` 주석을 달고, 패치를 바꾸면 `third_party/README.md` 의 표를 함께 고친다.

## 플레이어 인벤토리 확장

일반 제작과 일괄 제작이 거절되면 슬롯 복구 후 `HandleCraftRejection` 콜백을 호출한다. 재료 부족, 배치 오류, 결과 슬롯 한도 초과는 별도 오류로 구분한다. 그 밖의 오류는 재시도만 안내하고 연속 알림은 플레이어별로 2초 간격으로 제한한다.

[`linkedInventory`](../../content/skygear/screens/inventory.go#L25)에서 [`invext.Layout`](../../common/invext/layout.go) 하나에 기능을 등록한다. 실제 인벤토리 0–35번은 저장, 줍기, 사망 처리에 그대로 쓰인다. 세이브에 들어올 때 `New()`로 플레이어별 버튼을 만들고 퇴장 시 해제한다.

- 고정 버튼은 `Button(번호, 아이콘, 처리 함수)` 으로 36번부터 연속 등록한다. 중복, 빈 구간, 번호 범위 초과는 등록 시 오류다. 아이콘의 최대 수량은 2여야 한다. 버튼마다 무작위 NBT를 붙이고 서버가 한 개 버리기 요청만 처리한다. 버리기 자체는 거절한다.
- 현재 36번은 가방, 37번은 열린 보관함이다. 추가 버튼은 `Crafting` 앞에 넣고 `sg_quick.json` 의 `$sort_slot` 과 번호를 맞춘다. 입력은 `combined_hotbar_and_inventory_items` 의 절대 번호를 쓴다.
- 마지막에 `Crafting(l.Next(), 54, 공급자)` 을 한 번 호출한다. 방향 상수 순서(아래·위·북·남·서·동)로 열 수 있는 첫 상자 하나만 연결한다. 큰 상자는 두 뚜껑을 검사하고 54칸을 함께 쓴다. 37번 버튼 이름에 크기와 방향을 담고 방향만 바뀌어도 네트워크 ID를 갱신한다. 버튼이 늘면 시작 번호도 이동한다. 공급자는 월드 트랜잭션 안에서 접근 가능 여부를 다시 확인하고 실제 인벤토리를 돌려준다.
- [제작대 화면](../images/play/workbench.jpg)에서 [`sg_linked.json`](../../assets/resourcepack/inventoryui/ui/sg_linked.json)은 일반 상자 38–64번(27칸) 또는 큰 상자 38–91번(54칸)을 3열로 표시한다. 각 칸은 `common.container_item`으로 꺼내기, 넣기, 교환을 지원한다. 버튼 수나 연결 한도가 바뀌면 행 번호와 용량 표시도 맞춘다.
- 일괄 제작은 제작 요청과 소비 칸 사이의 결과 설명(`CraftResultsDeprecated`)을 건너뛴다. 같은 요청 안에서 소비한 칸을 결과 칸으로 다시 쓰므로 클라이언트가 지정한 소비 칸을 우선 확인하고, 부족하면 제작 칸, 플레이어 인벤토리, 연결 상자 순으로 재료를 찾는다. 재료 종류와 수량은 서버 레시피로 검증한다. 커서와 결과 칸의 아이템은 재료로 쓰지 않는다. 실패하면 변경한 실제 칸을 요청 전 상태로 복구한다.
- 제작대를 열기 전에 창 0의 전체 내용을 보내고, 연결 중에는 바뀐 칸만 갱신한다. 칸 수가 달라지거나 제작대가 닫히면 전체 내용을 다시 보낸다. 제작 칸에 이미 옮긴 잔여 재료는 바닐라 창 닫기 동작에 따라 개인 인벤토리로 들어갈 수 있다.

패킷 훅만으로는 요청 안의 여러 이동, 예측 ID, 자동 제작과 실패 복구를 함께 처리할 수 없어 Dragonfly의 세션에 연결했다. `go test ./common/invext ./content/skygear/screens` 와 `third_party/dragonfly` 에서 `go test ./server/session` 으로 검증한다.

## 아이템에 클라이언트 컴포넌트 더하기

`sghook.EditCustomItems` 가 서버가 보내는 아이템 항목을 고치고, `clientdef.ItemEntry` 가 등록된 커스텀 아이템에서 컴포넌트를 읽어 더한다. 아이템이 인터페이스를 구현하면 된다.

- `clientdef.Digger`: `minecraft:digger` 의 블록별 캐기 속도(예: 망치, 크룩).
- `clientdef.TagDigger`: 도구 태그별 캐기 속도(`TagSpeed`; 팅커 도구).
- `item.Usable`: `minecraft:use_modifiers`. `item.Fuel`: `minecraft:fuel`.
- 아이콘은 업스트림의 `Texture()` 를 구현한다.

## 블록에 클라이언트 컴포넌트 더하기

`sghook.EditCustomBlocks` 가 서버가 보내는 블록 항목을 고치고, `clientdef.BlockEntry` 가 등록된 커스텀 블록에서 아래를 더한다.

- `block.Breakable`: `BreakInfo` 의 도구 태그(`tag:...`)와 곡괭이 등급.
- `block.Activatable`: 클릭을 서버로 보내는 상호작용 표시.
- 속성은 이름 순으로 정렬한다(클라이언트가 상태 번호를 매기는 순서와 맞춘다).
- `clientdef.ExtraProperties` 를 구현하면 `ClientExtras()` 의 충돌 상자(`CollisionBoxes`)와 지오메트리 뼈 보임(`BoneVisibility`)을 기본 컴포넌트와 같은 조건의 퍼뮤테이션에 더한다.
- `clientdef.RenderMethods` 를 구현하면 `ClientRenderMethods()` 가 재질의 렌더 방식 이름을 바꾼다(예: 누에 나뭇잎의 `alpha_test` → `alpha_test_single_sided`).

항목의 모양이 기대와 다르면 `BlockEntry` 가 블록 이름을 담아 panic 한다. `TestWire` 가 같은 길을 타므로 Dragonfly 를 올린 뒤 먼저 여기서 걸린다.

## 클라이언트 데이터 검증

`content/skygear/wire` 의 `TestWire` 는 서버를 `cmd/skygear` 와 같은 방식으로 세워 가짜 클라이언트를 한 번 접속시키고, 받은 블록 항목·아이템 등록·제작 데이터·창작 목록을 항목마다 해시해 `testdata/*.golden` 과 맞춘다. 접속을 흉내 내는 도구는 `common/sghook/hooktest` 다(`Join`, `Canon`, `CanonWith`, `Golden`).

`items.byname.golden`, `recipes.byname.golden`, `creative.byname.golden` 은 같은 항목을 아이템 id 대신 아이템 이름으로 적은 것이다(`wire/byname_test.go`, `hooktest.CanonWith`). 커스텀 아이템의 id 는 등록 순서라서 패키지 초기화 순서만 바뀌어도 앞의 세 골든은 수백 줄이 바뀌지만 이 셋은 그대로다. 확인하는 순서는 [extension.md](extension.md) 의 "id 만 바뀌는 변경"에 있다.

```sh
go test ./content/skygear/wire/                              # 골든과 비교
SKYGEAR_GOLDEN=update go test ./content/skygear/wire/        # 골든 다시 기록
SKYGEAR_GOLDEN_DUMP=/tmp/a go test ./content/skygear/wire/   # 항목마다 전체 글을 /tmp/a 에 씀
diff -r /tmp/a /tmp/b                                        # 두 트리의 덤프 비교
```

클라이언트 데이터를 옮기거나 패치를 바꾼 변경은 골든이 그대로여야 한다. 클라이언트가 받는 것을 바꾸려는 변경만 골든을 다시 기록하고, 커밋 메시지에 이유를 쓴다.
골든이 바뀌면 불일치한 항목 이름이 나온다. 무엇이 달라졌는지는 두 트리를 덤프해 `diff -r` 로 본다.

## Dragonfly 올리기

절차는 [third_party/README.md](../../third_party/README.md) 의 업그레이드 절차를 따른다. 올린 뒤에는 `TestInternals`(`sghook` 이 이름으로 기대는 내부)와 `TestWire` 를 돌린다.

# 기계

기획: [02-skygear.md §11](../design/02-skygear.md). 코드: `content/skygear/machine/machine.go`.

## 창

- 기계를 우클릭하면 기계의 27칸 상자(`State.storage`)가 열린다(`machine/screen.go` `ShowMachine`). 제목 표식 `§d§m§<n>` 으로 `skygear` 팩의 `ui/sg_machine.json` 이 그 기계의 칸만 정해진 자리에 그린다. 아이템은 클라이언트가 바로 옮기고, `machineHandler` 가 칸마다 역할(넣는 칸·결과 칸·충전 칸·조합법 칸)에 맞지 않는 이동을 막는다.
- 진행 화살표·링, 에너지 게이지는 표시 칸의 아이템이다(`ShowProgress`, `ShowEnergy`). 창 오른쪽 위 어두운 막대에 범위 버튼(25번, 범위가 있는 기계만, 망원경)과 정보 아이콘(26번, 얇은 "?" 그림)이 있다. 범위 버튼을 누르면 범위 화면이 열리고, 뒤로 가기는 기계 창을 다시 연다.
- 범위 화면(`rangeview.go` `showRangeScreen`, 메뉴 창의 `range` 페이지)은 오른쪽에 기준점(범위 중심을 기계에서 옮긴 만큼) x·y·z 와 범위(반지름) x·y·z 를 한 줄씩 빼기·더하기 버튼과 함께 두고, 왼쪽에 3D 미리보기(`3d_structure_renderer`)를 둔다. 렌더러는 고정 좌표만 받으므로(배열을 바인딩이나 식으로 만들 수 없다), 서버가 기계·범위·그 아래 한 층을 원점 위 예약 영역(`invui.PreviewY` 부터, 크기 `invui.RangePreviews` 중 담기는 가장 작은 상자)에 그 플레이어에게만 블록으로 복사해 보낸다(`preview` 소유자 `machine.range`). 공기가 아닌 블록과 범위 모서리의 하늘색 유리가 보이고, 끌면 돌아간다. 화면을 닫거나 뒤로 가면 복사본을 지운다. 예약 영역은 클라이언트가 불러 둔 청크여야 하므로 원점에서 아주 멀리 떨어진 섬에서는 비어 보일 수 있다.
- 자동 제작기의 조합법 칸(4번)은 비어 있을 때 누르면 연구한 조합법 목록(메뉴 창, 96개씩 쪽 넘기기)이 열리고, 고르면 기계 창으로 돌아온다. 만들 아이템을 그 칸에 올려 두어도 고른다. 조합법이 있을 때 누르면 지운다.

## 구조

- 블록 타입 `Machine{Kind}` 하나가 종류(`crusher`, `sieve`, `auto_sieve`, `auto_miner`, `harvester`, `alloy_smelter` …)마다 따로 등록된다.
  식별자는 `skygear:<종류>` 다. 모델·텍스처는 리소스팩 `assets/resourcepack/skygear/`(`models/blocks/`, `textures/`)에 있고, Go 에는 식별자·재질 이름만 둔다(`blockmodel/models.go`).
- 체 세 종류는 상태 하나(`skygear:look`, 끼운 메쉬 단계×내용물×높이의 번호 `000`~)가 있는 블록이라 메쉬(여섯 단계, 단계마다 색이 다른 `sieve_mesh_<단계>` 텍스처를 입힌 양면 평면 한 장)와 내용물·진행(8단계, 높이 6픽셀에서 1픽셀까지)이 모델에 보인다. 나무 매듭·철제 구동부·자수정 장식이 있는 전용 틀 세 종류와 Ex Nihilo Fabrico 기반 메쉬는 `tools/fabricotex`가 만든다(창 없음, [sieve.go](../../content/skygear/machine/sieve.go)). 상태를 하나로 둔 것은 클라이언트가 런타임 ID를 상태 순서대로 짝짓기 때문이다.
- 설치된 기계는 `machine.State`(포인터)를 가진다. Dragonfly 상자처럼 블록 값이 상태를 가리키고,
  블록 엔티티 NBT(`Items`, `Progress` …)로 월드와 함께 저장된다.
  설치할 때는 `HandleBlockPlace` → `machine.Place` 가 새 상태로 바꿔 놓는다.
- 기계 인벤토리는 27칸 `chestui.Storage` 그 자체다. 창의 칸이 곧 입력·출력 칸이고, 나머지는 회색 판유리(조작 불가).
  창 제목의 표식(`§d§m§<n>`)으로 리소스팩이 기계별 레이아웃을 골라 필요한 칸만 보여 준다([json-ui.md](json-ui.md)). 자동 농작물 수확기는 채굴기 레이아웃(`§d§m§3`)을 같이 쓴다. `§d§m§2`는 화살표·출력 4칸·게이지가 있는 레이아웃이다. 이차원 에센스 수집기(`§d§m§c`, `collector_slots`)는 받을 몬스터 칸(버튼 칸 25를 막대 대신 창 왼쪽에 크게), 화살표, 에센스 4칸 순서로 그린다. 수집기의 화살표 칸은 진행 화살표 대신 수집 게이지(`CollectGauge`, `collect_0`~`collect_14`)다: 보라 에센스가 다음 수집까지 1초에 한 장씩 유리 화살표를 채우고, 수집한 직후 장은 화살촉이 빛나며, 받을 몬스터가 없으면 빈 회색 화살표(`collect_off`)다. 툴팁은 다음 수집까지 남은 초다. 그림은 `go run ./tools/gaugetex` 가 그린다.
- 진행도 칸에는 진행 화살표 아이템(`progress_0`~`progress_10`)이 10% 단위로 들어간다 진행 화살표·링·수집 게이지 그림은 모두 수집기와 같은 유리 모양(Ore UI 외곽선 `#1E1E1F`, 어두운 유리, 밝은 윗줄)으로 `go run ./tools/gaugetex` 가 그린다.
- 26번 칸은 **정보 아이콘**(`skygear:machine_info`)이다: 이름은 기계 이름, 설명(툴팁)은 하는 일. 칸 배치가 아니라 창 오른쪽 위 모서리 위의 어두운 컨트롤 막대(`sg_machine.control_bar`, 메뉴 화면의 컨트롤 막대와 같은 모양)에 닫기 버튼 왼쪽으로 그려지고, 모든 기계 창에서 같은 자리에 있다.
- **모두 꺼내기·모두 넣기**는 모든 창고와 같은, 창 오른쪽 바깥의 세로 버튼 줄이다(common inventoryui `ui/sg_quick.json`, [chestui.md](chestui.md)). 클라이언트가 칸마다 빠른 이동(쉬프트 클릭)을 하므로 서버 버튼이 없다. 기계 창에서는 레이아웃마다 꺼낼 칸을 출력 칸으로 거르고(`sg_machine.json` `$sg_machine_outputs`, `quickbar_test.go` 가 `machine.Kinds` 와 맞는지 본다), 넣기는 핫바까지 옮긴다. 클라이언트는 빈 칸 아무 데나 넣으려 하므로, 입력이 아닌 칸에 놓이는 아이템을 서버가 취소하고 기계가 받는 것이면 같은 월드 작업으로 입력 칸에 채운다(`machineHandler.HandlePlace`, `putFrom`: 같은 종류가 있는 칸에 먼저, 없으면 빈 칸 하나에, 안 들어가는 것은 플레이어에게 남음). 손으로 하는 쉬프트 클릭도 같다.
- 진행 칸(화살표)에는 진행도만 쓴다. 기계 블록을 부수면 내용물과 함께 나온다. 여러 명이 같이 열어도 같은 내용이 보인다.
- 블록 `Tick`(20틱/초)으로 동작한다. 인스턴스가 활성인 동안만 돈다. 로드 반경 밖의 소유 청크는 청크별 로더로 계속 돈다.
- 진행도는 기계 창과 WAILA 에서, 체는 모델로 본다.

| 종류 | 입력칸 | 출력칸 | 진행도 | 주기 |
|---|---|---|---|---|
| 분쇄기 | 11 | 15 | 13 | 80틱 |
| 체(손) | 10(1개) | 없음(위로 떨굼) | 모델 | 손으로 4단계 |
| 합금로 | 10, 11 | 15 | 화살표(13) | 100틱, 에너지 20 RE/t, 창 `§d§m§6` |
| 몬스터 시뮬레이터 | 10(에센스) | 13~16 | 화살표(12) | 200틱, 에너지 40 RE/t, 창 `§d§m§2` |
| 유체 탱크 | 없음 | 없음 | 없음 | 창 없음, 양동이·액체 도관, 16,000 mB(`fluidmachine.go`) |
| 전기 도가니 | 10(조약돌) | 없음(탱크) | 없음 | 20틱, 30 RE/t, 용암 250 mB, 창 없음 |
| 용암 발전기 | 없음 | 없음 | 없음 | 80 RE/t, 2틱 1 mB, 창 없음 |
| 광석 세척기 | 10(원석) | 13~16 | 화살표(12) | 60틱, 40 RE/t, 물 250 mB → 가루 2개, 창 `§d§m§2`(양동이를 들고 우클릭하면 물이 찬다) |
| 에너지 셀 | 없음 | 없음 | 없음 | 창 없음, 100,000 RE, 도관·이웃과 주고받음 |
| 전기 화로 | 11 | 15 | 화살표(13) | 100틱, 30 RE/t, 창 `§d§m§1` |
| 아이템 흡수기 | - | 13~16 | 링(10) | 10틱마다 한 묶음, 5 RE/t, 창 `§d§m§3` |
| 자동 벌목기 | 10(묘목) | 13~16 | 화살표(12) | 60틱, 15 RE/t, 창 `§d§m§2` |
| 자동 제작기 | 0·1·2·9·10·11·18·19·20 | 6·7·15·16 | 화살표(13), 조합법 칸 4 | 40틱, 25 RE/t, 창 `§d§m§7` |
| 정수 추출기 | 0·1·2·9·10·11·18·19·20 | 6·7·15·16 | 화살표(13) | 레시피마다 160~320틱(`State.period`), 40 RE/t, 창 대신 정수 추출기 화면(`labui.go`)으로 정수를 고르고 넣고 뺀다. 고른 레시피의 재료만 받고 `Recipe` 에 정수 종류로 저장한다. 레시피는 `machinerecipe.Labs`. 플라스크는 `lablook.go`에서 정수 종류, 진행률 6단계, 실제 작업 여부에 따라 블록 재질을 바꾼다. 레시피 미선택 시 빈 병, 선택 시 최소 한 줄, 전력 부족 시 현재 수위, 출력 대기 시 최고 수위를 표시한다. |
| 자동 체 | 10 | 13~16(칸 4개, 호퍼·도관이 꺼냄; 가득 차면 멈춤) | 화살표(12) | 60틱 |
| 마법 체 | 10(블록), 11(에센스) | 13~16 | 화살표(12) | 90틱, 40 RE/t, 창 `§d§m§9`(`magicsieve_slots`). 에센스 칸은 `Def.Charge`, 역할 `roleCharge`. 에센스 하나가 24번 충전하고, 충전·몬스터는 `charges`·`mob`(시뮬레이터와 같은 NBT)에 저장된다. 테마 표는 `sievetable/magicsieve_tables.go`, 굴리기는 `magicsieve.go` |
| 자동 자원 채굴기 | - | 13~16 | 10 | 40틱 |
| 자동 농작물 수확기 | - | 13~16 | 10 | 40틱 |

### 정의, 플래그, 소유

- 종류마다 `Def` 하나가 `Kinds` 에 이름으로 들어 있고, `Order` 가 블록과 아이템을 등록하는 순서다. 다른 기능의 종류도 여기에 같이 적어서 등록 순서(클라이언트가 받는 아이템 id)가 설치된 기능에 따라 달라지지 않는다.
- 기계 틀이 종류에 따라 다르게 하는 일은 `Def` 의 플래그로 적는다. `NoDisplay` 는 계속 갱신할 창이 없는 종류(에너지 셀, 유체 탱크, 전기 도가니, 용암·태양광·수력 발전기, 서랍 종류 셋, 팅커 테이블, 이차원 에센스 수집기, 보구 제작대)이고 틱이 창의 진행, 에너지 게이지, 정보 아이콘을 갱신하기 전에 끝난다. `NoWindow` 는 클릭해도 아무 일이 없는 종류(저장망 케이블), `Cycle` 은 일이 있든 없든 주기가 도는 종류(수확기)다. 수확기 범위가 위아래로 움직이는 것은 `tier.go` 의 `rangeLifts` 표다.
- 다른 기능의 종류는 `Def.Owner` 에 그 기능 이름이 있다. 그 기능이 `Setup` 에서 `machine.Register(kind, machine.Behaviour{…})` 로 동작을 건넨다(각 기능의 `kinds.go`, 농장은 `farm/harvester.go` 의 `registerKinds`). `Behaviour` 의 필드는 `Click`, `Run`, `Insert`, `Peek`, `Extract`, `Accepts`, `Lines`, `Info` 이고, 비운 필드는 기계 틀이 자기 종류에 하는 대로 한다. 틀은 등록된 동작을 `Def.Hooks()` 로 읽는다.
- 기능 목록을 설치할 때 기계 기능의 `Check` 인 `CheckKinds` 가 `Order` 의 종류 가운데 `Owner` 가 있는데 등록되지 않은 것을 찾는다. 하나라도 있으면 `machine kinds without behaviour: …` 오류로 시작이 멈춘다. 검사가 끝난 뒤의 `Register` 는 패닉한다(`kinds.go`).

| 소유 | 종류 | 등록하는 동작 |
|---|---|---|
| `farm` | `harvester` | `Run` |
| `storage` | `drawer_controller`, `drawer_interface` | `Click`, `Insert`, `Peek`, `Extract`, `Lines` |
| `storage` | `drawer_trim` | `Click`(아무 일도 안 함), `Lines: machine.NoLines` |
| `tinker` | `tinker_table` | `Click`, `Lines: machine.NoLines` |
| `dimension` | `essence_collector` | `Click`, `Info`(받는 몬스터) |
| `dimension` | `relic_table` | `Click`, `Lines: machine.NoLines` |
| `netstore` | `net_controller` | `Click`, `Run`, `Insert`, `Peek`, `Extract` |
| `netstore` | `net_cable` | 없음(`machine.Behaviour{}`) |
| `netstore` | `disk_drive` | `Accepts` |
| `netstore` | `net_terminal` | `Click`, `Insert`, `Peek`, `Extract` |
| `netstore` | `net_importer`, `net_exporter` | `Click`, `Run`, `Accepts` |
| `netstore` | `net_external` | `Click`, `Run` |
| `netstore` | `pattern_encoder` | `Click`, `Accepts` |
| `netstore` | `net_autocrafter` | `Run`, `Accepts` |

`machine` 은 기능 칸의 패키지를 하나도 import 하지 않는다(`TestMachineImportsNoFeature`). 종류를 소유한 기능이 `machine` 을 import 한다.

### 클라이언트 모양

종류마다 모양이 하나다(`shape.go` 의 `shapeOf`). 정육면체(`shapeCube`)는 면마다 텍스처를 붙이고 일부는 단계나 작동 모습을 상태로 둔다(`tierlook.go`, `animate.go`). 체(`shapeSieve`)는 메쉬 위의 내용물을 상태로 두는 체 모델이다(`sieve.go`). 저장망 블록(`shapeNet`)은 팔과 방향을 상태로 두는 얇은 블록이다(`netshape.go`). 상태, 순열, 기본 속성, 추가 컴포넌트가 모두 이 모양에서 나온다.

## 아이템 이동

- 호퍼: 위·옆 호퍼 → `InsertItem`(입력에 받을 수 있는 아이템만 1개씩), 아래 호퍼 ← `ExtractItem`(출력에서 1개씩).
- 받을 수 없는 아이템(분쇄기에 흙 등)은 호퍼에 남는다.
- 기계는 결과를 이웃에 밀어 넣지 않는다. 결과 칸에 쌓이고, 아래 호퍼나 어느 면의 아이템 도관이 꺼낸다.
- 체의 부산물은 칸에 두지 않는다: 손 체는 위로 떨군다. 자동 체는 창의 출력 칸 4개에 쌓고(손 체 클릭으로는 진행하지 않는다, 클릭하면 창이 열린다), 칸에 자리가 없으면 멈춘다. 창 배치는 `sieve_slots`(제목 표식 §d§m§2)다: 입력 10, 화살표 12, 출력 13~16, 에너지 게이지 17. 출력 칸에 자리가 없으면 걸러 낸 물건은 기계 안(pending)에 두고 자리가 날 때까지 기다린다(부술 때 같이 나온다). 종류가 4개보다 많은 체 표도 돈다.
- 자동 농작물 수확기: 같은 높이 9×9에서 다 자란 밀·당근·감자·비트를 거둬 다시 어린 작물로 두고, 수박·호박 블록을 자르고, 핀 마법 식물을 거둔다.
- 자동 자원 채굴기: 캐는 동안 주변 플레이어에게 그 블록이 금 가는 모습(`StartCrackAction`, 남은 시간)을 보내고 다 캐면 부서지는 파티클을 낸다.
  아래 블록이 일반 블록(블록 엔티티·액체·부술 수 없는 블록 제외)이면 돌곡괭이로 캔 결과를 출력 칸에 넣는다.

## 기계의 한 틱과 강화 단계

- `Machine.Tick`이 상태를 `factory.machines`(`FactoryOf(s)`)에 올리고 `st.Stuck`을 지운 뒤, `st.Reps()`번 `runMachine`(종류별 동작)을 돌린다. 막히거나(`Stuck`) 아무 진전이 없는 반복은 멈춘다. 에너지는 `TickWork()`가 `consume()`으로 쓴다.
- 강화 단계(`State.Tier`, NBT `Tier`)는 `tier.go`의 `TierSpecs`가 정한다: 반복 횟수(속도), 작업당 에너지(`useCost`), 버퍼(`EnergyCap`), 발전량·연료 속도, 범위(`Area`). 발전기·에너지 셀은 반복하지 않는다.
- 출력은 `Emit`·`RoomFor`를 쓴다([monitor.md](monitor.md)).
- 마법 체는 자동 체 코드(`runAutoSieve`)를 같이 쓴다.

## 검증

- 단위: `machine/machine_test.go`(분쇄·자동 체·채굴·창 조작 제한·NBT 왕복·부술 때 드롭), `machine/sieve_test.go`, `farm/harvester_test.go`, `tinker/hammer_test.go`. 호퍼가 낀 무인 라인(`TestHandsFreeLine`)과 도감·자동 채움이 낀 체 테스트는 루트의 `machine_test.go`, `sieve_test.go` 에 있다.
- 종류 등록: `machine/kinds_test.go` 가 등록되지 않은 종류의 오류, `Register` 가 패닉하는 경우, `Order` 와 `Kinds` 가 같은지, 플래그가 붙은 종류, 종류마다 모양이 하나인지 본다. 루트의 `kinds_test.go`(`TestKindOwners`)는 종류마다 소유 기능이 `kindOwners` 와 같고 목록에 있으며 모두 등록되었는지 본다.
- 핀: 루트의 `pin_kinds_test.go`(`TestPinKinds`, `testdata/pin/kinds.golden`)가 종류마다 서서·웅크려 클릭한 결과, 창의 정보 아이콘, 창 칸의 역할과 받는 아이템을 고정한다. `TestForeignKindsRoundTrip` 은 다른 기능의 종류가 이름으로 저장되고 다시 읽히는지 본다.
- 실기 확인 항목은 [TODO](../TODO.md).

## 진행 칸의 모양

진행 칸은 기계가 하는 일에 따라 모양이 다르다(`progressLook`). 입력을 출력으로 바꾸는 기계(분쇄기, 전기 화로, 합금로, 자동 체, 마법 체, 광석 세척기, 몬스터 시뮬레이터, 자동 벌목기, 자동 제작기, 정수 추출기)는 입력 쪽부터 차는 **화살표**(`progress_0`~`progress_10`)다. 입력 없이 주기마다 반복하는 기계(자동 자원 채굴기, 아이템 흡수기, 자동 농작물 수확기)는 위에서부터 시계 방향으로 차는 **링**(`cycle_0`~`cycle_10`)이다. 수확기의 주기는 할 일이 있든 없든 계속 돈다(수확할 작물이 없어도 100%에서 멈추지 않는다). 발전기는 타고 있는 연료가 남은 만큼 차 있는 **번개**(`FuelGauge`, `fuel_0`~`fuel_10`)로, 연료가 줄면 위에서부터 빈다. 연료가 조금이라도 남으면 한 칸은 보인다. 진행 칸 아이템은 10%마다 바뀐다.

진행 칸의 툴팁은 기계가 하는 일을 이름으로 쓴다(`progressKeys`: 분쇄, 제련, 합금, 체질, 세척, 시뮬레이션, 벌목, 제작, 추출, 채굴, 흡수와 진행률). 한 주기가 10초(200틱, 속도 배수로 나눈 값) 이상인 기계는 주기를 시작한 뒤 남은 초도 붙인다(`machine.progress.left`, 몬스터 시뮬레이터와 정수 추출기). 남은 초가 바뀌면 툴팁도 바뀐다.

## 정육면체 블록 (모델링 없음)

자동 자원 채굴기·자동 농작물 수확기는 모델 없이 바닐라 정육면체(`minecraft:geometry.full_block`)에 텍스처를 붙인다(`blockmodel/models.go` `CubeProperties`).
텍스처는 `textures/blocks/<이름>_<side|up|down>.png` 3장: 네 옆면은 `side` 하나를 같이 쓴다(방향 없음).
이름은 `auto_miner`, `harvester`다. 면 그림만 바꾸려면 PNG를 교체한다.
놓는 방향으로 돌지 않는다.

분쇄기도 모델 없는 정육면체지만 정면이 따로 있다(`blockmodel.FrontCubeProperties`): `textures/blocks/<이름>_<front|back|side|up|down>.png` 5장, 정면 **남쪽**·후면 북쪽·좌우 두 옆면은 `side` 공통. 블록 아이템은 인벤토리에서 남쪽 면이 보이게 그려지므로 정면을 남쪽에 둔다(서랍은 기본 상태를 남쪽으로: `storage.DrawerFacings`). 블록 아이템은 인벤토리·폼에서 블록 모양 그대로 보이므로 아이템 아이콘 텍스처는 두지 않는다.

## 에너지 게이지

에너지를 담는 기계의 창에는 **에너지 게이지**가 있다: 창 왼쪽 열에 세로 건전지가 10단계로 빨갛게 차오르고, **마우스를 올리면** "에너지 보유량/최대량 RE"가 뜬다(`State.ShowEnergy`, 0.5초마다 갱신). 게이지는 슬롯 17(`EnergyGaugeSlot`)의 `EnergyGauge` 아이템이고, 이름 끝의 숨은 서식 코드(`GaugeMark`, `§g§0`~`§g§a`)로 `ui/sg_machine.json`의 `power_column` 이 채움 높이를 고른다. 에너지가 없는 기계는 슬롯 17이 채움 유리라 열 전체가 보이지 않는다. 운영자 시험 공장(`unlimited`)의 기계는 가득 찬 것으로 보인다.

건전지 아래 칸(슬롯 8, `StatusSlot`)은 기계가 멈춘 동안 빨간 차단 아이콘(`skygear:btn_stopped`)을 보여 주고, 마우스를 올리면 멈춘 이유(에너지 부족, 출력 슬롯 부족, 연료 부족)가 뜬다(`State.showStop`, 이름 끝 `StopMark`). 돌아가는 동안은 채움 유리라 빈 칸으로 보인다. 슬롯 8은 저장망 기계의 입력 칸이라 `Marker` 가 있는 기계 창에만 쓴다.

# 게임 규칙과 자동화 구현

[구현 안내](README.md) · [플레이 가이드](../play.md) · [기능 추가 절차](extension.md) · [패키지 의존 관계](../../content/skygear/README.md)

스카이기어의 게임 규칙은 [`Features` 목록](../../content/skygear/features.go)에 등록됩니다. 아래에서는 먼저 광석과 드래곤 알을 예로 들어 여러 기능이 맞물리는 지점을 살펴본 뒤, [기능별 코드 표](#기능별-코드-표)에서 필요한 구현을 찾습니다. 위키의 [제작 데이터](https://wiki.mcbe.dev/server/crafting-data/)와 [서버의 커스텀 블록·아이템](https://wiki.mcbe.dev/guides/server-custom-blocks-items/)은 Bedrock에 정보를 전달하는 방법을 설명합니다. 수율과 비용은 이 서버의 규칙입니다.

## 철광석 하나의 수율이 바뀌는 과정

[자갈 드롭 표 사진](../images/play/sieve.jpg) · [플레이어용 계산](../play.md#같은-철광석으로-주괴를-몇-개나-만들-수-있을까) · [원작 팩과의 대응 관계](../design/16-ore-balance.md)

1. [체 드롭 표](../../content/skygear/sievetable/sievetable.go#L93)는 투입 블록과 메쉬 등급으로 결과를 고릅니다. [자동 체](../../content/skygear/machine/sieve.go#L460)는 입력과 출력 공간을 확인하고, [완료 처리](../../content/skygear/machine/sieve.go#L427)는 손 체와 자동 체의 결과를 각각 월드와 출력 칸으로 보냅니다.
2. [광석 규칙](../../content/skygear/sgitem/ore.go#L17)에 따라 광석 조각 4개가 광석 블록 하나가 됩니다. [망치](../../content/skygear/sgitem/ore.go#L157)로 캐면 가루 2개가 나옵니다. [분쇄기](../../content/skygear/machine/machine.go#L1907)는 최대 생산량이 들어갈 공간을 확인합니다. 기본으로 원석 3개를 주고 50% 확률로 1개를 더 주는 판정을 독립적으로 두 번 합니다.
3. [세척기](../../content/skygear/machine/fluidmachine.go#L240)가 원석마다 물 250 mB를 써서 [가루 2개](../../content/skygear/sgitem/ore.go#L172)를 만듭니다. 전량 세척 후 제련하면 기대 수율은 `(3 + 0.5 + 0.5) × 2 = 8`입니다. 한 번의 결과는 6·8·10개 중 하나입니다.

[광석 분쇄와 보너스 테스트](../../content/skygear/machine/machine_test.go#L474) · [세척기의 물과 결과 검사](../../content/skygear/machine/machine_test.go#L644)

## 전력과 물류가 만나는 곳

[생산 라인 통합 테스트](../../content/skygear/machine_test.go#L19)는 실제로 월드에 채굴기, 아이템 도관, 분쇄기, 호퍼와 상자를 놓고 조약돌이 자갈로 바뀌어 상자에 들어가는지 봅니다. 이 예제에서 끝의 호퍼를 자동 체와 색상별 도관으로 바꾸면 [플레이 가이드의 생산 라인](../play.md#첫-생산-라인-만들기)이 됩니다.

- **물과 용암** · [배럴 갱신](../../content/skygear/farm/barrel.go#L772)은 식물의 [물 생성 시간](../../content/skygear/farm/barrel.go#L819)과 돌을 녹이는 [아래 블록의 열량](../../content/skygear/farm/barrel.go#L101)을 따로 계산합니다. [물 한 양동이](../../content/skygear/farm/barrel_test.go#L45)와 [열원이 바뀔 때의 용암 생산](../../content/skygear/farm/barrel_test.go#L134)을 비교해 보세요.
- **직접 전력 공급** · [연소 발전기](../../content/skygear/machine/generator.go#L28)는 기본 20 RE/t를 만듭니다. [에너지 망](../../common/energy/grid.go#L313)이 맞닿은 공급원과 소비자 사이도 처리하므로 첫 정수 추출기에 전기를 보낼 수 있습니다. [기본 소비 값](../../content/skygear/machine/machine.go#L303)과 [강화 단계의 반복 횟수와 소비량](../../content/skygear/machine/tier.go#L100)을 구별하세요.
- **첫 연결** · 새 아이템 도관을 붙이면 [모든 면을 끕니다](../../content/skygear/conduit/bundle.go#L509). 물건이 움직이지 않을 때는 [면 설정](../../content/skygear/conduit/conduitform.go#L101)에서 꺼낼 쪽의 출력과 받을 쪽의 입력을 켜고 색을 맞췄는지 확인하세요.
- **호퍼와 도관** · [`StepHopper`](../../content/skygear/hopper/itemlink.go#L28)와 [아이템 망](../../common/itemnet/itemnet.go)은 [`itemio`](../../common/itemio/itemio.go#L45)의 넣기·꺼내기 규칙을 공유합니다. [`Transfer`](../../common/itemio/itemio.go#L107)는 받을 수 있는 수량을 확인하고 수신자가 거절한 종류는 건너뜁니다. [입출력 문서](itemio.md)와 [전송 테스트](../../common/itemio/itemio_test.go)를 보세요.
- **정지 원인** · [`TickMonitor`](../../content/skygear/machine/monitor.go#L143)가 생산 기록과 알림을 갱신합니다. [생산량 집계·경고 테스트](../../content/skygear/machine/monitor_test.go#L27)는 재료가 들어오지 않는 대기 상태와 고장 알림을 구별합니다. [태양광과 수력](../../content/skygear/machine/naturegen.go#L111)은 주변 환경도 확인합니다.

## 서랍에서 주문 제작까지

[단말 사진](../images/play/terminal.jpg) · [서랍 구조](drawer.md) · [저장망 설계](storagenet.md) · [아이템 키](saves.md#아이템-한-종류를-디스크에-세는-방법)

1. **같은 물건을 모읍니다.** [`Drawer.Insert`와 `Extract`](../../content/skygear/storage/drawer.go#L158)가 수량을 관리하고 [`SetLocked`](../../content/skygear/storage/drawer.go#L482)가 내용이 비어도 종류를 유지할지 정합니다. [서랍 컨트롤러의 탐색](../../content/skygear/storage/storage.go#L134)과 [두 컨트롤러가 붙은 경우](../../content/skygear/storage/drawer_test.go#L646)를 함께 보세요.
2. **망을 확인합니다.** [`Network.Online`](../../content/skygear/netstore/network.go#L70)은 그 망이 현재도 유효한지, 컨트롤러가 하나인지, 노드 한도와 전력 조건을 만족하는지 확인합니다. [케이블이 끊어졌는데 예전 창을 유지한 경우](../../content/skygear/netstore/network_test.go#L257)에도 옛 망으로 재고를 바꾸면 안 됩니다.
3. **부품을 거슬러 올라갑니다.** [제작대 패턴과 기계 처리 패턴](../../content/skygear/netstore/pattern.go#L40)을 입력하면 [`Calculate`](../../common/storagenet/calc.go#L160)가 재고, 중간 결과와 하위 패턴을 조합합니다. [순환·대체 패턴·남은 재료·계산 한도](../../common/storagenet/calc_test.go#L41)는 월드가 없어도 테스트할 수 있습니다.
4. **주문을 확정합니다.** [`launch`](../../content/skygear/netstore/craft.go#L351)는 재고 사본으로 별도 고루틴에서 계산합니다. [`finishJob`](../../content/skygear/netstore/craft.go#L379)이 월드 트랜잭션에서 망의 유효성과 작업 수를 확인하고 [재료를 예약](../../common/storagenet/task.go#L84)합니다. 그사이 재고가 부족해졌으면 한 번 더 계산합니다.
5. **기계에서 결과가 돌아옵니다.** [작업 실행](../../common/storagenet/task.go#L194)과 [결과 수신](../../common/storagenet/task.go#L253)을 [게임의 작업 처리](../../content/skygear/netstore/craft.go#L438)에 연결합니다. [막대기 제작부터 처리 결과 수신과 재접속까지](../../content/skygear/netstore/craft_test.go#L72) 검증합니다.

## 연구를 완주 조건으로 쓰기

[발전과제 트리](../../content/skygear/advancement/advancement.go#L89)는 플레이어에게 다음 목표를 안내하고 [장별 배치](../../content/skygear/advancement/layout.go#L102)가 연결선을 그릴 자리를 정합니다. 실제 비용과 선행 조건은 [연구 표](../../content/skygear/catalog/research.go#L188)에 있습니다. [`WithEssenceCosts`](../../content/skygear/progress/essence.go#L60)가 정수 비용과 필요한 선행 연구를 더하므로 기본 표만 읽으면 총비용이 누락됩니다.

공장·사냥꾼·재배자 프로젝트에서는 재료 납품 자체가 목표입니다. 세 연구가 모이면 드래곤 알 연구가 열립니다. 연구 완료로 열린 [조합법](../../content/skygear/catalog/recipes.go#L160)으로 만든 알을 놓으면 [블록 설치 이벤트](../../content/skygear/progress/subscribe.go#L52)가 [`CompleteDragon`](../../content/skygear/progress/project.go#L25)을 부릅니다. 이미 달성한 섬은 축하 연출을 반복하지 않습니다. [완주 테스트](../../content/skygear/project_test.go#L17)와 [실제 납품표](../play.md#드래곤-알을-놓기까지)를 대조하세요.

## 기능별 코드 표

[기능 등록부](../../content/skygear/features.go)를 읽을 때 각 항목에서 열어 볼 첫 파일입니다. 기능 이름은 등록부의 변수나 패키지를 따릅니다.

| 기능 | 맡은 일과 구체적인 예 | 확인할 곳 |
| --- | --- | --- |
| `core.KernelFeature` | [기능 설치와 검사](../../content/skygear/core/feature.go#L58), [취소할 수 있는 이벤트](../../content/skygear/core/hook.go#L269) | [구독자 실행 순서와 취소](../../content/skygear/core/hook_test.go) |
| `achievement` | [이동·블록 이벤트를 계정 카운터에 반영](../../content/skygear/achievement/subscribe.go) | [카운터와 지급 조건](../../content/skygear/achievement/counter_test.go) |
| `progress` | [연구 완료](../../content/skygear/progress/research.go#L180)와 [발전과제 일괄 처리](../../content/skygear/progress/advancement.go#L157) | [정수 비용 검사](../../content/skygear/researchessence_test.go) |
| `island` | [압축 조약돌 결제 계획](../../content/skygear/sgitem/compact.go)과 [지불](../../content/skygear/island/pay.go) | [잔돈과 섬 구매](../../content/skygear/island/compact_test.go) |
| `climate` | [날씨와 성장 시계](../../content/skygear/climate/climate.go#L56), 눈이 올 때 기계 작업 추가 | [비·눈·해와 바이옴 복원](../../content/skygear/climate/fairyspell_test.go) |
| `locator` | [섬 안의 플레이어 위치 전송](../../content/skygear/locator/locator.go#L39) | [게임 규칙과 HUD](interaction.md#언어와-아이템-표시) |
| `intro` | [첫 입장 카메라와 입력 잠금](../../content/skygear/intro/intro.go) | [시작점과 눈높이](../../content/skygear/intro/intro_test.go) |
| `network` | [에너지·아이템·액체 전송 주기](../../content/skygear/network/subscribe.go) | [망 분할과 저장](README.md#도관과-저장망) |
| `tinker` | [재료와 개조](../../content/skygear/tinker/tinker.go), [자동 도구 선택](../../content/skygear/tinker/autotool.go#L79), [광맥 채굴](../../content/skygear/tinker/vein.go#L82) | [도구 상태 보존](../../content/skygear/tinker/tinker_test.go) · [허기 한도](../../content/skygear/tinker/hammer_test.go#L183) |
| `autofill` | [다 쓴 아이템을 손에 보충](../../content/skygear/autofill/refill.go#L61) | [보충 조건](../../content/skygear/wand_test.go#L45) |
| `machine` | [기계별 실행](../../content/skygear/machine/machine.go#L1902), [합금 비율](../../content/skygear/machinerecipe/alloy.go), [물과 용암](../../content/skygear/machine/fluidmachine.go) | [기계 테스트](../../content/skygear/machine/machine_test.go) |
| `conduit` | [면별 설정](../../content/skygear/conduit/conduitform.go#L101)과 [연결 갱신](../../content/skygear/conduit/events.go) | [재접속 뒤 레이어](../../content/skygear/conduitload_test.go) |
| `storage` | [서랍 앞면과 수량 표시](../../content/skygear/storage/drawer.go#L652) | [표시 방향과 조작](../../content/skygear/storage/drawer_test.go#L251) |
| `farm` | [저장된 작물의 다음 성장 시각을 큐로 복원](../../content/skygear/farm/crops.go#L178), [수확과 다시 심기](../../content/skygear/farm/harvester.go#L51), [마법 식물](../../content/skygear/farm/magic.go) | [성장](../../content/skygear/farm/crops_test.go) · [검사 간격](../../content/skygear/farm/loops_test.go) · [수확](../../content/skygear/farm/harvester_test.go) |
| `fairy` | [선물 추첨](../../content/skygear/fairy/fairy.go#L260)과 [시간을 앞당기는 아이템](../../content/skygear/fairy/fairytime.go) | [밤마다 방문](../../content/skygear/fairy/fairy_test.go#L95) · [작물 성장](../../content/skygear/fairy/fairytime_test.go) |
| `dimension` | [독립적인 사냥 기능 등록](../../content/skygear/dimension/feature.go) | [다른 화면과의 점유 검사](../../content/skygear/dimension/takeover_test.go) |
| `handwork` | [막대기로 땅을 두드릴 때의 중복 입력과 돌멩이 추첨](../../content/skygear/handwork/handwork.go#L65) | [초반 자원 드롭](../../content/skygear/handwork/handwork_test.go) |
| `expand` | [가상 청크로 확장 지도 그리기](../../content/skygear/expand/expandmap.go#L65) | [지도 합성](interaction.md#섬-확장-지도) |
| `copier` | [설정을 아이템에 기록](../../content/skygear/copier/copier.go#L74)하고 [대상 블록에 적용](../../content/skygear/copier/copier.go#L216) | [도관 한 면·묶음·자동 제작기·서랍](../../content/skygear/copier/copier_test.go) |
| `wand` | [한 면의 설치 계획](../../content/skygear/wand/build.go#L285)과 [되돌리기](../../content/skygear/wand/use.go#L109) | [미리보기와 겹침 처리](interaction.md#설치와-파괴-미리보기) |
| `netstore` | [디스크 연결](../../content/skygear/netstore/network.go#L218)과 [제작 요청](../../content/skygear/netstore/craft.go#L338) | [망 구성 통합 검사](../../content/skygear/netstore/integration_test.go) |
| `elevator` | [점프와 웅크리기](../../content/skygear/elevator/subscribe.go)에서 [같은 색 목적지와 머리 위 공간 확인](../../content/skygear/elevator/elevator.go#L127) | [이동 검사](../../content/skygear/elevator/elevator_test.go) |
| `look` | [시선 추적과 정보 조합](../../content/skygear/look/look.go) | [WAILA와 HUD](README.md#waila와-hud) |
| `screens` | [퀘스트 책](../../content/skygear/screens/advancementui.go#L97), [연구](../../content/skygear/screens/research.go), [도감](../../content/skygear/codex/codex.go) | [단계별 안내 문구](../../content/skygear/screens/advancementsteps_test.go) |
| `itemsFeature` | [아이템 이름을 번역 키로 전환](../../content/skygear/naming/entry.go#L19)하고 [물에 조준할 수 있는 나무 양동이](../../content/skygear/sgitem/woodenbucket.go#L97) 정의 | [액체 조준 검사](../../content/skygear/sgitem/woodenbucket_test.go) |

### 기능을 하나 추가한다면

[설치 순서와 의존 관계](../../content/skygear/layers_test.go)부터 확인하세요. 구독자가 같은 우선순위 안에서 실행되는 순서에 의존하지 않도록 합니다. 취소된 이벤트까지 받아야 하는 동작에는 [`HandleCancelled`](../../content/skygear/core/hook.go#L73)를 명시합니다. [블록 모델과 재질](../../content/skygear/blockmodel/models.go)은 [서버가 전달하는 블록 항목](../../common/clientdef/blocks.go)과 [팩의 상태 검사](../../content/skygear/pack_test.go#L239)를 대조합니다.

상태는 수명에 맞춰 선택합니다. 월드가 열려 있는 동안의 망은 [`NewPart`](../../content/skygear/core/part.go#L48), 나가면 지울 사용자별 선택은 [`NewPlayers`](../../content/skygear/core/part.go#L74), 다시 들어와도 유지할 값은 [`NewSaved`](../../content/skygear/core/saved.go#L34)를 씁니다. [저장과 재로드 테스트](../../content/skygear/core/saved_test.go)로 확인하세요.

한 기능만 시험할 때는 [`coretest.Setup`](../../content/skygear/core/coretest/coretest.go#L44)으로 필요한 기능을 설치하고 [`machinetest.Place`](../../content/skygear/machine/machinetest/machinetest.go#L20)로 기계를 놓습니다. 여러 기능이 만나는 동작은 완성된 게임의 테스트로 확인합니다.

```sh
go test ./content/skygear/core ./content/skygear/machine ./content/skygear/farm ./content/skygear/climate ./content/skygear/tinker
go test ./common/itemio ./common/storagenet ./content/skygear/storage ./content/skygear/netstore
go test ./content/skygear -run 'TestHandsFreeLine|TestProjectsLeadToTheDragonEgg|TestLayers|TestFeatureNames'
```

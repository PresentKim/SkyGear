# 계정 하나로 여러 섬을 오갈 때

[구현 안내](README.md) · [서버 접속과 성능](runtime.md) · [플랫폼 설계](../design/01-platform.md) · [백업과 복원](backup.md)

친구의 섬에서는 가방이 바뀌고, 내 섬으로 돌아오면 원래 인벤토리가 돌아옵니다. 반면 계정의 칭호와 설정은 섬을 바꿔도 따라옵니다. [위키의 서버별 구현 비교](https://wiki.mcbe.dev/server/implementation-matrix/)를 배경으로, 아래에서는 스카이기어가 어떤 데이터에 누구의 ID를 붙이는지 살펴봅니다.

## 무엇을 어디에 저장할까

| 범위 | 사례 | 읽고 쓰는 곳 |
| --- | --- | --- |
| 계정 | 친구 관계, 칭호, 업적 횟수, 개인 설정 | [관계와 차단](../../platform/db/friend.go) · [업적 지급](../../platform/account/account.go#L162) · [설정](../../platform/account/settings.go#L69) |
| 세이브와 계정의 조합 | 위치, 체력, 허기, 경험치, 효과와 인벤토리 | [상태 캡처](../../common/playerstate/state.go#L59) → [직렬화](../../common/playerstate/state.go#L164) → [DB의 PlayerState](../../platform/db/save.go#L202) |
| 세이브 | 시계, 소유 청크, 연구, 분실물, 디스크와 제작 작업 | [인스턴스 시계](../../platform/instance/clock.go) · [세이브 상태 행](../../platform/db/save.go#L233) · [게임 상태 문서](../../content/skygear/core/saved.go#L116) |
| 월드 | 블록, 블록 엔티티, 지형 | [월드 열기](../../platform/instance/manager.go#L550) · [월드 저장소](../../third_party/dragonfly/server/world/mcdb/db.go) · [폴더 백업](../../common/backup/backup.go#L43) |

예를 들어 **막대기 연구**는 같은 섬의 모든 플레이어에게 레시피를 열지만 **기계를 설치한 횟수**는 계정에 쌓입니다. [게임의 카운터 목록](../../content/skygear/achievement/catalog.go)과 [집계 호출](../../content/skygear/achievement/counter.go), [플랫폼의 단계별 지급과 저장](../../platform/account/counter.go#L76)을 구분하세요. [계정 테스트](../../platform/account/account_test.go)에는 칭호 표시와 접속을 마칠 때까지 남아 있는 횟수 저장이 포함됩니다.

## 참여 권한과 입장 순서

1. **코드를 입력하면** [`codeSave`](../../platform/invite.go#L139)가 발급 당시 인스턴스와 지금 활성화된 인스턴스를 대조합니다. 같은 세이브라도 주인이 나갔다가 다시 들어오면 예전 코드는 효력이 없습니다. [발급과 호스트 퇴장 테스트](../../platform/invite_test.go)를 보세요.
2. **친구를 초대하면** [DB 초대](../../platform/db/invite.go)와 [친한 친구 지정](../../platform/db/friend.go#L183)이 각각 다른 경로로 참여 기회를 줍니다. [`join`](../../platform/invite.go#L165)은 차단과 정원을 검사하고 참여자를 추가합니다. 섬이 닫혀 있으면 참여 목록에서 기다릴 수 있습니다. [친구 차단 시 초대 정리](../../platform/db/invite_test.go#L79)도 확인하세요.
3. **섬을 열 때** [`Manager.Enter`](../../platform/instance/manager.go#L209)는 참여 자격과 중복 입장을 검사합니다. 열린 섬에는 바로 합류하고, 닫힌 섬은 활성화 권한과 동시 실행 한도를 확인합니다. [비동기 활성화](../../platform/instance/manager.go#L249)가 끝났을 때 호스트가 이미 떠난 경우도 처리합니다.
4. **월드를 바꿀 때** [`join`](../../platform/instance/manager.go#L272)이 로비에서 플레이어 핸들을 빼고 목적지 월드의 트랜잭션에서 추가합니다. 처음 온 사람은 초기화하고 재방문자는 상태를 적용합니다. [안전한 자리 찾기](../../platform/instance/spot.go#L23)와 [클라이언트가 지형을 받을 때까지 대기](../../platform/instance/place.go#L65)가 이어집니다.
5. **나갈 때** [`leave`](../../platform/instance/manager.go#L362)는 원래 월드에서 상자 창을 닫고 게임의 퇴장 처리와 상태 저장을 마칩니다. [인스턴스 종료](../../platform/instance/instance.go#L268)는 남아 있는 플레이어를 로비로 보냅니다.

다른 게임을 올리려면 [`Game`과 `Session`](../../platform/instance/game.go)의 경계부터 보세요. [세이브별 복원](../../platform/instance/manager_test.go#L126), [활성화 중 재입장과 호스트 이탈](../../platform/instance/manager_test.go#L321), [위치 복구](../../platform/instance/spot_test.go)가 월드 이동을 검증합니다. [멤버 보관함](../../platform/invsee.go)은 접속 중인 인벤토리와 저장된 상태를 서로 다른 방식으로 읽습니다.

## 두 종류의 시간

- **섬의 시간** · [분실물 추가](../../content/skygear/island/lost.go#L42)는 같은 아이템을 합치고 마지막 낙하 시점을 갱신합니다. [정리 조건](../../content/skygear/island/lost.go#L64)은 그 뒤 인스턴스의 하루가 지났는지 봅니다. [분실물 테스트](../../content/skygear/island/island_test.go#L101)는 시계를 직접 앞당깁니다.
- **현실 시간** · [기간제 아이템](timed-items.md)은 [스택에 만료 시각](../../common/timed/timed.go#L41)을 기록합니다. 섬이 닫힌 동안에도 기한은 지납니다. [사용 차단](../../platform/instance/handler.go#L214)과 [인벤토리 정리](../../platform/instance/instance.go#L149), [서랍 검사](../../content/skygear/storage/drawer.go#L314)를 함께 봅니다. [만료 시각과 NBT 테스트](../../common/timed/timed_test.go#L52)에서 저장 후에도 기한이 유지되는지 확인합니다.

따라서 기간제 아이템이 보이드로 떨어지면 두 조건 중 먼저 도달한 시점에 회수 자격이 사라집니다. [꺼내기 처리](../../content/skygear/island/lost.go#L256)에서도 항목과 수량을 다시 확인합니다.

## 아이템 한 종류를 디스크에 세는 방법

철 주괴 1개와 64개를 같은 재고로 세고, 이름이나 속성이 다른 스택은 구별해야 합니다. 같은 데이터라도 NBT 복합 태그의 순서가 달라지면 바이트열이 달라질 수 있습니다.

1. [`KeyOf`](../../content/skygear/netstore/keys.go#L19)는 일반 아이템이면 캐시를 먼저 조회합니다. 이름, 설명, 내구도 등 스택 고유 정보가 있으면 [전체 변환](../../content/skygear/netstore/keys.go#L56)을 거칩니다.
2. [`core.EncodeItem`](../../content/skygear/core/items.go)은 수량을 하나로 맞춥니다. [`nbtcanon.Encode`](../../common/nbtcanon/nbtcanon.go#L42)가 일관된 순서로 인코딩한 결과를 키로 사용하고 수량은 따로 셉니다. [키와 비교 가능성](../../content/skygear/netstore/keys_test.go#L28)과 [정규형 검사](../../common/nbtcanon/nbtcanon_test.go)를 확인하세요.
3. ID를 바꾸면 [디스크 키 변환](../../content/skygear/migrate/diskkeys.go#L99)도 같은 형식을 씁니다. 두 키가 하나로 합쳐지면 [수량을 더합니다](../../content/skygear/migrate/diskkeys.go#L56). [합산과 오버플로 테스트](../../content/skygear/migrate/diskkeys_test.go#L56)가 경계 조건을 다룹니다.

## 저장 형식을 바꿀 때

[위키의 월드와 NBT 도구](https://wiki.mcbe.dev/tools/world-and-nbt-tools/)는 저장 형식을 살펴보는 출발점입니다. 아래 변환 순서와 버전 규칙은 이 서버에만 해당합니다.

| 변경 대상 | 구현과 검증 |
| --- | --- |
| SQLite 테이블 구조 | [`migrations`](../../platform/db/db.go#L54) 끝에 단계를 추가합니다. [반복 실행 검사](../../platform/db/db_test.go#L123)로 같은 단계를 다시 적용하지 않는지 확인합니다. |
| 저장한 블록·아이템 ID와 상태 | [패치 목록](../../content/skygear/migrate/patches.go)에 버전 순서로 추가합니다. [시작 단계](../../cmd/skygear/main.go#L92)에서 [`Run`](../../content/skygear/migrate/run.go#L45)이 계정과 세이브의 적용 버전을 확인합니다. 변환 대상 월드는 닫힌 상태에서 백업합니다. |
| 하위 청크와 스택 | [월드 순회](../../content/skygear/migrate/run.go#L202) 중 [하위 청크 팔레트](../../common/nbtrewrite/nbtrewrite.go#L110)와 [스택 NBT](../../common/nbtrewrite/nbtrewrite.go#L41)를 구분해 고칩니다. [여러 레이어 검사](../../common/nbtrewrite/nbtrewrite_test.go#L173)와 [실제 세이브 변환 사례](../../content/skygear/migrate_retired_test.go#L539)를 함께 보세요. |
| 운영 중 저장과 복구 | [자동 저장](../../platform/instance/instance.go#L157)은 월드 안에서 플레이어 상태를 모아 [한 번에 저장](../../platform/db/save.go#L217)합니다. [DB 백업](../../common/backup/backup.go#L133)과 [월드 백업](../../cmd/skygear/main.go#L230)은 시점이 다릅니다. [세이브 복제](../../platform/instance/manager.go#L443)는 [월드 폴더도 검사](../../platform/instance/copy_test.go)합니다. |

[업적과 칭호](achievements.md) · [데이터 패치 절차](migrate.md) · [운영자 명령](admin.md)

```sh
go test ./platform/... ./common/playerstate ./common/timed ./common/backup
go test ./common/nbtcanon ./common/nbtrewrite ./content/skygear/migrate ./content/skygear/netstore
go test ./content/skygear -run 'TestRetired|TestPatchTargetsExist'
```

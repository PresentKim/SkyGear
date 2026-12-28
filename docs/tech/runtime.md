# 접속과 패킷부터 서버 성능까지

[구현 안내](README.md) · [세이브와 계정](saves.md) · [화면과 입력](interaction.md) · [게임 규칙과 자동화](gameplay.md)

친구가 서버에 들어왔는데 메뉴가 열리지 않는다면 어디를 살펴봐야 할까요? 접속을 수락하는 시점, 리소스팩을 받는 시점, 로딩 화면이 닫히는 시점에 서버가 할 수 있는 일이 다릅니다. [서버 시작 코드](../../cmd/skygear/main.go)를 따라가며 확인합니다.

## 접속 순서

위키에서 [프로토콜 기초](https://wiki.mcbe.dev/server/protocol-basics/), [서버의 팩 전송](https://wiki.mcbe.dev/server/resource-pack-delivery/), [Dragonfly 구현](https://wiki.mcbe.dev/server/dragonfly-notes/)을 읽고 아래 순서와 대조하세요.

| 확인 지점 | 스카이기어의 구현 | 문제가 생겼을 때 |
| --- | --- | --- |
| 서버가 알리는 주소 | [NetherNet 리스너](../../third_party/dragonfly/server/listener.go)와 [설정](../../third_party/dragonfly/server/conf.go)이 시그널링 주소와 게임용 UDP 포트를 구분합니다. | [실행 안내](../../README.md#running-a-server)에서 클라이언트에 입력할 포트와 실제로 열어야 하는 포트를 확인합니다. |
| 팩을 준비하는 동안 | [실행 파일에 포함한 팩](../../assets/assets.go)을 [병렬로 읽어](../../cmd/skygear/main.go#L118) 지정한 순서에 넣습니다. 맨 위부터 `skygear`, `sgui`, `inventoryui`, `waila`이고 슬롯 장식은 설정에 따라 더합니다. | [내용에 따른 버전](../../common/resourcepack/pack.go#L109)과 [빌드 캐시 키](../../common/resourcepack/cache.go#L29)를 구분합니다. [캐시 손상 테스트](../../common/resourcepack/cache_test.go#L88)는 손상된 파일에서 다시 빌드하는 경로입니다. |
| 패킷 압축 | [`netcompress.Install`](../../common/netcompress/flate.go#L40)이 표준 Flate ID로 압축기를 등록하고 [서버 설정](../../cmd/skygear/main.go#L154)에도 같은 구현을 넣습니다. 인코딩 수준은 1–9, 범위 밖은 6입니다. | 로그인 직후 연결이 끊기면 [클라이언트 배치 해제 테스트](../../common/netcompress/flate_test.go#L84)를 확인합니다. 이 설정은 팩 파일을 줄이는 [JSON 정리와 캐시](resourcepack.md)와 별개입니다. |
| 연결과 세션 | 시작 전에 [`Wrap`](../../common/sghook/sghook.go#L127)으로 리스너를 감싸고 플레이어가 들어오면 [`Attach`](../../cmd/skygear/main.go#L222)로 세션을 연결합니다. | [접속 단계별 시간](../../common/sghook/jointiming.go)과 [중도 종료·누락 테스트](../../common/sghook/jointiming_test.go)를 함께 봅니다. |
| 로비를 표시할 때 | [`AfterClientReady`](../../common/sghook/ready.go#L73)가 클라이언트 로딩 종료 신호를 기다립니다. 이미 준비된 플레이어는 즉시 진행하고 응답이 늦으면 대기 시간을 제한합니다. | [로비](../../platform/lobby.go)에서 폼과 음악을 시작하는 시점을 확인합니다. 세이브 이동 중 지형을 받은 뒤 몸을 풀 때는 [다른 동기화 경로](../../platform/instance/place.go#L65)를 씁니다. |

### 패킷을 읽거나 바꿀 때

[`OnClientPacket`과 `OnServerPacket`](../../common/sghook/sghook.go#L112)은 방향이 다릅니다. [수신 경로](../../common/sghook/sghook.go#L71)는 훅이 `true`를 반환하면 해당 패킷을 소비하고 다음 패킷을 읽습니다. [송신 경로](../../common/sghook/sghook.go#L61)는 그 패킷을 클라이언트에 보내지 않습니다. 송신 훅 안에서 같은 연결의 `WritePacket`을 다시 호출하면 안 됩니다.

- **입력 폼** · [응답 처리](../../common/formui/formui.go#L60)가 폼을 식별하고 [초대 코드 입력](../../platform/invite.go#L154)이 실제 참여 절차를 맡습니다.
- **창 열기와 닫기** · [엔티티 상자](../../common/chestui/window.go#L139)는 양방향 훅을 함께 등록합니다. [창을 연 채 이동하는 테스트](../../common/chestui/chestui_test.go#L115)에서 이동과 닫기를 구분하는 이유를 볼 수 있습니다.
- **준비 확인** · [`AfterClientSync`](../../common/sghook/sync.go#L46)는 `NetworkStackLatency` 응답을 기다리되 1초가 지나도 진행합니다. 시간 초과로 실행된 콜백은 클라이언트가 화면을 그렸다는 증거가 아닙니다.
- **클라이언트에 줄 정의** · [`core.EditEntries`](../../content/skygear/core/feature.go#L143)가 [아이템](../../common/clientdef/items.go)과 [블록](../../common/clientdef/blocks.go)을 편집합니다. [복셀 모양](../../common/sghook/voxelshapes.go), [채굴 입자](../../common/sghook/mining.go), [조합법 해금](../../common/sghook/recipeunlock.go)도 확인하세요. 패킷별 정리는 [새 패킷](new-packets.md)에 있습니다.

다른 서버에 옮길 때는 [훅과 세션 내부 의존성 검사](../../common/sghook/sghook_test.go#L21)를 먼저 살펴보세요. 플레이어별 가상 청크나 제작 실패 시 슬롯 복구처럼 세션 동작 자체를 바꾸는 예제는 [포크의 변경 목록](../../third_party/README.md)도 필요합니다.

## 무엇이 느린지 구분하기

위키의 [서버 성능과 스레드](https://wiki.mcbe.dev/server/performance/)와 [스카이기어 측정 기록](performance.md)을 함께 읽습니다. 실험에 사용한 공장의 규모와 실행 조건에 따라 측정값이 달라집니다.

| 증상 | 관측과 구현 | 확인할 테스트 |
| --- | --- | --- |
| 특정 섬에서 틱이 밀린다 | [`/sgadmin tps`](admin.md)로 표시하는 [부하 줄](../../common/perf/perf.go#L80)은 [월드별 틱 통계](../../third_party/dragonfly/server/world/tick_stats.go)를 읽습니다. 서버 틱과 [기계 한 대의 생산량](monitor.md)은 측정 대상이 다릅니다. | [부하 표시](../../common/perf/perf_test.go) · [기계 정지와 재료 대기 구분](../../content/skygear/machine/monitor_test.go#L126) |
| 청크가 많으면 작업량이 늘어난다 | [틱 대상 캐시](../../third_party/dragonfly/server/world/tick.go)는 로더와 청크가 바뀔 때 다시 계산합니다. [인스턴스의 상시 로드](../../platform/instance/instance.go#L187)도 대상 범위를 바꿉니다. | [재계산과 일치하는지, 닫힌 청크가 빠지는지](../../third_party/dragonfly/server/world/tick_cache_test.go) |
| 저장할 때 한꺼번에 쓰기가 몰린다 | [증분 저장](../../third_party/dragonfly/server/world/world.go#L1332)은 한 번에 최대 16개 칼럼을 처리합니다. 전체 저장과 월드 종료 때는 남은 변경을 저장합니다. | [증분 저장과 종료 시 저장](../../third_party/dragonfly/server/world/save_test.go#L63) |
| 같은 지형을 반복해서 인코딩한다 | [청크 팔레트 인코딩](../../third_party/dragonfly/server/world/chunk/encoding.go)을 재사용하고 [월드 DB](../../third_party/dragonfly/server/world/mcdb/db.go)는 값이 같은 쓰기를 건너뜁니다. | [저장 결과와 복원](../../third_party/dragonfly/server/world/chunk/palette_cache_test.go) · [변경된 서브청크만 쓰기](../../third_party/dragonfly/server/world/mcdb/skipwrite_test.go#L63) |

## 클라이언트 없이 확인할 수 있는 범위

1. **훅의 입력과 출력** · [`hooktest.Join`](../../common/sghook/hooktest/hooktest.go#L40)이 테스트 연결을 실제 서버 접속 경로에 넣습니다. [가상 연결](../../common/sghook/hooktest/hooktest.go#L147)이 기록한 패킷과 시작 데이터를 [접속 테스트](../../common/sghook/hooktest/hooktest_test.go#L36)에서 꺼냅니다. 네트워크 전송 속도나 화면 출력은 이 테스트로 판단할 수 없습니다.
2. **플레이어에게 전달되는 내용** · [`TestWire`](../../content/skygear/wire/wire_test.go#L65)는 블록, 아이템, 레시피, 창작 목록을 각각 비교합니다. [값의 정규화](../../common/sghook/hooktest/canon.go)와 [기대 결과 비교](../../common/sghook/hooktest/golden.go)를 거쳐 어떤 항목이 바뀌었는지 좁힙니다.
3. **서버가 내린 결정** · [구독 순서](../../content/skygear/pin_order_test.go), [블록을 바라볼 때의 출력](../../content/skygear/pin_look_test.go), [실제 기대 문자열](../../content/skygear/testdata/pin/look.golden)은 별도로 검사합니다. 출력이 맞아도 글자 잘림, 입력 초점, 패널 겹침은 클라이언트에서 확인하세요.

저장소 루트에서 실행합니다. Dragonfly는 별도 Go 모듈입니다.

```sh
go test ./common/netcompress ./common/resourcepack ./common/sghook ./common/sghook/hooktest ./common/perf
go test ./content/skygear/wire -run TestWire
go test ./content/skygear -run TestPin
go -C third_party/dragonfly test ./server/session ./server/world ./server/world/chunk ./server/world/mcdb
```

[Dragonfly 확장 원칙](dragonfly.md) · [접속 데이터 변경 시 검토 절차](../../CONTRIBUTING.md)

# 성능: Dragonfly 스레딩과 섬 공장 부하

운영자 부하 표시는 [admin.md](admin.md)에 있다(`/sgadmin tps` 로 켜는 HUD 왼쪽 위 TPS·틱). 부하 시험 명령은 `/sgdebug factory <개수>`.

## Dragonfly(v0.11, 패치본)의 스레딩

경로는 `third_party/dragonfly/server/` 기준이다.

- **월드 하나 = 논리 고루틴 하나.** 월드 상태는 `handleTransactions`(world/world.go) 한 고루틴이 큐(`queue`, 버퍼 128)에서 트랜잭션을 하나씩 실행할 때만 바뀐다. `w.Do`/`w.Exec`, 패킷 처리, 틱 모두 이 큐에 들어간다.
  - 틱도 트랜잭션이다: `tickLoop` 가 50ms 티커마다 `<-w.exec(t.tick)` 을 부른다(world/tick.go). 틱이 50ms 를 넘기면 놓친 틱은 건너뛰고(따라잡지 않음) TPS 가 떨어진다.
  - 한 틱: 엔티티 틱(보는 사람이 있는 청크), 예약 틱, 무작위 틱, **틱 범위 안 모든 청크의 블록 엔티티 `Tick` 을 매 틱**(world/tick.go `tickBlocksRandomly`), 이웃 갱신, 레드스톤.
  - 틱 범위: 뷰어(플레이어·로더)마다 `tickRange` 청크 반경(world/world.go). 이 서버는 인스턴스마다 `SetTickRange(LoadRadius)`(기본 4청크, platform/instance/instance.go)를 쓰고, 섬 중심 `NopViewer` 로더와 산 청크마다 1청크 로더(`KeepLoaded`)가 뷰어로 쳐서 **섬은 사람이 없어도 계속 돈다**. 산 청크마다 로더가 있으니 섬 전체(최대 반경 12청크)가 틱 범위다.
- **청크 읽기·생성**은 청크 작업자 고루틴(기본 1개, `ChunkLoadWorkers`, world/chunk_request.go)이 하고, 결과 반영·조명은 월드 고루틴이 한다. **저장은 월드 고루틴에서 동기로 한다**(LevelDB 쓰기, world/world.go `save`).
- **접속**: 세션마다 고루틴 3개(쓰기, 패킷 읽기, 20Hz 백그라운드). 패킷 처리는 결국 그 플레이어가 있는 **월드 트랜잭션 안**에서 한다(session/session.go `handlePackets`). 보내는 패킷은 채널(256)로 넘기고 gophertunnel 이 50ms 마다 묶어 보낸다.
- **월드끼리는 병렬**: 월드마다 큐·고루틴이 따로라 Go 스케줄러가 여러 코어에 나눈다. GOMAXPROCS 를 따로 정하지 않아 모든 코어를 쓴다. 블록 레지스트리 잠금은 등록 때만 잡는다.
- **이 서버**: 로비 1 + 활성 세이브마다 월드 1(`MaxActive` 까지). 인스턴스마다 `run()` 고루틴이 0.2초(`Session.Fast`: WAILA 같은 게이지)·1초(시계, 기간제, `Session.Second`, 자동 저장) 작업을 월드 큐에 넣는다.

### 정리
- **섬 하나의 모든 일은 CPU 코어 하나**에서 돈다. 섬이 여러 개면 코어가 여러 개 쓰인다.
- 한 섬의 비용은 대체로 **틱 범위 안 블록 엔티티 수 × 20회/초**(기계·서랍·호퍼·상자 등)와 그 섬 플레이어의 패킷·청크 전송이다.
- 스카이기어 `Game.sessionOf` 는 `sync.Map` 으로 월드의 세션을 찾으므로 기계·서랍의 `Tick` 마다 불려도 섬끼리 잠금을 다투지 않는다.
- 틱 시간(`World.TickStats`, world/tick_stats.go)은 큐 대기 + 틱 실행 시간이다.

## 부하 시험(`/sgdebug factory`)

모듈 하나(19×11 블록 바닥):
- 채굴 줄: 자동 자원 채굴기(조약돌 기반), 분쇄기 → 호퍼 → 서랍
- 체 줄: 자갈 한 상자 → 호퍼 → 자동 체 → 옆·아래 상자
- 9×9 농장: 경작지·물, 작물 76개(무작위 단계), 가운데 자동 농작물 수확기, 위 상자

모듈당 기계 5(표의 값은 이 구성으로 쟀다), 서랍 1, 호퍼 2, 상자 4, 작물 76(블록 엔티티 약 13개). 그리드는 운영자를 가운데에 두고 짓고, 운영자 틱 범위(±64블록) 밖에 걸친 모듈 수를 알려 준다(범위 밖은 섬 로더 범위가 아니면 멈춰 있다).

측정(개발 컨테이너 4코어, 플레이어 1명이 가운데, 짓고 30~35초 뒤 사이드바):

| 모듈 | 틱 범위 안 모듈 | 기계 | 블록 엔티티(약) | 평균 틱 | 최대 틱 | TPS |
|---|---|---|---|---|---|---|
| 0(빈 섬) | - | - | - | 0.8ms | 1.4ms | 20 |
| 4 | 4 | 20 | 50 | 1.4ms | 2.1ms | 20.0 |
| 25 | 25 | 125 | 330 | 4.2ms | 8.4ms | 19.6 |
| 50 | 37 | 250 | 650 | 7.2ms | 13.7ms | 18.8 |
| 64 | 48 | 320 | 830 | 7.1ms | 13.0ms | 18.4 |

- 틱 범위 안 모듈 하나당 평균 틱은 약 **0.13~0.17ms** 다. 틱 예산 50ms 를 다 쓰기 전(평균 25ms, 절반 여유)이면 이 모듈 기준 **섬 하나에 150개 안팎**(기계 750, 블록 엔티티 2,000)이 한계로 보인다.
- 다만 50개부터 평균 틱이 낮아도 TPS 가 18 대로 내려갔다: 틱 사이에 다른 트랜잭션(0.2초 WAILA, 청크 전송, 자동 저장)과 봇·서버가 같은 4코어를 나눠 쓰는 흔들림이 섞인 것으로 보인다.

- 짓는 순간(블록 수만 개 + 청크 로드)은 틱 최대값이 크게 튄다. 실제 플레이에서는 조금씩 지어서 이런 튐은 없다.
- 실서버 측정: `/sgdebug factory 100` 을 지어도 TPS 20.0, 틱 5.1ms(최대 9.7ms)로 괜찮았다. 더 빽빽한 시험은 `/sgdebug dense <개수>`(2×1 칸 셀, 채굴기·분쇄기·호퍼·서랍)로 한다.
- 실서버 측정: `/sgdebug dense 1000`(채굴기 1000, 분쇄기 1000, 호퍼 1000, 서랍 1000, 블록 엔티티 약 5000)에서 TPS 20, 틱 평균 6ms·최대 9ms. 틱 예산 50ms 의 12~18% 로 서버는 여유가 크다. 대신 **클라이언트에 렉**이 걸린다: 서랍 표시 엔티티 1000개와 커스텀 블록 모델 수천 개를 그리는 렌더링 부담으로 보인다. 섬 크기 한도에는 서버보다 클라이언트 쪽이 먼저 닿는다.

### "틱" 읽는 법
- 월드는 1초에 20번(50ms 마다) 한 틱씩 세계를 진행한다. **틱 값 = 한 틱을 처리하는 데 걸린 시간**(틱 예정 시각부터 끝날 때까지, 최근 5초 평균과 최대).
- 50ms 가 예산이다. 틱이 50ms 를 넘으면 다음 틱이 밀리고 놓친 틱은 건너뛰어 TPS 가 20 아래로 떨어진다.
- 부하율 ≈ 틱 ÷ 50ms. 6ms 는 약 12%, 9ms 는 약 18%. 이 월드 고루틴이 1초 중 그만큼만 일하고 나머지는 쉰다(그 섬은 CPU 코어 하나에서만 도니, 코어 하나의 12~18%).
- 대략: 25ms(50%) 아래는 여유, 25~40ms 는 다른 일(저장·청크 전송)이 겹치면 가끔 튀고, 40ms 를 넘으면 TPS 하락이 보이기 시작한다.

## perf/dev 측정 (2026-11)

벤치마크(`go test -bench`, `-benchtime 2s`). 이전은 따로 적지 않으면 첫 측정(wave-0)의 값이다.

| 항목 | 이전 | 이후 |
|---|---|---|
| BlockEntityTick (블록 엔티티 5000) | 6.92ms, 4670 allocs | 3.29ms, 161 allocs |
| TickLoadersRange (로더 450, 청크 600) | 6.30ms, 5040 allocs | 3.22ms, 52 allocs |
| DiskEncode (서브청크 24) | 116µs, 266 allocs | 27µs, 122 allocs |
| SaveColumn, 안 바뀐 칼럼 다시 저장 (100칼럼) | 11.8ms, 11.7MB | 4.9ms, 3.5MB |
| SubChunkEntry (뷰어 2) | 4249ns, 8 allocs | 7ns, 0 allocs |
| SendRecipes (레시피 4) | 6173ns, 41 allocs | 1859ns, 6 allocs |
| MarshalSaved (작물 2000) | 2.23ms, 38 allocs | 0.41ms, 5 allocs |
| MachineTick | 6645ns, 14 allocs | 3791ns, 8 allocs |
| MachineTickStuck | 5717ns, 15 allocs | 3055ns, 5 allocs |
| BundleTick (묶음 100) | 58.7µs, 130 allocs (강제 갱신) | 30.7µs, 107 allocs |
| ControllerPeek (서랍 50) | 58.5µs, 34 allocs (캐시 끔) | 10.9µs, 6 allocs |
| 팩 빌드, 팩 하나 | 9.9ms | 1.5ms (캐시 적중) |

Flate 압축 수준 (128KB): 1단계 1.17ms 16952B, 3단계 1.82ms 15553B, 6단계 5.50ms 13903B. 기본값은 3단계(`Network.CompressionLevel = 3`).

더한 설정(`platform.toml`): `Debug.Pprof`, `Runtime.MemoryLimitMB`, `Runtime.GCPercent`, `Instance.StateFlushSeconds`(기본 10), `Network.CompressionLevel`(기본 3), `ResourcePack.Encrypt`(기본 끔). 빌드한 리소스팩은 `data/packcache` 에 캐시한다.

프로파일: `platform.toml` 에 `[Debug]` `Pprof = "127.0.0.1:6060"` 을 적고 서버를 띄운 뒤
`go tool pprof http://127.0.0.1:6060/debug/pprof/profile?seconds=30`(CPU), `.../debug/pprof/heap`(메모리)을 연다.

## 도관 망 그래프화 (2026-11)

도관 망을 틱 대신 블록 변경 이벤트로 고친다(`common/netgraph`, [conduits.md](conduits.md)). 기준선과 측정 방법은 `docs/plans/2026-11-08-netgraph-baseline.md`.

| 항목 | 이전 | 이후 |
|---|---|---|
| ConduitTick (도관 1,024) | 258,522ns, 1,054 allocs | 155,469ns, 1,029 allocs |
| 변화 없는 2분 동안 전체 재스캔 | 51번 | 0번 |
| 기계 작동 표시 변경 16번의 재스캔 | 29번 | 0번 |
| OneChange 지난 도관 (망 16개 중 하나) | 1,024 | 3.4 (검증 평균; 끝 도관 부수기·놓기는 0) |
| GridStep 에너지 cached | 74,833ns | 5,249ns (목표 30µs 달성) |
| GridStep 에너지 부수기+놓기 1번 + Step | 1,215,580ns (전체 재스캔) | 77,975ns |

재지 않은 것: 증분 저장 중 멈춤, 모든 팩을 켠 시작 시간, 클라이언트 FPS.

알려진 한계:
- 수정된 칼럼이 `16 × SaveInterval` 개를 넘으면 일부 저장이 한 주기를 넘겨 늦어진다(`Close` 는 전부 저장).
- 블록 엔티티는 아직 서브청크 요청마다 인코딩한다.
- `setBlock` 의 뷰어 목록 복사(`slices.Clone(c.viewers)`)는 뷰어 콜백이 `addViewer` 로 다시 들어오지 않는다고 확인되기 전에는 그대로 둔다.

## 위키 근거 조정 (2026-12)

mcbe-dev wiki 의 서버 성능 문서(블록 틱에서 대상 고르기가 틱 시간의 36%, 할 일이 없는 블록 엔티티는 `Tick` 을 두지 않는다)와 프로토콜 기초 문서(블록 엔티티 NBT 는 블롭 캐시 밖)를 따라 고쳤다.

| 항목 | 이전 | 이후 |
|---|---|---|
| ConduitTick (도관 1,024) | 59,685ns | 11,625ns |
| ConduitTick (도관 100) | 7,402ns | 2,618ns |

- 블록 틱이 `Tick` 이 없는 블록 엔티티(도관 묶음, 상자)를 모으지 않는다(`world/tick.go`).
- `SetBlockEntity` 가 서브청크 캐시를 버리지 않는다(`world.go`, `session/subchunk_cache_test.go`). 블록 엔티티는 캐시 밖에서 따로 인코딩되기 때문이다.
- 아이템 흡수기는 범위 안의 아이템 엔티티만 연다(`Tx.EntitiesWithinOfType`).

## 접속 시간 기록 (join timing)

플레이어가 접속해 클라이언트 로딩 화면이 닫히면 INFO 줄 하나를 남긴다: `msg="join timing" player=… total_ms=… connect_to_packs_ms=… to_start_game_ms=… client_load_ms=…`(`common/sghook/jointiming.go`). 표시는 Login 처리(`Allower`) → 리소스팩 완료(`Accept`) → StartGame 보냄(`StartGameContext` 시작) → 클라이언트의 SetLocalPlayerAsInitialised(`StartGameContext` 반환) 네 곳이고, `client_load_ms`(StartGame 보낸 뒤 로딩이 끝날 때까지)가 블록 상태·퍼뮤테이션 수에 따라 커지는 값이다. 팩 내려받기 단계는 gophertunnel 안에서 처리돼 따로 보이지 않아 `packs_ms` 는 없고 `connect_to_packs_ms` 에 로그인부터 팩 완료까지가 합쳐진다. 비교하려면 같은 클라이언트·같은 기기로 여러 번 접속해(캐시 영향을 줄이려면 매번 두 번째 접속 값을 쓰거나 클라이언트 팩 캐시를 비운다) 잰 `client_load_ms` 를 견준다. 시작할 때 `custom blocks` 줄이 등록된 커스텀 블록·상태·퍼뮤테이션 수를 한 번 남긴다. 연결이 로딩 전에 끊기면 줄을 남기지 않는다.

도관을 블록으로 그리는 쪽의 비용을 잰 값이다. 도관을 엔티티로 그릴 때 `client_load_ms` 4,005, 블록 2개(블록마다 상태 37,249개, 합 74,498)로 그릴 때 9,019(+5.0초). 채운 칸 12,083개에서 FPS 는 엔티티 7~20, 블록 184(1% low 60).

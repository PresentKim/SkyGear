# 사운드와 BGM

커스텀 사운드를 더하거나 음량을 맞출 때 이 문서를 따른다. 소리 파일과 정의는 `assets/resourcepack/skygear/sounds/`에 있다. 한 플레이어에게만 들리는 효과음은 `sghook.PlayLocalSound`로, BGM은 `sghook.PlayMusic`으로 재생한다.

## BGM 재생

BGM은 `PlaySound`가 아니라 애드온의 `playMusic`과 같은 `LevelEventGeneric` 패킷으로 보낸다. 클라이언트의 음악 관리자가 음악 채널로 재생하고, 나오던 음악은 새 곡으로 바뀐다.

| 함수 | 이벤트 ID | 필드 |
|---|---|---|
| `sghook.PlayMusic` | 1901 | `fadeSeconds`(float), `repeatMode`(byte, 반복은 1), `trackName`(string), `volume`(float) |
| `sghook.StopMusic` | 1902 | `fadeSeconds`(float) |

- 데이터는 네트워크 NBT에서 맨 앞의 컴파운드 태그와 빈 이름(2바이트)을 뺀 것이다. 끝의 `00`은 남긴다. `common/sghook/music_test.go`가 클라이언트 1.26.71의 `playMusic`에서 기록한 바이트와 비교한다.
- 이렇게 튼 곡은 `StopSound`로 꺼지지 않는다. `StopMusic`으로 끈다.
- 플레이어가 스폰한 뒤에 보낸다. 로비에서는 `sghook.AfterClientReady`를 기다린다.

## 볼륨 슬라이더

`PlaySound` 패킷에는 채널이 없다. `sound_definitions.json`의 `category`가 어느 슬라이더를 따를지 정한다.

| 슬라이더 | `category` |
|---|---|
| 음악 | `non_positional_music` (`"is3D": false`도 적는다) |
| 환경, 블록, 날씨 | `ambient`, `block`, `weather` |
| 적대적인 몹, 우호적인 몹, 플레이어 | `hostile`, `neutral`, `player` |
| 음악 블록 | `record` |
| 음향 효과 | `ui`, 빈 값, 목록에 없는 값 |

`PlaySound`로 트는 소리에 `music`을 쓰지 않는다. 클라이언트가 음향 효과 볼륨으로 재생해서, 음악을 0으로 꺼 둔 사람에게도 들린다. `music`의 동작은 게임에서 확인했고 나머지는 Windows 클라이언트 1.26.70을 분석한 결과다.

## BGM 음량

BGM은 `volume`을 반영한 음량을 **-30 LUFS**에 맞춘다. 원본 파일은 대개 -15~-21 LUFS라서, 그대로 틀면 바닐라 음악에 슬라이더를 맞춰 둔 사람에게 너무 크다.

1. 파일의 음량(`input_i`)을 잰다.

   ```sh
   ffmpeg -hide_banner -nostats -i assets/resourcepack/skygear/sounds/<곡>.ogg \
     -af loudnorm=print_format=json -f null - 2>&1 | grep '"input_i"'
   ```

2. `volume = 10^((-30 - input_i) / 20)`을 소수 둘째 자리까지 구한다.
3. 정의의 `sounds` 항목에 `volume`으로 적는다. ogg는 다시 인코딩하지 않고, `PlayMusic`이 보내는 `volume`은 1로 둔다.
4. 게임에서 바닐라 음악과 번갈아 듣고 확인한다.

| 곡 | `input_i` | `volume` |
|---|---|---|
| `cloudmill` | -15.18 | 0.18 |
| `sailwind_morning` | -20.11 | 0.32 |
| `sky_conveyor` | -20.22 | 0.32 |
| `gear_garden` | -20.26 | 0.33 |
| `iron_horde` | -20.18 | 0.32 |
| `lantern_tree` | -21.29 | 0.37 |

기준을 바꾸면 모든 곡의 `volume`을 함께 다시 구한다. -30은 두 무리로 갈리는 바닐라 음악의 가운데쯤이다. 아래는 1.26.71의 파일을 재고 정의의 `volume`을 반영한 중앙값이다.

| 바닐라 음악 | 음량(LUFS) |
|---|---|
| 옛 오버월드 곡(calm, hal, piano, nuance) | -40.8 |
| 크리에이티브 | -37.9 |
| `music.game`의 나머지 곡 | -22.3 |
| 오버월드 전체 | -24.7 |

효과음에는 이 기준을 쓰지 않는다.

## BGM 추가하기

```json
"skygear.<곡>": {
  "category": "non_positional_music",
  "sounds": [
    { "name": "sounds/<곡>", "volume": 0.18, "stream": true, "is3D": false }
  ]
}
```

- 처음과 끝이 이어지는 ogg를 쓴다. 무손실 원본에서 Vorbis 품질 3(`-c:a libvorbis -q:a 3`)으로 압축한다. 반복은 클라이언트가 한다(`repeatMode`).
- 세이브 안의 곡은 `content/skygear/bgm`의 `bgm.Set`으로 바꾼다. 섬 음악은 `bgm.Islands`에 이름을 더하면 날마다 바뀌는 셔플 목록에 들어간다(목록이 바뀌면 기존 세이브의 순서도 바뀐다). 로비 곡은 `platform/lobby.go`에 있다.

## 바닐라 음악 끄기

- 로비 음악을 틀기 직전에 `sghook.StopAllSounds`로 모든 소리를 멈춘다. 접속 전부터 나오던 메인 메뉴 음악을 끊으려는 것이다.
- `sound_definitions.json`에서 바닐라 음악 이벤트(`music.*`) 45개의 `sounds`를 비워, 플레이 중에 바닐라 음악이 새로 시작되지 않게 한다. 게임 버전을 올릴 때 바닐라 정의에 새 `music.*`가 있으면 더한다.

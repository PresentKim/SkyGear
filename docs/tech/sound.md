# 사운드와 BGM

[기술 안내](README.md#짧은-루프-bgm) · [위키의 사운드 실험](https://wiki.mcbe.dev/rendering/sounds/) · [사운드 정의](../../assets/resourcepack/skygear/sounds/sound_definitions.json) · [로컬 청취 도구](../../tools/bgm/index.html)

## 리소스팩에 들어 있는 여섯 곡

접속할 때는 아래 Ogg Vorbis 파일을 포함한 팩을 받는다. 플레이 중에는 [서버가 고른 곡](../../content/skygear/bgm/music.go#L37)의 이름과 반복 설정을 보내고 클라이언트가 파일을 반복 재생한다. 섬에서는 네 곡을 한 번씩 섞어 하루에 한 곡씩 튼다. 네 번째 날과 그다음 날에도 같은 곡이 연달아 나오지 않게 순서를 조정한다.

| 파일 | 장면 | 길이 | 샘플 레이트와 채널 | 파일 크기(바이트) |
| --- | --- | ---: | --- | ---: |
| [Lantern Tree](../../assets/resourcepack/skygear/sounds/lantern_tree.ogg) | [로비](../../platform/lobby.go) | 15초 | 48 kHz 스테레오 | 117,115 |
| [Cloudmill](../../assets/resourcepack/skygear/sounds/cloudmill.ogg) | 섬 | 20초 | 44.1 kHz 스테레오 | 238,876 |
| [Sailwind Morning](../../assets/resourcepack/skygear/sounds/sailwind_morning.ogg) | 섬 | 20초 | 48 kHz 스테레오 | 197,639 |
| [Sky Conveyor](../../assets/resourcepack/skygear/sounds/sky_conveyor.ogg) | 섬 | 20초 | 48 kHz 스테레오 | 204,392 |
| [Gear Garden](../../assets/resourcepack/skygear/sounds/gear_garden.ogg) | 섬 | 20초 | 48 kHz 스테레오 | 210,197 |
| [Iron Horde](../../assets/resourcepack/skygear/sounds/iron_horde.ogg) | 사냥 | 22.5초 | 32 kHz 모노 | 157,899 |

여섯 곡을 합치면 **1,126,118바이트**다. 리소스팩을 묶기 전의 파일 크기다. 저장소를 내려받아 [`tools/bgm/index.html`](../../tools/bgm/index.html)을 브라우저로 열면 서버를 실행하지 않고 모두 들어 볼 수 있다. **Hear the join**을 누르면 마지막 2초부터 첫 박자로 넘어간다. 브라우저에서는 게임의 곡별 음량 보정이 적용되지 않으며, 실제 반복 경계는 게임에서도 확인한다.

## Cloudmill 한 곡의 길이와 음질을 따로 비교하기

96 BPM의 4분의 4박자 곡에서 8마디는 `8 × 4 × 60 ÷ 96 = 20초`다. 이 안에 건반과 플루트 선율, 기계처럼 규칙적인 리듬을 담고 마지막 박자가 첫 박자로 돌아오게 편곡한다. [100초 길이의 비교용 편곡](https://github.com/PresentKim/SkyGear/blob/314a0c11cf263fd45b240801d72d2ba5212ec14a/assets/resourcepack/skygear/sounds/cloudmill.ogg)(48 kHz 스테레오 Q3, 1,176,713바이트)과 [20초짜리 배포본](../../assets/resourcepack/skygear/sounds/cloudmill.ogg)을 비교하면 **한 곡의 파일 크기가 79.7% 작아진다**. 길이, 편곡, 샘플 레이트가 함께 달라진 결과다.

인코더 설정의 영향만 보려면 같은 무손실 원본을 쓴다. 아래는 20초짜리 Cloudmill WAV로 비교한 예다. WAV는 직접 준비하고, 배포용 Ogg를 다시 압축하지 않는다.

```sh
ffmpeg -i Cloudmill-20s.wav -ar 44100 -ac 2 -c:a libvorbis -q:a 2 cloudmill-q2.ogg
ffmpeg -i Cloudmill-20s.wav -ar 44100 -ac 2 -c:a libvorbis -q:a 3 cloudmill-q3.ogg
ffmpeg -i Cloudmill-20s.wav -af "pan=mono|c0=0.5*c0+0.5*c1" -ar 32000 -c:a libvorbis -q:a 2 cloudmill-mono-q2.ogg
```

같은 구간에서 Q2는 205,084바이트, 배포 설정인 Q3는 238,876바이트다. Q2가 33,792바이트 작다. 양쪽 채널을 평균 내어 32 kHz 모노 Q2로 만들면 139,398바이트까지 줄지만 좌우 공간감도 달라진다. **Q는 인코더 설정**, **LUFS는 측정 음량**, **청취 점수는 사람이 매긴 음질 평가**다. 크기만으로 플루트의 잔향이나 타격음의 선명도가 얼마나 남았는지 알 수 없다.

### 청취 점수로 후보 고르기

다음은 새 곡을 평가할 때 쓸 수 있는 예시 기준이다. 위 표에는 배포 파일에서 측정한 값만 담았다.

1. [청취 도구](../../tools/bgm/index.html)의 **Blind comparison**에서 같은 구간, 같은 음량으로 만든 후보를 두 개 이상 고른다. 도구가 순서를 섞고 파일명과 용량을 가린다.
2. 같은 출력 기기와 볼륨으로 각각 여러 번 반복해 듣는다. 고음이 거칠어지는지, 잔향이 끊기는지, 반복 경계에서 박자가 튀는지 확인한다. 1점은 손상이 심함, 3점은 손상이 들리고 거슬림, 4점은 반복해도 거슬리지 않음, 5점은 원본과 구별하기 어려움으로 둔다.
3. 모든 후보에 점수를 매기고 **Reveal results**를 누르면 4점 이상 중 가장 작은 파일을 표시한다. 기준을 넘긴 후보가 없으면 인코딩 설정이나 반복 구간을 바꿔 다시 듣는다. 선택한 파일은 아래 방식으로 볼륨을 맞추고 실제 클라이언트에서 효과음과 함께 확인한다.

## BGM 재생

한 플레이어에게만 들리는 효과음은 `sghook.PlayLocalSound`로 재생한다. [`sghook.PlayMusic`](../../common/sghook/music.go)는 애드온의 `playMusic`과 같은 `LevelEventGeneric` 패킷으로 BGM을 전환한다. 클라이언트의 음악 관리자가 음악 채널로 재생하고, 나오던 음악은 새 곡으로 바뀐다.

| 함수 | 이벤트 ID | 필드 |
|---|---|---|
| `sghook.PlayMusic` | 1901 | `fadeSeconds`(float), `repeatMode`(byte, 반복은 1), `trackName`(string), `volume`(float) |
| `sghook.StopMusic` | 1902 | `fadeSeconds`(float) |

- 데이터는 네트워크 NBT에서 맨 앞의 컴파운드 태그와 빈 이름(2바이트)을 뺀 것이다. 끝의 `00`은 남긴다. [이벤트 테스트](../../common/sghook/music_test.go)가 클라이언트 1.26.71의 `playMusic`에서 기록한 바이트와 비교한다.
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

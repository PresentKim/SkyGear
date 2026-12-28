# 같은 월드에서 플레이어마다 다른 화면 보여 주기

[구현 안내](README.md) · [접속과 패킷](runtime.md) · [JSON UI](json-ui.md) · [UI 스타일](ui-style.md) · [바닐라 UI 조사](vanilla-ui.md)

섬 확장 지도, 건축 지팡이의 미리보기, 저장망 단말에는 공통된 질문이 있습니다. **무엇을 이 플레이어에게만 보여 주고, 어느 순간 실제 월드나 보관함을 바꿀까요?** 아래 세 장면을 따라가 보세요.

## 섬 확장 지도

위키에서 [가짜 블록과 청크](https://wiki.mcbe.dev/server/fake-blocks-and-chunks/)와 [카메라와 입력](https://wiki.mcbe.dev/server/camera-and-input/)을 읽고 서버의 월드 좌표와 화면에 보내는 좌표를 구분합니다.

1. [`expand.Show`](../../content/skygear/expand/expand.go#L89)가 확장 모드에 들어갑니다. [화면 점유 검사](../../content/skygear/core/takeover.go)와 [입력 제한](../../content/skygear/expand/subscribe.go)은 다른 조작과 겹치지 않게 합니다.
2. [`MapColumn`](../../content/skygear/expand/expandmap.go#L103)은 소유한 청크에서 각 기둥의 맨 위 블록을 가져와 평면에 펼칩니다. 빛이 통하는 블록 아래에는 한 겹을 더 두고, 그 위에 구역을 구분하는 유리를 얹습니다.
3. [`DrawMap`](../../content/skygear/expand/expandmap.go#L65)은 원래 섬에서 멀리 떨어진 좌표에 [플레이어별 가상 청크](../../third_party/dragonfly/server/session/fake_chunk.go)를 보냅니다. 커서가 옮겨져 새로 보이거나 유리가 바뀐 곳을 갱신합니다. [몸의 위치 동기화 제한](../../common/sghook/view.go#L105)과 [카메라 이동](../../content/skygear/expand/expand.go#L146)이 함께 작동합니다.
4. [구매 화면](../../content/skygear/expand/expandplane.go)에서 구역을 확정하면 [조약돌 지불](../../content/skygear/island/pay.go) 규칙을 적용합니다. 압축 블록을 풀고 남은 거스름돈이 가방에 다 들어가지 않으면 분실물로 보냅니다. [모드 종료](../../content/skygear/expand/expand.go#L111) 때 가상 청크를 걷어냅니다.

[지도와 퇴장 테스트](../../content/skygear/expand/expand_test.go) · [다른 화면이 열린 경우](../../content/skygear/expand/takeover_test.go) · [압축 블록 결제와 거스름돈](../../content/skygear/island/compact_test.go)

## 설치와 파괴 미리보기

[위키의 블록 고스트](https://wiki.mcbe.dev/rendering/block-ghosts/)와 [렌더 컨트롤러](https://wiki.mcbe.dev/rendering/render-controllers/)를 바탕으로, 필요한 모양과 조준 방식을 먼저 고릅니다.

| 플레이어가 보는 것 | 어떤 칸을 고르는가 | 어떻게 표시하는가 |
| --- | --- | --- |
| 지팡이로 늘릴 벽 | [`wand.Plan`](../../content/skygear/wand/build.go#L285)이 재료와 면, 장애물을 고려해 설치 후보를 찾습니다. [미리보기](../../content/skygear/wand/use.go#L184)와 [사용 및 되돌리기](../../content/skygear/wand/use.go#L63)가 이어집니다. | [고스트의 위치와 종류](../../content/skygear/preview/ghost.go#L94)를 해당 플레이어에게만 보내고 [엔티티 정의](../../assets/resourcepack/skygear/entity/block_ghost.entity.json)와 [렌더 컨트롤러](../../assets/resourcepack/skygear/render_controllers/block_ghost.render_controllers.json)가 그립니다. |
| 한꺼번에 캘 광맥 | [이웃 탐색과 채굴 한도](../../content/skygear/tinker/vein.go#L82) 및 [윤곽 표시](../../content/skygear/tinker/vein.go#L159)가 대상 블록을 정합니다. | [`Mark`](../../content/skygear/preview/preview.go#L92)는 두 번째 레이어에 색유리를 보냅니다. 실제 블록과 유체 레이어를 구분해 복원합니다. |
| 기계가 닿는 범위 | [잠깐 보는 범위](../../content/skygear/machine/rangeview.go#L73)와 [설정 중의 테두리](../../content/skygear/machine/rangeview.go#L302)가 크기와 오프셋을 반영합니다. | [상자 크기의 변형 값](../../content/skygear/machine/rangeview.go#L89)과 [팩 애니메이션](../../assets/resourcepack/skygear/animations/range_box.animation.json)을 대조합니다. [등급·오프셋 검사](../../content/skygear/machine/rangeview_test.go)가 범위를 제한합니다. |

가장 중요한 경우는 표시가 겹칠 때입니다. [`preview.Set`](../../content/skygear/preview/preview.go#L112)은 플레이어와 기능별로 현재 표시를 기억합니다. 하나를 끄면 그 칸에 남은 다른 표시를 보여 주고, 남은 표시가 없을 때 월드의 실제 값을 복원합니다. [겹침 회귀 테스트](../../content/skygear/wand/wand_test.go#L251)와 [팩 일치 검사](../../content/skygear/pack_test.go#L538)를 함께 보세요.

## 메뉴 버튼과 실제 아이템 이동

[위키의 인벤토리 메뉴](https://wiki.mcbe.dev/server-ui/inventory-menus/), [입력과 버튼](https://wiki.mcbe.dev/json-ui/input-buttons-toggles/), [서버 폼](https://wiki.mcbe.dev/server-ui/modal-forms/)을 참고하세요.

| 만들려는 동작 | 서버가 처리하는 방법 | 연결할 화면 |
| --- | --- | --- |
| 연구 항목을 선택한다 | [InvUI 핸들러](../../common/invui/window.go#L201)가 칸에서 꺼내기와 버리기를 받아 메뉴 동작으로 바꿉니다. | [연구 화면](research-screen.md) · [메뉴 생성기](../../tools/invuigen/main.go) |
| 제목이나 초대 코드를 입력한다 | [`OpenInput`](../../common/formui/formui.go#L136)이 글과 닫기 응답을 받습니다. | [입력 폼 JSON](../../assets/resourcepack/sgui/ui/sg_form.json) · [초대 코드](../../platform/invite.go#L154) |
| 여러 명이 같은 기계를 본다 | [공유 인벤토리](../../common/chestui/chestui.go#L87)의 변경을 여러 뷰어에게 알립니다. [표시용 글](../../content/skygear/wintext/windowtext.go#L199)은 보는 사람의 언어로 만듭니다. | [엔티티 상자](chestui.md) · [칸별 현지화](../../common/chestui/localize.go) |
| 단말에서 조합하고 나머지를 돌려놓는다 | [재료 합산](../../content/skygear/netstore/terminalbook.go#L177) → [모양대로 투입](../../content/skygear/netstore/terminalbook.go#L278) → [한 번 제작](../../content/skygear/netstore/terminalui.go#L412) → [칸 비우기](../../content/skygear/netstore/terminalui.go#L432) 순서로 봅니다. | [단말 사진](../images/play/terminal.jpg) · [화면 테스트](../../content/skygear/netstore/terminalui_test.go) |
| 가방을 정렬하거나 인접 상자로 제작한다 | 플레이어 인벤토리의 버튼 칸과 실제 아이템 칸을 구별합니다. | [절대 칸 번호와 세션 패치](README.md#정렬-버튼과-연결-상자) |

**클릭 규칙을 따로 쓸 때** · [`invclick.Area`](../../common/invclick/invclick.go#L13)는 인벤토리와 가상 격자를 같은 방식으로 읽고 씁니다. [`Click`](../../common/invclick/invclick.go#L35)은 커서의 새 스택을 돌려주고 [`Collect`](../../common/invclick/invclick.go#L72)는 작은 묶음부터 모읍니다. [`StartSplit`과 `Spread`](../../common/invclick/invclick.go#L116)는 드래그 중 방문한 칸에 분배합니다. [왼쪽·오른쪽 클릭과 분배 테스트](../../common/invclick/invclick_test.go)로 각 규칙을 독립적으로 시험할 수 있습니다.

**실제 단말이 쓰는 부분** · [제작 결과 이동](../../content/skygear/netstore/terminalgrid.go#L145)은 `Area`와 [`Move`](../../common/invclick/invclick.go#L184)를 사용합니다. 화면의 꺼내기·넣기·버리기는 [`termHandler`](../../content/skygear/netstore/terminalui.go#L378)가 받습니다. 클릭 동작을 바꿀 때는 먼저 해당 창의 핸들러가 어떤 공용 함수를 호출하는지 확인하세요.

## 언어와 아이템 표시

- **메뉴와 검색** · [플랫폼 카탈로그](../../platform/locales/locales.go)와 [게임 카탈로그](../../content/skygear/locales/locales.go)를 등록합니다. [표시 이름](../../content/skygear/naming/itemname.go)으로 검색하는 [도감](../../content/skygear/codex/codexsearch.go#L263)과 [단말 조합법](../../content/skygear/netstore/terminalbook.go#L192)은 [한글 초성 비교](../../common/textsearch/textsearch.go#L61)를 공유합니다. [번역 키 검사](../../common/i18n/i18ntest/i18ntest.go#L88)와 [팩 양쪽 언어 대조](../../content/skygear/pack_test.go#L214)도 보세요.
- **아이콘과 게이지** · [폼 아이콘](../../content/skygear/formicon/icons.go#L34), [게이지 글리프](../../content/skygear/textfmt/glyph.go), [칸 텍스트와 아이템 보조 값](../../common/internal/slottext/slottext.go)을 구분합니다. `internal/slottext`는 `common` 내부 전용입니다. [위키의 아이템 렌더러](https://wiki.mcbe.dev/json-ui/renderers/item/)와 [텍스트 현지화](https://wiki.mcbe.dev/json-ui/text-and-localization/)를 참고하세요.
- **칸 장식** · [게임의 등급 판정](../../content/skygear/decor/decor.go#L18) → [장식 표식과 제거](../../common/slotdeco/slotdeco.go#L91) → [칸 UI](../../assets/resourcepack/slotdeco/ui/slotdeco/slotdeco.json)로 이어집니다. [팩과 표식 대조](../../common/slotdeco/slotdeco_test.go#L142)가 서버와 팩의 약속을 확인합니다.
- **입장과 위치 안내** · [첫 입장 연출](../../content/skygear/intro/intro.go)은 카메라와 입력을 잠시 제어합니다. [위치 안내 기능](../../content/skygear/locator/locator.go#L21)은 스폰 웨이포인트와 같은 월드의 플레이어 위치를 보냅니다. [게임 규칙 검사](../../common/sghook/locator_test.go)는 [시작 데이터](../../common/sghook/locator.go#L28)를 확인합니다. 실제 HUD 표시 조건과 카메라 실험은 [패킷별 기록](new-packets.md)을 따로 확인하세요.

## 생성한 파일을 고칠 때

| 결과 | 원본과 도구 | 기대 동작 |
| --- | --- | --- |
| [단말 JSON](../../assets/resourcepack/skygear/ui/sg_terminal.json) | [칸 번호](../../content/skygear/netstore/termlayout/termlayout.go) → [`termuigen`](../../tools/termuigen/main.go) | 서버와 UI가 같은 칸을 가리킵니다. |
| [애니메이션 목록](../../assets/resourcepack/skygear/textures/flipbook_textures.json) | [기계의 활성 상태](../../content/skygear/machine/animate.go) · [`animtex`](../../tools/animtex/main.go) | 상태 전환 때 블록 외형이 바뀌고 프레임 재생은 클라이언트가 맡습니다. [아틀라스 검사](../../content/skygear/pack_test.go#L441) |
| [도관 모델](../../assets/resourcepack/skygear/models/blocks/conduit_bundle.geo.json) | [`conduitgeo`](../../tools/conduitgeo/main.go) · [재질 검사](../../content/skygear/pack_test.go#L295) | 한 칸에서 네 종류의 통로가 [축마다 구분](../../content/skygear/pack_test.go#L332)됩니다. |
| 저장망 케이블과 부착부 | [방향별 모양 정의](../../content/skygear/netshape/netshape.go#L215) → [`netgeo`](../../tools/netgeo/main.go) | [면과 팔의 경계 검사](../../content/skygear/netshape/netshape_test.go)로 각 방향의 위치를 확인합니다. |

[팩 제작과 출처](asset-credits.md) · [위키의 텍스처와 아틀라스](https://wiki.mcbe.dev/rendering/textures-and-atlases/) · [빌드 도구](https://wiki.mcbe.dev/tools/build-pipelines/)

```sh
go test ./common/invclick ./common/slotdeco ./common/textsearch ./common/i18n ./platform/locales ./content/skygear/locales
go test ./content/skygear/expand ./content/skygear/wand ./content/skygear/netshape ./content/skygear/netstore
go test ./content/skygear -run 'TestPack|TestBlockGhostPack|TestFlipbooksMatchTheAtlas|TestConduitBundleMaterials'
```

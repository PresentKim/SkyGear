# UI 테마를 화면별로 입히기

## 왜

`dbfca3a5` 는 바닐라 공용 그림 경로(`dialog_background_opaque`, `button_borderless_light*`, `focus_border_white`, 탭, 토글, 스크롤, 입력칸, 닫기 버튼)와 전역 글자색(`_global_variables.json`)을 바꿨다. 이 경로와 변수는 ESC 메뉴, 팝업, 채팅, 설정, Ore UI 버튼도 쓰므로 그 화면들이 깨졌다. 테두리를 바닐라 4픽셀보다 두껍게 그려 탭, 핫바, 작은 패널과도 겹쳤다.

## 규칙

- 바닐라 경로를 덮는 그림은 컨테이너 화면만 쓰는 것으로 한정한다: `cell_image*`, `recipe_book_*`(`recipe_back_panel` 제외), `empty_armor_slot_*`, `flame_*`, `arrow_active`·`arrow_inactive`·`arrow_large`, `player_preview_border`, `toolbar_background`, `ScrollBox`, `ScrollGutterWithBG`, `recipe_book_pane_bg`, `highlight_slot`, `dialog_background_opaque_overlap_bottom`. 바닐라와 같은 나인슬라이스 여백과 투명 배치를 지킨다.
- 그 밖의 테마 그림은 `textures/ui/sg/` 이름으로 두고, 컨테이너 화면(인벤토리·제작대·화로 셋·상자류)의 루트 변수(`$dialog_background`, `$default_button_texture` 등, 자식에게 전해진다)와 우리 화면의 JSON 에서만 쓴다.
- `_global_variables.json` 은 바닐라 변수를 바꾸지 않는다.

## 그림 이름 (`assets/resourcepack/sgui/textures/ui/sg/`, `tools/themetex`)

| 이름 | 쓰임 |
|---|---|
| `window` | 창. 16×16, 나인슬라이스 4, 보이는 테두리 3픽셀(바닐라와 같은 여백). 모서리 칸에 볼트 |
| `hazard` | 우리 창 위 모서리에 따로 얹는 경고 줄무늬 띠 |
| `button`, `button_hover`, `button_pressed` | 메뉴 버튼(어두운 강철, 흰 글자) |
| `plate`, `plate_hover`, `plate_pressed` | 밝은 회색 판 버튼(어두운 글자·아이콘): 빠른 버튼, 컨테이너 화면의 밝은 버튼 자리. 컨트롤 막대는 판 없는 그림이다 |
| `tab_back`, `tab_back_hover`, `tab_front`, `tab_front_hover` | 위 탭. 앞 탭은 아래 4줄이 창 바탕색으로 창과 이어진다 |
| `toggle_on`, `toggle_off` (+`_hover`) | 토글 30×16 |
| `scroll_thumb`, `scroll_track` | 스크롤 |
| `field`, `field_hover` | 입력칸 |
| `panel` | 창 안의 우물(바탕보다 15단계 이상 어둡게) |
| `tooltip` | 툴팁(바닐라 `purpleBorder` 자리) |
| `focus` | 포커스 테두리(가운데 투명) |

## 시각 규칙

- 칸은 창 바탕보다 어둡다(우물). 밝은 판은 누를 수 있는 것에만 쓴다.
- 밝은 판과 노랑 위의 글자는 어둡게, 어두운 판 위는 밝게.
- 호버는 칸을 덮지 않고 위에 겹친다(노란 꺾쇠 + 옅은 흰빛). 진행도·게이지 칸에는 호버 상자를 그리지 않는다.
- 툴팁은 어두운 강철 판에 노란 윗줄.

## 작업

1. 테마 그림과 범위(`tools/themetex`, `sgui/ui`): 위 이름으로 그림을 다시 그리고, 공용 경로 덮어쓰기와 전역 변수를 지우고, 컨테이너 화면 루트에 변수를 건다.
2. 창고·기계·터미널(`tools/termuigen`, `skygear/ui/sg_machine.json`, `inventoryui/ui/sg_quick.json`, `slotdeco`): 그림 이름 바꾸기, 터미널 왼쪽 패널·컨트롤 막대·빈 툴팁·열 맞춤, 게이지 호버 끄기, 경고 배지 위치, 빠른 버튼.
3. 서버 메뉴(`tools/invuigen`, `common/ui`, `content/skygear/conduit`, 흡수기, 서랍): 그림 이름 바꾸기, 도관 설정을 Ore UI 때 배치(`882d1a9d` 의 `.mc-sides`: 가운데 블록과 선, 밝은 회색 카드, 포트 상자, 카드 옆 색상표)로 되돌리기, 흡수기 배치, 서랍 빈 칸 그림, 카드 글자 넘침, 제목 여백.
4. 게임에서 실측하고 문서([ui-style.md](../tech/ui-style.md), [vanilla-ui.md](../tech/vanilla-ui.md), [json-ui.md](../tech/json-ui.md))를 고친다.

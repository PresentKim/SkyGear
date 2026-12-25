package skygear

import (
	"encoding/json"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/df-mc/dragonfly/server/block"
	"github.com/df-mc/dragonfly/server/block/customblock"
	"github.com/df-mc/dragonfly/server/item"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/presentkim/skygear/common/clientdef"
	"github.com/presentkim/skygear/common/i18n"
	"github.com/presentkim/skygear/common/slotdeco"
	"github.com/presentkim/skygear/content/skygear/conduit"
	"github.com/presentkim/skygear/content/skygear/decor"
	"github.com/presentkim/skygear/content/skygear/dimension"
	"github.com/presentkim/skygear/content/skygear/formicon"
	"github.com/presentkim/skygear/content/skygear/preview"
	"github.com/presentkim/skygear/content/skygear/sgitem"
)

// packDir is the resource pack that draws the custom blocks and items.
const packDir = "../../assets/resourcepack/skygear"

func readPackJSON(t *testing.T, path string, v any) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(packDir, path))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, v); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
}

func packFileExists(path string) bool {
	_, err := os.Stat(filepath.Join(packDir, path))
	return err == nil
}

type packAtlas struct {
	TextureData map[string]struct {
		Textures string `json:"textures"`
	} `json:"texture_data"`
}

// TestPackHasItemAssets: every custom item that is no block has an atlas
// entry and its PNG (block items show as their block and have none), and
// every item has a name line matching Name() and a form icon.
func TestPackHasItemAssets(t *testing.T) {
	var atlas packAtlas
	readPackJSON(t, "textures/item_texture.json", &atlas)
	lang := packLang(t)
	items := world.CustomItems()
	if len(items) < 10 {
		t.Fatalf("only %d custom items registered", len(items))
	}
	for _, it := range items {
		id, _ := it.EncodeItem()
		e, ok := atlas.TextureData[id]
		if _, block := it.(world.Block); block {
			// Block items are drawn as their block; an icon is unused.
			if ok {
				t.Errorf("%s: block item has an unused icon in item_texture.json", id)
			}
		} else if !ok {
			t.Errorf("%s: not in item_texture.json", id)
		} else if !vanillaTerrain[e.Textures] && !packFileExists(e.Textures+".png") {
			t.Errorf("%s: missing %s.png", id, e.Textures)
		}
		r, tier := decor.ItemDecor(it)
		if got, want := lang["item."+id+".name"], slotdeco.Decorate(r, tier, it.Name()); got != want {
			t.Errorf("%s: texts/ko_KR.lang name %q, want %q (go run ./tools/slotmarks assets/resourcepack/skygear writes the marks)", id, got, want)
		}
		if formicon.Of(item.NewStack(it, 1)) == "" {
			t.Errorf("%s: no form icon", id)
		}
	}
}

// vanillaTerrain are the vanilla block textures atlas tiles point at directly
// (the client has them, the pack does not).
var vanillaTerrain = map[string]bool{
	"textures/blocks/glass_white":                true,
	"textures/blocks/glass_orange":               true,
	"textures/blocks/glass_magenta":              true,
	"textures/blocks/glass_light_blue":           true,
	"textures/blocks/glass_yellow":               true,
	"textures/blocks/glass_lime":                 true,
	"textures/blocks/glass_pink":                 true,
	"textures/blocks/glass_gray":                 true,
	"textures/blocks/glass_silver":               true,
	"textures/blocks/glass_cyan":                 true,
	"textures/blocks/glass_purple":               true,
	"textures/blocks/glass_blue":                 true,
	"textures/blocks/glass_brown":                true,
	"textures/blocks/glass_green":                true,
	"textures/blocks/glass_red":                  true,
	"textures/blocks/glass_black":                true,
	"textures/blocks/hopper_outside":             true,
	"textures/blocks/huge_fungus/crimson_planks": true,
	"textures/blocks/planks_big_oak":             true,
	"textures/blocks/planks_oak":                 true,
	"textures/blocks/water_placeholder":          true,
}

// TestPackHasBlockAssets: every geometry and pack texture a custom block or
// one of its permutations names is in the pack.
func TestPackHasBlockAssets(t *testing.T) {
	var atlas packAtlas
	readPackJSON(t, "textures/terrain_texture.json", &atlas)
	for key, e := range atlas.TextureData {
		if !vanillaTerrain[e.Textures] && !packFileExists(e.Textures+".png") {
			t.Errorf("terrain %s: missing %s.png", key, e.Textures)
		}
	}
	// geometries are the bones of every block geometry of the pack.
	geometries := map[string]map[string]bool{}
	files, _ := filepath.Glob(filepath.Join(packDir, "models/blocks/*.geo.json"))
	for _, f := range files {
		var geo struct {
			Geometry []struct {
				Description struct {
					Identifier string `json:"identifier"`
				} `json:"description"`
				Bones []struct {
					Name string `json:"name"`
				} `json:"bones"`
			} `json:"minecraft:geometry"`
		}
		rel, _ := filepath.Rel(packDir, f)
		readPackJSON(t, rel, &geo)
		for _, g := range geo.Geometry {
			bones := map[string]bool{}
			for _, b := range g.Bones {
				bones[b.Name] = true
			}
			geometries[g.Description.Identifier] = bones
		}
	}
	lang := packLang(t)
	check := func(id string, props customblock.Properties, extras clientdef.Extras) {
		if props.Geometry != "" && !strings.HasPrefix(props.Geometry, "minecraft:") {
			bones, ok := geometries[props.Geometry]
			if !ok {
				t.Errorf("%s: geometry %s not in models/blocks", id, props.Geometry)
			}
			for bone := range extras.BoneVisibility {
				if ok && !bones[bone] {
					t.Errorf("%s: bone_visibility names %s, not a bone of %s", id, bone, props.Geometry)
				}
			}
		}
		for target, m := range props.Textures {
			name := m.Encode()["texture"].(string)
			// Other names are vanilla tiles (sieve contents).
			if _, ok := atlas.TextureData[name]; strings.HasPrefix(name, "skygear_") && !ok {
				t.Errorf("%s: material %s texture %s not in terrain_texture.json", id, target, name)
			}
		}
	}
	blocks := world.DefaultBlockRegistry.CustomBlocks()
	if len(blocks) < 5 {
		t.Fatalf("only %d custom blocks registered", len(blocks))
	}
	for id, b := range blocks {
		var base clientdef.Extras
		var permExtras map[string]clientdef.Extras
		if x, ok := b.(clientdef.ExtraProperties); ok {
			base, permExtras = x.ClientExtras()
		}
		check(id, b.Properties(), base)
		if p, ok := b.(block.Permutable); ok {
			for _, perm := range p.Permutations() {
				check(id+" "+perm.Condition, perm.Properties, permExtras[perm.Condition])
			}
		}
		if n, ok := b.(interface{ Name() string }); ok && lang["tile."+id+".name"] != n.Name() {
			t.Errorf("%s: texts/ko_KR.lang tile name %q, want %q", id, lang["tile."+id+".name"], n.Name())
		}
	}
}

// packLang reads the Korean names of the pack (the default language, what
// Name() says); packLangFile reads any language file of the pack.
func packLang(t *testing.T) map[string]string { return packLangFile(t, "ko_KR") }

func packLangFile(t *testing.T, name string) map[string]string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(packDir, "texts", name+".lang"))
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for _, line := range strings.Split(string(b), "\n") {
		if k, v, ok := strings.Cut(line, "="); ok {
			out[k] = v
		}
	}
	return out
}

// TestPackLanguagesAgree: the English fallback (en_US, what a client in any
// other language shows) names exactly what the Korean file does, and both
// are listed in languages.json.
func TestPackLanguagesAgree(t *testing.T) {
	ko, en := packLangFile(t, "ko_KR"), packLangFile(t, "en_US")
	for k := range ko {
		if en[k] == "" {
			t.Errorf("en_US.lang lacks %s", k)
		}
	}
	for k := range en {
		if _, ok := ko[k]; !ok {
			t.Errorf("ko_KR.lang lacks %s", k)
		}
	}
	var langs []string
	readPackJSON(t, "texts/languages.json", &langs)
	if len(langs) != 2 {
		t.Errorf("languages.json lists %v", langs)
	}
}

// TestCustomBlockStatesMatchTheDefinition: the client numbers the states of a
// custom block from its definition (every combination of the values of its
// states, in the order of the values), and the server numbers them by
// registration. A missing or reordered state shifts the ids of every block
// after it and breaks the textures of other blocks, so each block name must
// have exactly the states its States() lists, in that order.
func TestCustomBlockStatesMatchTheDefinition(t *testing.T) {
	registered := map[string][]map[string]any{}
	for _, b := range world.Blocks() {
		if _, ok := b.(world.CustomBlock); !ok {
			continue
		}
		name, props := b.EncodeBlock()
		registered[name] = append(registered[name], props)
	}
	for name, cb := range world.DefaultBlockRegistry.CustomBlocks() {
		p, ok := cb.(block.Permutable)
		if !ok || len(p.States()) == 0 {
			if n := len(registered[name]); n > 1 {
				t.Errorf("%s has no states but %d registered", name, n)
			}
			continue
		}
		states := p.States()
		if len(states) != 1 {
			t.Errorf("%s has %d state properties: only one keeps the order of the states certain", name, len(states))
			continue
		}
		for prop, values := range states {
			got := registered[name]
			if len(got) != len(values) {
				t.Errorf("%s: %d states registered, the definition has %d", name, len(got), len(values))
				continue
			}
			for i, v := range values {
				if got[i][prop] != v {
					t.Errorf("%s: state %d is %v, the definition says %v", name, i, got[i][prop], v)
					break
				}
			}
		}
	}
}

type bundleGeo struct {
	Geometries []struct {
		Description struct {
			Identifier string `json:"identifier"`
		} `json:"description"`
		Bones []struct {
			Name  string `json:"name"`
			Cubes []struct {
				Origin []float64                  `json:"origin"`
				Size   []float64                  `json:"size"`
				UV     map[string]map[string]any `json:"uv"`
			} `json:"cubes"`
		} `json:"bones"`
	} `json:"minecraft:geometry"`
}

// TestConduitBundleMaterials: every face of the conduit bundle geometries names
// a material instance that the block and each of its permutations map.
func TestConduitBundleMaterials(t *testing.T) {
	var geo bundleGeo
	readPackJSON(t, "models/blocks/conduit_bundle.geo.json", &geo)
	materials := map[string]map[string]bool{}
	for _, g := range geo.Geometries {
		id := g.Description.Identifier
		materials[id] = map[string]bool{}
		for _, b := range g.Bones {
			for _, c := range b.Cubes {
				for _, f := range c.UV {
					materials[id][f["material_instance"].(string)] = true
				}
			}
		}
	}
	for _, b := range []conduit.Bundle{{Energy: 1}, {Fluid: 1}} {
		looks := []customblock.Properties{b.Properties()}
		for _, p := range b.Permutations() {
			looks = append(looks, p.Properties)
		}
		for _, l := range looks {
			if len(materials[l.Geometry]) != 2 {
				t.Fatalf("%s: material instances %v", l.Geometry, materials[l.Geometry])
			}
			for m := range materials[l.Geometry] {
				if _, ok := l.Textures[m]; !ok {
					t.Errorf("%s: material instance %s is not mapped", l.Geometry, m)
				}
			}
		}
	}
}

// TestConduitLanesDifferOnEveryAxis: the cores of the kinds sit apart on all
// three axes, so arms running along any axis are side by side seen from both
// directions across it (a kind that differs on one axis only hides behind the
// other from one side).
func TestConduitLanesDifferOnEveryAxis(t *testing.T) {
	var geo bundleGeo
	readPackJSON(t, "models/blocks/conduit_bundle.geo.json", &geo)
	cores := map[string][]float64{}
	for _, g := range geo.Geometries {
		for _, b := range g.Bones {
			if kind, ok := strings.CutSuffix(b.Name, "_core"); ok {
				cores[kind] = b.Cubes[0].Origin
			}
		}
	}
	names := []string{"energy", "item", "fluid", "net"}
	for x := range names {
		for y := x + 1; y < len(names); y++ {
			a, b := cores[names[x]], cores[names[y]]
			if a == nil || b == nil {
				t.Fatalf("cores %v", cores)
			}
			for axis := range 3 {
				if d := a[axis] - b[axis]; d > -3 && d < 3 {
					t.Errorf("%s and %s: axis %d: the cores are only %v pixels apart", names[x], names[y], axis, d)
				}
			}
		}
	}
}

// TestConduitPlatePack: the connector plate entity names an existing geometry
// and textures, its render controllers show only bones the geometry has, and
// every bone of the geometry is shown by one of them.
func TestConduitPlatePack(t *testing.T) {
	var ent struct {
		Entity struct {
			Description struct {
				Identifier        string            `json:"identifier"`
				Textures          map[string]string `json:"textures"`
				Geometry          map[string]string `json:"geometry"`
				RenderControllers []string          `json:"render_controllers"`
			} `json:"description"`
		} `json:"minecraft:client_entity"`
	}
	readPackJSON(t, "entity/conduit_plate.entity.json", &ent)
	d := ent.Entity.Description
	if d.Identifier != conduit.PlateType.EncodeEntity() {
		t.Errorf("entity identifier %s", d.Identifier)
	}
	for key, path := range d.Textures {
		if _, err := os.Stat(filepath.Join(packDir, path+".png")); err != nil {
			t.Errorf("texture %s: %v", key, err)
		}
	}
	var geo struct {
		Geometries []struct {
			Description struct {
				Identifier string `json:"identifier"`
			} `json:"description"`
			Bones []struct {
				Name string `json:"name"`
			} `json:"bones"`
		} `json:"minecraft:geometry"`
	}
	readPackJSON(t, "models/entity/conduit_plate.geo.json", &geo)
	bones := map[string]bool{}
	for _, g := range geo.Geometries {
		if g.Description.Identifier == d.Geometry["default"] {
			for _, b := range g.Bones {
				bones[b.Name] = true
			}
		}
	}
	if len(bones) != 18 {
		t.Errorf("%d bones, want 6 for each of 6 sides", len(bones))
	}
	var rc struct {
		Controllers map[string]struct {
			Parts    []map[string]string `json:"part_visibility"`
			Textures []string            `json:"textures"`
		} `json:"render_controllers"`
	}
	readPackJSON(t, "render_controllers/conduit_plate.render_controllers.json", &rc)
	shown := map[string]bool{}
	for _, name := range d.RenderControllers {
		c, ok := rc.Controllers[name]
		if !ok {
			t.Fatalf("render controller %s is missing", name)
		}
		for _, part := range c.Parts {
			for bone := range part {
				if bone != "*" && !bones[bone] {
					t.Errorf("%s shows bone %s, which the geometry lacks", name, bone)
				}
				shown[bone] = true
			}
		}
		for _, ref := range c.Textures {
			if !strings.Contains(ref, "Array.") && !strings.HasPrefix(ref, "Texture.") {
				t.Errorf("%s: texture %s", name, ref)
			}
		}
	}
	for bone := range bones {
		if !shown[bone] {
			t.Errorf("no render controller shows bone %s", bone)
		}
	}
}

// TestFlipbooksMatchTheAtlas: every animated texture is a vertical strip of
// 16-pixel frames named by an atlas tile of the pack.
func TestFlipbooksMatchTheAtlas(t *testing.T) {
	var atlas packAtlas
	readPackJSON(t, "textures/terrain_texture.json", &atlas)
	var flips []struct {
		Texture string `json:"flipbook_texture"`
		Tile    string `json:"atlas_tile"`
	}
	readPackJSON(t, "textures/flipbook_textures.json", &flips)
	// Workshop machines use a 32-pixel face for both idle and working looks.
	workshop := regexp.MustCompile(`^skygear_((crusher|ore_washer|auto_crafter|mob_simulator)_front|(tree_feller|generator|hydro_generator|lava_generator|solar_generator)_side)_on(_t[123])?$`)
	seen := map[string]bool{}
	for _, f := range flips {
		e, ok := atlas.TextureData[f.Tile]
		if !ok || e.Textures != f.Texture {
			t.Errorf("flipbook %s: atlas tile %s points at %q", f.Texture, f.Tile, e.Textures)
			continue
		}
		file, err := os.Open(filepath.Join(packDir, f.Texture+".png"))
		if err != nil {
			t.Errorf("flipbook %s: %v", f.Texture, err)
			continue
		}
		cfg, err := png.DecodeConfig(file)
		_ = file.Close()
		if workshop.MatchString(f.Tile) {
			if seen[f.Tile] || err != nil || cfg.Width != 32 || cfg.Height != 128 {
				t.Errorf("%s: expected one four-frame 32px strip, got %dx%d (%v)", f.Tile, cfg.Width, cfg.Height, err)
			}
			seen[f.Tile] = true
		} else if err != nil || cfg.Width != 16 || cfg.Height%16 != 0 || cfg.Height < 32 {
			t.Errorf("flipbook %s is %dx%d, want 16 wide and a strip of at least two 16 pixel frames (%v)", f.Texture, cfg.Width, cfg.Height, err)
		}
	}
	if len(seen) != 36 {
		t.Errorf("found %d workshop strips, want 9 machines with 4 tiers", len(seen))
	}
	if len(flips) == 0 {
		t.Fatal("no flipbooks")
	}
}

// TestTipNameMarks: tipName puts the marks of an item's rarity and badge in
// front and after its name (the form slot decoration of the common sgui
// theme reads them; common's slotdeco test checks the theme).
func TestTipNameMarks(t *testing.T) {
	kit := item.NewStack(sgitem.TierKit{Level: 2}, 1)
	if r, tier := slotdeco.Of(decor.TipName(i18n.Default, kit)); r != slotdeco.Rare || tier != 2 {
		t.Errorf("tipName of a kit marks %v, %d", r, tier)
	}
	if r, tier := slotdeco.Of(decor.TipName(i18n.Default, item.NewStack(item.Stick{}, 1))); r != slotdeco.Common || tier != 0 {
		t.Errorf("tipName of a stick marks %v, %d", r, tier)
	}
}

// TestGatePortalPack: the gate entity names its geometry, a texture for every
// look and the render controller that picks one by the level.
func TestGatePortalPack(t *testing.T) {
	var ent struct {
		E struct {
			D struct {
				Identifier string            `json:"identifier"`
				Textures   map[string]string `json:"textures"`
				Geometry   map[string]string `json:"geometry"`
			} `json:"description"`
		} `json:"minecraft:client_entity"`
	}
	readPackJSON(t, "entity/gate_portal.entity.json", &ent)
	d := ent.E.D
	if d.Identifier != dimension.GatePortalType.EncodeEntity() {
		t.Errorf("entity identifier %s", d.Identifier)
	}
	for level := 1; level <= dimension.PortalLooks; level++ {
		path, ok := d.Textures[fmt.Sprintf("tier_%d", level)]
		if !ok || !packFileExists(path+".png") {
			t.Errorf("no texture for look %d (%q)", level, path)
		}
	}
	var geo struct {
		G []struct {
			D struct {
				Identifier string `json:"identifier"`
			} `json:"description"`
		} `json:"minecraft:geometry"`
	}
	readPackJSON(t, "models/entity/gate_portal.geo.json", &geo)
	if len(geo.G) != 1 || geo.G[0].D.Identifier != d.Geometry["default"] {
		t.Errorf("geometry %v, want %s", geo.G, d.Geometry["default"])
	}
	if !packFileExists("render_controllers/gate_portal.render_controllers.json") || !packFileExists("animations/gate_portal.animation.json") {
		t.Error("the gate's render controller or animation is missing")
	}
}

// TestBlockGhostPack: the block ghost entity names its texture, geometry and
// render controller, and holds blocks at the size of a block: the scale is
// accepted only from format version 1.26.0, and the hand bone it needs is in
// the geometry.
func TestBlockGhostPack(t *testing.T) {
	var ent struct {
		Format string `json:"format_version"`
		E      struct {
			D struct {
				Identifier  string            `json:"identifier"`
				Textures    map[string]string `json:"textures"`
				Geometry    map[string]string `json:"geometry"`
				Controllers []string          `json:"render_controllers"`
				Attachables bool              `json:"enable_attachables"`
				HeldScale   float64           `json:"held_item_scale"`
				Animations  map[string]string `json:"animations"`
			} `json:"description"`
		} `json:"minecraft:client_entity"`
	}
	readPackJSON(t, "entity/block_ghost.entity.json", &ent)
	d := ent.E.D
	if d.Identifier != preview.GhostType.EncodeEntity() {
		t.Errorf("entity identifier %s", d.Identifier)
	}
	if ent.Format != "1.26.0" || d.HeldScale == 0 || !d.Attachables {
		t.Errorf("format %s, held item scale %v, attachables %v", ent.Format, d.HeldScale, d.Attachables)
	}
	if !packFileExists(d.Textures["default"] + ".png") {
		t.Errorf("no texture %q", d.Textures["default"])
	}
	var geo struct {
		G []struct {
			D struct {
				Identifier string `json:"identifier"`
			} `json:"description"`
			Bones []struct {
				Name string `json:"name"`
			} `json:"bones"`
		} `json:"minecraft:geometry"`
	}
	readPackJSON(t, "models/entity/block_ghost.geo.json", &geo)
	if len(geo.G) != 1 || geo.G[0].D.Identifier != d.Geometry["default"] {
		t.Fatalf("geometry %v, want %s", geo.G, d.Geometry["default"])
	}
	hand := false
	for _, b := range geo.G[0].Bones {
		hand = hand || b.Name == "rightItem"
	}
	if !hand {
		t.Error("the geometry has no rightItem bone")
	}
	var anim struct {
		A map[string]struct {
			Bones map[string]any `json:"bones"`
		} `json:"animations"`
	}
	readPackJSON(t, "animations/block_ghost.animation.json", &anim)
	place := anim.A[d.Animations["place"]]
	if len(place.Bones) == 0 {
		t.Errorf("animation %q is not in the pack", d.Animations["place"])
	}
	for name := range place.Bones {
		if !slices.ContainsFunc(geo.G[0].Bones, func(b struct {
			Name string `json:"name"`
		}) bool {
			return b.Name == name
		}) {
			t.Errorf("the animation moves %s, which the geometry does not have", name)
		}
	}
	var rc struct {
		C map[string]any `json:"render_controllers"`
	}
	readPackJSON(t, "render_controllers/block_ghost.render_controllers.json", &rc)
	if len(d.Controllers) != 1 || rc.C[d.Controllers[0]] == nil {
		t.Errorf("render controllers %v are not in the pack", d.Controllers)
	}
}

func TestParticleTexturesMatchUV(t *testing.T) {
	files, err := filepath.Glob(filepath.Join(packDir, "particles", "*.json"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no particles: %v", err)
	}
	for _, f := range files {
		var pe struct {
			P struct {
				D struct {
					R struct {
						Texture string `json:"texture"`
					} `json:"basic_render_parameters"`
				} `json:"description"`
				C struct {
					B struct {
						UV struct {
							W int `json:"texture_width"`
							H int `json:"texture_height"`
						} `json:"uv"`
					} `json:"minecraft:particle_appearance_billboard"`
				} `json:"components"`
			} `json:"particle_effect"`
		}
		rel, _ := filepath.Rel(packDir, f)
		readPackJSON(t, rel, &pe)
		tex, err := os.Open(filepath.Join(packDir, pe.P.D.R.Texture+".png"))
		if err != nil {
			t.Errorf("%s: %v", rel, err)
			continue
		}
		cfg, err := png.DecodeConfig(tex)
		_ = tex.Close()
		if err != nil {
			t.Errorf("%s: %v", rel, err)
			continue
		}
		if uv := pe.P.C.B.UV; cfg.Width != uv.W || cfg.Height != uv.H {
			t.Errorf("%s: texture is %dx%d, uv says %dx%d", rel, cfg.Width, cfg.Height, uv.W, uv.H)
		}
	}
}

// TestPackBlockTexturesUnique: no two block textures of the terrain atlas
// are the same picture, unless both are named somewhere else in the
// repository too (the texture tools write copies; go run ./tools/texdedup
// assets/resourcepack/skygear merges them).
func TestPackBlockTexturesUnique(t *testing.T) {
	var atlas packAtlas
	readPackJSON(t, "textures/terrain_texture.json", &atlas)
	atlasPath, _ := filepath.Abs(filepath.Join(packDir, "textures/terrain_texture.json"))
	others := map[string]bool{}
	blockPath := regexp.MustCompile(`textures/blocks/[A-Za-z0-9_/-]+`)
	err := filepath.WalkDir("../..", func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case ".git", "node_modules", "third_party":
				return filepath.SkipDir
			}
			return nil
		}
		switch filepath.Ext(p) {
		case ".json", ".css", ".js", ".html", ".go", ".ts", ".tsx":
		default:
			return nil
		}
		if abs, _ := filepath.Abs(p); abs == atlasPath {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		for _, m := range blockPath.FindAll(b, -1) {
			others[string(m)] = true
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	byPixels := map[string]string{}
	for _, e := range atlas.TextureData {
		p := e.Textures
		if !strings.HasPrefix(p, "textures/blocks/") || !packFileExists(p+".png") {
			continue
		}
		f, err := os.Open(filepath.Join(packDir, p+".png"))
		if err != nil {
			t.Fatal(err)
		}
		img, err := png.Decode(f)
		f.Close()
		if err != nil {
			t.Fatalf("%s: %v", p, err)
		}
		b := img.Bounds()
		rgba := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
		draw.Draw(rgba, rgba.Bounds(), img, b.Min, draw.Src)
		key := fmt.Sprint(b.Size()) + string(rgba.Pix)
		if q, ok := byPixels[key]; ok && q != p && !(others[p] && others[q]) {
			t.Errorf("%s.png and %s.png are the same picture (go run ./tools/texdedup assets/resourcepack/skygear)", min(p, q), max(p, q))
		}
		byPixels[key] = p
	}
}

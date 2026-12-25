package assets

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"regexp"
	"strings"
	"testing"
)

func stripComments(s string) string {
	var out []string
	for _, l := range strings.Split(s, "\n") {
		if !strings.HasPrefix(strings.TrimSpace(l), "//") {
			out = append(out, l)
		}
	}
	return strings.Join(out, "\n")
}

func readJSON(t *testing.T, dir fs.FS, path string, v any) string {
	t.Helper()
	b, err := fs.ReadFile(dir, path)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(stripComments(string(b))), v); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	return string(b)
}

func sub(t *testing.T, name string) fs.FS {
	t.Helper()
	dir, err := Pack(name)
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestSilkwormLeavesSound(t *testing.T) {
	var blocks struct {
		Leaves struct {
			Sound string `json:"sound"`
		} `json:"skygear:infesting_leaves"`
	}
	readJSON(t, sub(t, "skygear"), "blocks.json", &blocks)
	if blocks.Leaves.Sound != "grass" {
		t.Errorf("silkworm leaves sound = %q, want grass like oak leaves", blocks.Leaves.Sound)
	}
}

// TestPacks: every pack is embedded with its own UUIDs, and the UI files its
// _ui_defs.json lists exist.
func TestPacks(t *testing.T) {
	seen := map[string]string{}
	for _, name := range Packs {
		dir := sub(t, name)
		var m struct {
			Header struct {
				UUID string `json:"uuid"`
			} `json:"header"`
			Modules []struct {
				UUID string `json:"uuid"`
			} `json:"modules"`
		}
		readJSON(t, dir, "manifest.json", &m)
		ids := []string{m.Header.UUID}
		for _, mod := range m.Modules {
			ids = append(ids, mod.UUID)
		}
		for _, id := range ids {
			if id == "" {
				t.Errorf("%s: a UUID is empty", name)
			} else if other, ok := seen[id]; ok {
				t.Errorf("%s: UUID %s is also %s's", name, id, other)
			}
			seen[id] = name
		}
		var defs struct {
			UIDefs []string `json:"ui_defs"`
		}
		if _, err := fs.Stat(dir, "ui/_ui_defs.json"); err != nil {
			continue
		}
		readJSON(t, dir, "ui/_ui_defs.json", &defs)
		for _, f := range defs.UIDefs {
			if _, err := fs.Stat(dir, f); err != nil {
				t.Errorf("%s: _ui_defs.json lists %s: %v", name, f, err)
			}
		}
	}
}

var (
	namespaceRe = regexp.MustCompile(`"namespace"\s*:\s*"(\w+)"`)
	// A reference to an element of a theme namespace: "@ns.name" in a key
	// or "ns.name" as a value.
	refRe     = regexp.MustCompile(`["@]((?:sg|sgui)_\w+)\.\w+`)
	textureRe = regexp.MustCompile(`textures/ui/sg/(\w+)`)
)

// TestThemeStandsAlone: the sgui UI files refer only to their own
// namespaces (not to the game namespaces of a server pack) and to pictures
// they have.
func TestThemeStandsAlone(t *testing.T) {
	dir := sub(t, "sgui")
	files, err := fs.Glob(dir, "ui/*.json")
	if err != nil {
		t.Fatal(err)
	}
	own := map[string]bool{}
	texts := map[string]string{}
	for _, f := range files {
		var v any
		text := readJSON(t, dir, f, &v)
		texts[f] = stripComments(text)
		if m := namespaceRe.FindStringSubmatch(text); m != nil {
			own[m[1]] = true
		}
	}
	for f, text := range texts {
		for _, m := range refRe.FindAllStringSubmatch(text, -1) {
			if !own[m[1]] {
				t.Errorf("%s refers to %s, not a namespace of the theme", f, m[0][1:])
			}
		}
		for _, m := range textureRe.FindAllStringSubmatch(text, -1) {
			if _, err := fs.Stat(dir, "textures/ui/sg/"+m[1]+".png"); err != nil {
				t.Errorf("%s: %v", f, err)
			}
		}
	}
}

// TestPNGNotGrayscale fails on grayscale PNGs (IHDR color type 0 or 4): the
// client draws them translucent, so pack textures must be RGB or RGBA.
func TestPNGNotGrayscale(t *testing.T) {
	var gray []string
	packs, err := files.ReadDir("resourcepack")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range packs {
		name := e.Name()
		dir := sub(t, name)
		err := fs.WalkDir(dir, ".", func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(p, ".png") {
				return err
			}
			b, err := fs.ReadFile(dir, p)
			if err != nil {
				return err
			}
			// 8-byte signature, then IHDR: length, type, width, height, bit depth, color type.
			if len(b) < 26 {
				t.Errorf("%s/%s: too short for a PNG header", name, p)
			} else if ct := b[25]; ct == 0 || ct == 4 {
				gray = append(gray, name+"/"+p)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if len(gray) > 0 {
		t.Errorf("grayscale PNGs (convert to RGB/RGBA):\n%s", strings.Join(gray, "\n"))
	}
}

func TestLinkedChestRows(t *testing.T) {
	var ui struct {
		Rows struct {
			Controls []map[string]struct {
				Show string `json:"$show"`
				A    int    `json:"$a"`
				B    int    `json:"$b"`
				C    int    `json:"$c"`
			} `json:"controls"`
		} `json:"rows"`
	}
	dir := sub(t, "inventoryui")
	text := readJSON(t, dir, "ui/sg_linked.json", &ui)
	if !strings.Contains(text, `"cell@common.container_item"`) || !strings.Contains(text, `"$item_collection_name": "combined_hotbar_and_inventory_items"`) {
		t.Fatal("linked storage must use interactive combined inventory slots")
	}
	if len(ui.Rows.Controls) != 42 {
		t.Fatal("expected 42 full rows")
	}
	for i, row := range ui.Rows.Controls {
		r := row[fmt.Sprintf("r%d@sg_linked.row", i)]
		first := 38 + 3*i
		if r.Show != fmt.Sprintf("(#capacity > %d)", i*3) || r.A != first || r.B != first+1 || r.C != first+2 {
			t.Fatalf("invalid linked row %d: %+v", i, r)
		}
	}
	for _, n := range []int{27, 54, 81, 108, 126} {
		if !strings.Contains(text, fmt.Sprintf("'sg_linked_%d'", n)) {
			t.Errorf("missing capacity %d", n)
		}
	}
}

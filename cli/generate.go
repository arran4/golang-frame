package cli

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"io"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type Generator func(scale int) (image.Image, image.Rectangle, string)

var generators = []Generator{
	// OS Like
	genWin31,
	genWin95,
	genWin95Window,
	genMacSystem3,
	genMacSystem9,
	genMacOSX,
	genMWM,
	genNeXT,
	genBeOS,
	genAmiga,

	// Windows
	genRetroWindow,
	genRetroWindowCloseOnly,
	genRetroWindowMinimizeMaximizeClose,
	genFutureWindow,
	genPaperWindow,
	genGlassWindow,
		genHouseWindow,

	// Actual / Material
	genWood,
	genGold,
	genMetal,
	genRidge,

	// Fancy / Pattern
	genFloral,
	genHearts,
	genCheckers,
	genDots,
	genWaves,
	genChains,
	genRainbow,

	// Ornate / Large
	genChinaPattern,
	genFantasyStone,
	genSciFiTech,

	// Signs
	genSignWarning,
	genSignStreet,
	genSignStreetRounded,
	genSignConstruction,
}

// removeGeneratedAssets removes generated PNG assets and their companion Go
// files. Other files in the package, including handwritten geometry methods
// and tests, must survive regeneration. The generated index and base files
// are overwritten separately by Generate.
func removeGeneratedAssets(dstDir string) error {
	files, err := filepath.Glob(filepath.Join(dstDir, "*.png"))
	if err != nil {
		return err
	}
	var generatedFiles []string
	for _, f := range files {
		for _, generated := range []string{strings.TrimSuffix(f, ".png") + ".go", f} {
			info, err := os.Lstat(generated)
			if os.IsNotExist(err) {
				continue
			}
			if err != nil {
				return fmt.Errorf("inspect generated asset %s: %w", generated, err)
			}
			if !info.Mode().IsRegular() {
				return fmt.Errorf("generated asset %s is not a regular file", generated)
			}
			generatedFiles = append(generatedFiles, generated)
		}
	}
	for _, generated := range generatedFiles {
		if err := os.Remove(generated); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("remove generated asset %s: %w", generated, err)
		}
	}
	return nil
}

// Generate is a subcommand `frames generate` Generates frame assets and go code
func Generate() error {
	return generate("frames")
}

func generate(dstDir string) error {
	if err := os.MkdirAll(dstDir, 0755); err != nil {
		return err
	}

	if err := removeGeneratedAssets(dstDir); err != nil {
		return err
	}

	var baseFile strings.Builder
	_, _ = fmt.Fprintln(&baseFile, "package frames")
	_, _ = fmt.Fprintln(&baseFile, "")
	_, _ = fmt.Fprintln(&baseFile, "import \"image\"")
	_, _ = fmt.Fprintln(&baseFile, "")
	_, _ = fmt.Fprintln(&baseFile, "// Definition represents a generated frame asset, including its image and middle geometry.")
	_, _ = fmt.Fprintln(&baseFile, "type Definition struct {")
	_, _ = fmt.Fprintln(&baseFile, "\t// Name is the unique identifier for this frame design and size.")
	_, _ = fmt.Fprintln(&baseFile, "\tName   string")
	_, _ = fmt.Fprintln(&baseFile, "\t// Middle defines the content area within the frame image that will be preserved or stretched.")
	_, _ = fmt.Fprintln(&baseFile, "\tMiddle image.Rectangle")
	_, _ = fmt.Fprintln(&baseFile, "\t// Image contains the base pixel data for the frame border.")
	_, _ = fmt.Fprintln(&baseFile, "\tImage  image.Image")
	_, _ = fmt.Fprintln(&baseFile, "}")
	if err := writeOutputText(filepath.Join(dstDir, "base.go"), baseFile.String()); err != nil {
		return err
	}

	variants := []struct {
		Suffix string
		Scale  int
	}{
		{"", 1},
		{"_large", 2},
		{"_xlarge", 3},
	}

	var allExportedNames []string

	for _, gen := range generators {
		for _, variant := range variants {
			img, middle, baseName := gen(variant.Scale)
			name := baseName + variant.Suffix

			filename := name + ".png"
			if err := writeOutput(filepath.Join(dstDir, filename), func(w io.Writer) error {
				return png.Encode(w, img)
			}); err != nil {
				return err
			}

			exportedName := toExportedName(name)
			allExportedNames = append(allExportedNames, exportedName)
			goFilename := name + ".go"

			var goFile strings.Builder
			_, _ = fmt.Fprintln(&goFile, "package frames")
			_, _ = fmt.Fprintln(&goFile, "")
			_, _ = fmt.Fprintln(&goFile, "import (")
			_, _ = fmt.Fprintln(&goFile, "\t_ \"embed\"")
			_, _ = fmt.Fprintln(&goFile, "\t\"image\"")
			_, _ = fmt.Fprintln(&goFile, "\t_ \"image/png\"")
			_, _ = fmt.Fprintln(&goFile, "\t\"bytes\"")
			_, _ = fmt.Fprintln(&goFile, ")")
			_, _ = fmt.Fprintln(&goFile, "")
			_, _ = fmt.Fprintf(&goFile, "//go:embed %s\n", filename)
			_, _ = fmt.Fprintf(&goFile, "var %sPng []byte\n\n", exportedName)
			_, _ = fmt.Fprintf(&goFile, "var %s = &Definition{\n", exportedName)
			_, _ = fmt.Fprintf(&goFile, "\tName: \"%s\",\n", name)
			_, _ = fmt.Fprintf(&goFile, "\tMiddle: image.Rect(%d, %d, %d, %d),\n", middle.Min.X, middle.Min.Y, middle.Max.X, middle.Max.Y)
			_, _ = fmt.Fprintln(&goFile, "}")
			_, _ = fmt.Fprintln(&goFile, "")
			_, _ = fmt.Fprintln(&goFile, "func init() {")
			_, _ = fmt.Fprintf(&goFile, "\timg, _, err := image.Decode(bytes.NewReader(%sPng))\n", exportedName)
			_, _ = fmt.Fprintln(&goFile, "\tif err != nil { panic(err) }")
			_, _ = fmt.Fprintf(&goFile, "\t%s.Image = img\n", exportedName)
			_, _ = fmt.Fprintln(&goFile, "}")
			if err := writeOutputText(filepath.Join(dstDir, goFilename), goFile.String()); err != nil {
				return err
			}
		}
	}

	sort.Strings(allExportedNames)
	var allFile strings.Builder
	_, _ = fmt.Fprintln(&allFile, "package frames")
	_, _ = fmt.Fprintln(&allFile, "")
	_, _ = fmt.Fprintln(&allFile, "// All contains all generated frame definitions.")
	_, _ = fmt.Fprintln(&allFile, "var All = []*Definition{")
	for _, en := range allExportedNames {
		_, _ = fmt.Fprintf(&allFile, "\t%s,\n", en)
	}
	_, _ = fmt.Fprintln(&allFile, "}")
	_, _ = fmt.Fprintln(&allFile, "")
	_, _ = fmt.Fprintln(&allFile, "// ByName maps frame names to their definitions.")
	_, _ = fmt.Fprintln(&allFile, "var ByName = map[string]*Definition{}")
	_, _ = fmt.Fprintln(&allFile, "")
	_, _ = fmt.Fprintln(&allFile, "func init() {")
	_, _ = fmt.Fprintln(&allFile, "\tfor _, d := range All {")
	_, _ = fmt.Fprintln(&allFile, "\t\tByName[d.Name] = d")
	_, _ = fmt.Fprintln(&allFile, "\t}")
	_, _ = fmt.Fprintln(&allFile, "}")
	_, _ = fmt.Fprintln(&allFile, "")
	_, _ = fmt.Fprintln(&allFile, "// List returns a defensive copy of the All slice.")
	_, _ = fmt.Fprintln(&allFile, "func List() []*Definition {")
	_, _ = fmt.Fprintln(&allFile, "\tret := make([]*Definition, len(All))")
	_, _ = fmt.Fprintln(&allFile, "\tcopy(ret, All)")
	_, _ = fmt.Fprintln(&allFile, "\treturn ret")
	_, _ = fmt.Fprintln(&allFile, "}")
	if err := writeOutputText(filepath.Join(dstDir, "all.go"), allFile.String()); err != nil {
		return err
	}

	var testFile strings.Builder
	_, _ = fmt.Fprintln(&testFile, "package frames")
	_, _ = fmt.Fprintln(&testFile, "")
	_, _ = fmt.Fprintln(&testFile, "import \"testing\"")
	_, _ = fmt.Fprintln(&testFile, "")
	_, _ = fmt.Fprintln(&testFile, "func TestList(t *testing.T) {")
	_, _ = fmt.Fprintln(&testFile, "\tlist := List()")
	_, _ = fmt.Fprintln(&testFile, "\tif len(list) != len(All) {")
	_, _ = fmt.Fprintf(&testFile, "\t\tt.Errorf(\"List() returned %%d items, expected %%d\", len(list), len(All))\n")
	_, _ = fmt.Fprintln(&testFile, "\t}")
	_, _ = fmt.Fprintln(&testFile, "\t// Verify defensive copy")
	_, _ = fmt.Fprintln(&testFile, "\tif len(list) > 0 {")
	_, _ = fmt.Fprintln(&testFile, "\t\torig := list[0]")
	_, _ = fmt.Fprintln(&testFile, "\t\tlist[0] = nil")
	_, _ = fmt.Fprintln(&testFile, "\t\tif All[0] == nil {")
	_, _ = fmt.Fprintln(&testFile, "\t\t\tt.Errorf(\"List() did not return a defensive copy\")")
	_, _ = fmt.Fprintln(&testFile, "\t\t}")
	_, _ = fmt.Fprintln(&testFile, "\t\tlist[0] = orig // restore")
	_, _ = fmt.Fprintln(&testFile, "\t}")
	_, _ = fmt.Fprintln(&testFile, "}")
	_, _ = fmt.Fprintln(&testFile, "")
	_, _ = fmt.Fprintln(&testFile, "func TestByName(t *testing.T) {")
	_, _ = fmt.Fprintln(&testFile, "\tif len(ByName) != len(All) {")
	_, _ = fmt.Fprintf(&testFile, "\t\tt.Errorf(\"ByName has %%d items, expected %%d\", len(ByName), len(All))\n")
	_, _ = fmt.Fprintln(&testFile, "\t}")
	_, _ = fmt.Fprintln(&testFile, "\tfor _, d := range All {")
	_, _ = fmt.Fprintln(&testFile, "\t\tif ByName[d.Name] != d {")
	_, _ = fmt.Fprintf(&testFile, "\t\t\tt.Errorf(\"ByName[%%s] = %%v, expected %%v\", d.Name, ByName[d.Name], d)\n")
	_, _ = fmt.Fprintln(&testFile, "\t\t}")
	_, _ = fmt.Fprintln(&testFile, "\t}")
	_, _ = fmt.Fprintln(&testFile, "}")
	if err := writeOutputText(filepath.Join(dstDir, "all_test.go"), testFile.String()); err != nil {
		return err
	}

	return nil
}

func solid(w, h int, c color.Color) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(img, img.Bounds(), &image.Uniform{c}, image.Point{}, draw.Src)
	return img
}

func rect(img *image.RGBA, r image.Rectangle, c color.Color) {
	draw.Draw(img, r, &image.Uniform{c}, image.Point{}, draw.Src)
}

func rectHighlight(img *image.RGBA, r image.Rectangle, c color.RGBA) {
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if x < 0 || y < 0 || x >= img.Bounds().Dx() || y >= img.Bounds().Dy() {
				continue
			}
			old := img.RGBAAt(x, y)
			a := float64(c.A) / 255.0
			newR := uint8(float64(old.R)*(1-a) + float64(c.R)*a)
			newG := uint8(float64(old.G)*(1-a) + float64(c.G)*a)
			newB := uint8(float64(old.B)*(1-a) + float64(c.B)*a)
			img.SetRGBA(x, y, color.RGBA{newR, newG, newB, 255})
		}
	}
}

func drawVLine(img *image.RGBA, x, y0, y1 int, c color.Color) {
	rect(img, image.Rect(x, y0, x+1, y1), c)
}

func drawHLine(img *image.RGBA, x0, x1, y int, c color.Color) {
	rect(img, image.Rect(x0, y, x1, y+1), c)
}

func rectHighlightOver(img *image.RGBA, r image.Rectangle, c color.RGBA) {
	draw.Draw(img, r, &image.Uniform{c}, image.Point{}, draw.Over)
}

// --- GENERATORS ---

func genSignWarning(s int) (image.Image, image.Rectangle, string) {
	// Professional Industrial Hazard Container
	w, h := 64*s, 64*s
	img := solid(w, h, color.Transparent)
	bw := 12 * s
	yellow := color.RGBA{255, 204, 0, 255}
	black := color.RGBA{0, 0, 0, 255}
	darkPlate := color.RGBA{40, 40, 40, 255}

	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			// Border zone
			if x < bw || x >= w-bw || y < bw || y >= h-bw {
				// 45-degree Safety Stripes
				if (x+y)/(4*s)%2 == 0 {
					img.Set(x, y, yellow)
				} else {
					img.Set(x, y, black)
				}
			} else {
				// Inner plate
				img.Set(x, y, color.RGBA{255, 245, 200, 200})
			}
		}
	}
	// Riveted Corners
	rivetColor := color.RGBA{180, 180, 180, 255}
	drawRivet := func(cx, cy int) {
		rad := 2 * s
		for dy := -rad; dy <= rad; dy++ {
			for dx := -rad; dx <= rad; dx++ {
				if dx*dx+dy*dy <= rad*rad {
					img.Set(cx+dx, cy+dy, rivetColor)
				}
			}
		}
		img.Set(cx, cy, darkPlate)
	}
	drawRivet(bw/2, bw/2)
	drawRivet(w-bw/2, bw/2)
	drawRivet(bw/2, h-bw/2)
	drawRivet(w-bw/2, h-bw/2)

	return img, image.Rect(bw, bw, w-bw, h-bw), "sign_warning"
}

func genWood(s int) (image.Image, image.Rectangle, string) {
	w, h := 96*s, 96*s
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	bw := 16 * s

	c1, c2, c3 := color.RGBA{110, 60, 30, 255}, color.RGBA{80, 40, 20, 255}, color.RGBA{50, 25, 10, 255}

	getProfile := func(t float64) float64 {
		if t < 0.0 || t > 1.0 {
			return 0.0
		}
		// A curved profile for the wood frame
		return math.Sqrt(0.25-(t-0.5)*(t-0.5)) * 1.5
	}

	lx, ly, lz := -1.0, -1.0, 1.5
	ln := math.Sqrt(lx*lx + ly*ly + lz*lz)
	lx, ly, lz = lx/ln, ly/ln, lz/ln

	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			// Calculate distance to edge and gradient of distance
			d := x
			gx, gy := 1.0, 0.0
			if w-1-x < d {
				d = w - 1 - x
				gx, gy = -1.0, 0.0
			}
			if y < d {
				d = y
				gx, gy = 0.0, 1.0
			}
			if h-1-y < d {
				d = h - 1 - y
				gx, gy = 0.0, -1.0
			}

			if d >= bw {
				continue
			}

			// Miter grain orientation
			isVerticalGrain := (gx != 0.0)

			xf, yf := float64(x), float64(y)
			rx, ry := xf, yf
			if isVerticalGrain {
				rx, ry = yf, xf
			}

			// Organic fibrous grain
			grain := math.Sin(ry/float64(s)+math.Sin(rx/float64(s*12))*5.0) * 0.5
			fineNoise := math.Sin(rx*10+ry*0.5) * 0.2

			f := (grain + fineNoise + 1.5) / 3.0
			if f < 0 {
				f = 0
			} else if f > 1 {
				f = 1
			}

			var baseColor color.RGBA
			if f < 0.5 {
				t := f * 2
				baseColor = color.RGBA{uint8(float64(c1.R)*(1-t) + float64(c2.R)*t), uint8(float64(c1.G)*(1-t) + float64(c2.G)*t), uint8(float64(c1.B)*(1-t) + float64(c2.B)*t), 255}
			} else {
				t := (f - 0.5) * 2
				baseColor = color.RGBA{uint8(float64(c2.R)*(1-t) + float64(c3.R)*t), uint8(float64(c2.G)*(1-t) + float64(c3.G)*t), uint8(float64(c2.B)*(1-t) + float64(c3.B)*t), 255}
			}

			tProfile := float64(d) / float64(bw)
			eps := 0.01
			h0 := getProfile(tProfile)
			h1 := getProfile(tProfile + eps)
			dh := (h1 - h0) / eps

			nx := -gx * dh
			ny := -gy * dh
			nz := 1.0
			nn := math.Sqrt(nx*nx + ny*ny + nz*nz)
			nx, ny, nz = nx/nn, ny/nn, nz/nn

			dot := nx*lx + ny*ly + nz*lz
			if dot < 0 {
				dot = 0
			}

			spec := math.Pow(dot, 15.0)

			r := float64(baseColor.R) * 0.3
			g := float64(baseColor.G) * 0.3
			b := float64(baseColor.B) * 0.3

			r += float64(baseColor.R) * 0.7 * dot
			g += float64(baseColor.G) * 0.7 * dot
			b += float64(baseColor.B) * 0.7 * dot

			r += 255.0 * spec * 0.15
			g += 255.0 * spec * 0.15
			b += 255.0 * spec * 0.15

			if x == y || x == w-1-y {
				r *= 0.6
				g *= 0.6
				b *= 0.6
			}

			if r > 255 {
				r = 255
			}
			if g > 255 {
				g = 255
			}
			if b > 255 {
				b = 255
			}
			if r < 0 {
				r = 0
			}
			if g < 0 {
				g = 0
			}
			if b < 0 {
				b = 0
			}

			img.Set(x, y, color.RGBA{uint8(r), uint8(g), uint8(b), 255})
		}
	}
	return img, image.Rect(bw, bw, w-bw, h-bw), "wood"
}

func genFloral(s int) (image.Image, image.Rectangle, string) {
	w, h := 96*s, 96*s
	img := solid(w, h, color.RGBA{255, 250, 240, 255})
	pink := color.RGBA{255, 105, 180, 255}
	green := color.RGBA{34, 139, 34, 255}

	drawFlower := func(cx, cy, size int) {
		for i := 0; i < 5; i++ {
			angle := float64(i) * 2 * math.Pi / 5
			px := cx + int(math.Cos(angle)*float64(size))
			py := cy + int(math.Sin(angle)*float64(size))
			for dy := -size; dy <= size; dy++ {
				for dx := -size; dx <= size; dx++ {
					if dx*dx+dy*dy <= (size/2)*(size/2) {
						img.Set(px+dx, py+dy, pink)
					}
				}
			}
		}
		yellow := color.RGBA{255, 255, 0, 255}
		rad := size / 3
		if rad < 1 {
			rad = 1
		}
		for dy := -rad; dy <= rad; dy++ {
			for dx := -rad; dx <= rad; dx++ {
				if dx*dx+dy*dy <= rad*rad {
					img.Set(cx+dx, cy+dy, yellow)
				}
			}
		}
	}

	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if x >= 32*s && x < w-32*s && y >= 32*s && y < h-32*s {
				continue
			}
			xf, yf := float64(x), float64(y)

			isVine := false

			if y < 32*s {
				vy := float64(16*s) - float64(6*s)*math.Sin((xf-float64(16*s))*2*math.Pi/float64(32*s))
				if math.Abs(yf-vy) <= float64(s)*1.2 {
					isVine = true
				}
			}
			if y >= h-32*s {
				vy := float64(h-16*s) - float64(6*s)*math.Sin((xf-float64(16*s))*2*math.Pi/float64(32*s))
				if math.Abs(yf-vy) <= float64(s)*1.2 {
					isVine = true
				}
			}
			if x < 32*s {
				vx := float64(16*s) - float64(6*s)*math.Sin((yf-float64(16*s))*2*math.Pi/float64(32*s))
				if math.Abs(xf-vx) <= float64(s)*1.2 {
					isVine = true
				}
			}
			if x >= w-32*s {
				vx := float64(w-16*s) - float64(6*s)*math.Sin((yf-float64(16*s))*2*math.Pi/float64(32*s))
				if math.Abs(xf-vx) <= float64(s)*1.2 {
					isVine = true
				}
			}

			if isVine {
				img.Set(x, y, green)
			}
		}
	}

	for i := 16 * s; i <= w-16*s; i += 32 * s {
		drawFlower(i, 16*s, 5*s)
		drawFlower(i, h-16*s, 5*s)
	}
	for i := 16*s + 32*s; i <= h-32*s; i += 32 * s {
		drawFlower(16*s, i, 5*s)
		drawFlower(w-16*s, i, 5*s)
	}

	return img, image.Rect(32*s, 32*s, w-32*s, h-32*s), "floral"
}

func genGold(s int) (image.Image, image.Rectangle, string) {
	w, h := 96*s, 96*s
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	bw := 16 * s

	baseColor := color.RGBA{218, 165, 32, 255} // Metallic Gold

	// Profile function: returns height (0-1) at normalized distance t (0-1)
	getProfile := func(t float64) float64 {
		if t < 0.0 {
			return 0.0
		}
		if t > 1.0 {
			return 0.0
		}
		// Classic Ogee / Scoop profile
		// 0.0 - 0.15: Outer Bead
		if t < 0.15 {
			tt := t / 0.15
			return math.Sqrt(1-(tt-1)*(tt-1)) * 0.8 // Quarter circle
		}
		// 0.15 - 0.20: Step down
		if t < 0.20 {
			tt := (t - 0.15) / 0.05
			return 0.8 - tt*0.2
		}
		// 0.20 - 0.70: The Scoop (Concave)
		if t < 0.70 {
			tt := (t - 0.20) / 0.50
			// concave curve
			return 0.6 - math.Sin(tt*math.Pi)*0.3
		}
		// 0.70 - 0.85: Inner Bead (Convex)
		if t < 0.85 {
			tt := (t - 0.70) / 0.15
			return 0.6 + math.Sin(tt*math.Pi)*0.4
		}
		// 0.85 - 1.00: Step to picture
		tt := (t - 0.85) / 0.15
		return 0.6 * (1 - tt)
	}

	lx, ly, lz := -1.0, -1.0, 0.5
	ln := math.Sqrt(lx*lx + ly*ly + lz*lz)
	lx, ly, lz = lx/ln, ly/ln, lz/ln

	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			// Calculate distance to edge and gradient of distance
			d := x
			gx, gy := 1.0, 0.0
			if w-1-x < d {
				d = w - 1 - x
				gx, gy = -1.0, 0.0
			}
			if y < d {
				d = y
				gx, gy = 0.0, 1.0
			}
			if h-1-y < d {
				d = h - 1 - y
				gx, gy = 0.0, -1.0
			}

			if d >= bw {
				continue
			}

			t := float64(d) / float64(bw)

			// Numerical derivative
			z1 := getProfile(t)
			z2 := getProfile(t + 0.01)
			slope := (z2 - z1) / 0.01

			// Normal calc
			heightScale := float64(bw) * 0.5
			realSlope := slope * heightScale / float64(bw) // dz/dt * Zscale / (Dscale)

			nx := -realSlope * gx
			ny := -realSlope * gy
			nz := 1.0

			// Texture / Bump map
			noiseScale := 0.2
			n1 := math.Sin(float64(x)*0.4) * math.Cos(float64(y)*0.4)
			n2 := math.Cos(float64(x)*0.7 + float64(y)*0.7)
			nx += n1 * noiseScale
			ny += n2 * noiseScale

			nn := math.Sqrt(nx*nx + ny*ny + nz*nz)
			nx, ny, nz = nx/nn, ny/nn, nz/nn

			// Diffuse
			dot := nx*lx + ny*ly + nz*lz
			if dot < 0 {
				dot = 0
			}

			// Specular
			spec := 0.0
			refZ := 2*dot*nz - lz
			if refZ > 0 {
				spec = math.Pow(refZ, 20) // shininess
			}

			// Composite color
			// Ambient
			r := float64(baseColor.R) * 0.4
			g := float64(baseColor.G) * 0.4
			b := float64(baseColor.B) * 0.4

			// Diffuse
			r += float64(baseColor.R) * 0.6 * dot
			g += float64(baseColor.G) * 0.6 * dot
			b += float64(baseColor.B) * 0.6 * dot

			// Specular (white)
			r += 255 * spec * 0.4
			g += 255 * spec * 0.4
			b += 255 * spec * 0.4

			if r > 255 {
				r = 255
			}
			if g > 255 {
				g = 255
			}
			if b > 255 {
				b = 255
			}

			img.Set(x, y, color.RGBA{uint8(r), uint8(g), uint8(b), 255})
		}
	}
	return img, image.Rect(bw, bw, w-bw, h-bw), "gold"
}

func genSignConstruction(s int) (image.Image, image.Rectangle, string) {
	w, h := 96*s, 96*s
	orange := color.RGBA{255, 120, 0, 255}
	img := solid(w, h, orange)
	bw := 16 * s
	black := color.RGBA{0, 0, 0, 255}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if x < bw || x >= w-bw || y < bw || y >= h-bw {
				if (x+y)/(8*s)%2 == 0 {
					img.Set(x, y, black)
				}
			}
		}
	}
	rectHighlight(img, image.Rect(bw-s, bw-s, w-bw+s, bw), black)
	return img, image.Rect(bw, bw, w-bw, h-bw), "sign_construction"
}

func genChinaPattern(s int) (image.Image, image.Rectangle, string) {
	w, h := 128*s, 128*s
	img := solid(w, h, color.White)
	cobalt := color.RGBA{0, 71, 171, 255}

	drawQuarter := func(offsetX, offsetY int, flipX, flipY bool) {
		for y := 0; y < 48*s; y++ {
			for x := 0; x < 48*s; x++ {
				xf, yf := float64(x)/float64(s), float64(y)/float64(s)
				isBlue := false

				if x < 4*s || y < 4*s {
					if (x%(2*s) < s && y < 4*s) || (y%(2*s) < s && x < 4*s) {
						isBlue = true
					}
					if x < 2*s || y < 2*s {
						isBlue = true
					}
				}

				if x >= 4*s && y >= 4*s && x <= 44*s && y <= 44*s {
					gridX := math.Mod(xf, 8.0)
					gridY := math.Mod(yf, 8.0)

					if math.Abs(gridX+gridY-8.0) < 1.0 || math.Abs(gridX-gridY) < 1.0 {
						if int(xf+yf)%3 != 0 {
							isBlue = true
						}
					}

					distToCenter := math.Sqrt((xf-24.0)*(xf-24.0) + (yf-24.0)*(yf-24.0))
					if distToCenter < 12.0 {
						isBlue = false
						angle := math.Atan2(yf-24.0, xf-24.0)
						petals := math.Sin(angle*8) * 3.0
						if distToCenter < 8.0+petals {
							if distToCenter > 7.0+petals-1.5 {
								isBlue = true
							}
							if distToCenter < 4.0 {
								isBlue = true
							}
							if math.Abs(math.Mod(angle, math.Pi/4)) < 0.1 && distToCenter > 4.0 {
								isBlue = true
							}
						}
					}
				}

				if (x >= 44*s && x < 48*s) || (y >= 44*s && y < 48*s) {
					if x >= 45*s && x < 46*s || y >= 45*s && y < 46*s {
						isBlue = true
					}
					if x >= 47*s && x < 48*s || y >= 47*s && y < 48*s {
						isBlue = true
					}
				}

				if isBlue {
					cx, cy := x, y
					if flipX {
						cx = 48*s - 1 - x
					}
					if flipY {
						cy = 48*s - 1 - y
					}
					img.Set(offsetX+cx, offsetY+cy, cobalt)
				}
			}
		}
	}

	drawQuarter(0, 0, false, false)
	drawQuarter(w-48*s, 0, true, false)
	drawQuarter(0, h-48*s, false, true)
	drawQuarter(w-48*s, h-48*s, true, true)

	for i := 48 * s; i < w-48*s; i++ {
		for j := 0; j < 48*s; j++ {
			isBlue := false

			if j < 4*s {
				if j < 2*s {
					isBlue = true
				} else if i%(2*s) < s {
					isBlue = true
				}
			}

			if j >= 44*s {
				if j >= 45*s && j < 46*s {
					isBlue = true
				}
				if j >= 47*s && j < 48*s {
					isBlue = true
				}
			}

			if j >= 4*s && j < 44*s {
				jf := float64(j) / float64(s)
				ief := float64(i) / float64(s)

				gridX := math.Mod(ief, 8.0)
				gridY := math.Mod(jf, 8.0)

				if math.Abs(gridX+gridY-8.0) < 1.0 || math.Abs(gridX-gridY) < 1.0 {
					if int(ief+jf)%3 != 0 {
						isBlue = true
					}
				}

				distToMedallion := math.Mod(ief, 32.0)
				if distToMedallion > 16.0 {
					distToMedallion = 32.0 - distToMedallion
				}

				distToEdgeCenter := math.Abs(jf - 24.0)
				distToCenter := math.Sqrt(distToMedallion*distToMedallion + distToEdgeCenter*distToEdgeCenter)

				if distToCenter < 10.0 {
					isBlue = false
					dx := math.Mod(ief, 32.0)
					if dx > 16.0 {
						dx -= 32.0
					}
					dy := jf - 24.0

					angle := math.Atan2(dy, dx)
					petals := math.Sin(angle*8) * 2.0

					if distToCenter < 6.0+petals {
						if distToCenter > 5.0+petals-1.0 {
							isBlue = true
						}
						if distToCenter < 3.0 {
							isBlue = true
						}
					}
				}
			}

			if isBlue {
				img.Set(i, j, cobalt)
				img.Set(i, h-1-j, cobalt)
				img.Set(j, i, cobalt)
				img.Set(w-1-j, i, cobalt)
			}
		}
	}

	return img, image.Rect(48*s, 48*s, w-48*s, h-48*s), "china_pattern"
}

func genFutureWindow(s int) (image.Image, image.Rectangle, string) {
	w, h := 96*s, 96*s
	img := solid(w, h, color.RGBA{10, 10, 25, 240})
	cyan := color.RGBA{0, 255, 255, 255}

	borderThickness := 2 * s
	rectHighlight(img, image.Rect(0, 0, w, borderThickness), cyan)
	rectHighlight(img, image.Rect(0, h-borderThickness, w, h), cyan)
	rectHighlight(img, image.Rect(0, 0, borderThickness, h), cyan)
	rectHighlight(img, image.Rect(w-borderThickness, 0, w, h), cyan)

	iconSize := 12 * s
	padding := 2 * s
	marginRight := 4 * s
	marginTop := 4 * s

	for i := 0; i < 3; i++ {
		x := w - marginRight - (i+1)*(iconSize+padding)
		y := marginTop
		r := image.Rect(x, y, x+iconSize, y+iconSize)
		rectHighlight(img, r, cyan)

		inner := 2 * s
		switch i {
		case 0: // Close
			rectHighlight(img, r.Inset(inner), color.RGBA{255, 0, 0, 200})
		case 1: // Max
			rectHighlight(img, r.Inset(inner), color.RGBA{0, 0, 0, 255})
			rectHighlight(img, r.Inset(inner*2), cyan)
		default: // Min
			rectHighlight(img, image.Rect(x+inner, y+iconSize-2*inner, x+iconSize-inner, y+iconSize-inner), color.RGBA{0, 0, 0, 255})
		}
	}

	return img, image.Rect(12*s, 24*s, w-46*s, h-12*s), "window_future"
}

func genCheckers(s int) (image.Image, image.Rectangle, string) {
	sq := 8 * s
	w, h := sq*8, sq*8
	img := solid(w, h, color.White)
	black := color.RGBA{40, 40, 40, 255}
	red := color.RGBA{200, 40, 40, 255}
	lightRed := color.RGBA{255, 200, 200, 255}
	middleRect := image.Rect(sq*2, sq*2, sq*6, sq*6)

	for y := 0; y < h; y += sq {
		for x := 0; x < w; x += sq {
			isBlack := (x/sq+y/sq)%2 == 1
			var c color.Color = color.White

			inMiddle := x >= middleRect.Min.X && x < middleRect.Max.X && y >= middleRect.Min.Y && y < middleRect.Max.Y

			if inMiddle {
				if isBlack {
					c = red
				} else {
					c = lightRed
				}
			} else {
				if isBlack {
					c = black
				}
			}

			if c != color.White {
				rect(img, image.Rect(x, y, x+sq, y+sq), c)
			}
		}
	}
	return img, middleRect, "checkers"
}

func genDots(s int) (image.Image, image.Rectangle, string) {
	gridOuter := 16 * s
	gridInner := 8 * s
	w, h := gridOuter*4, gridOuter*4
	img := solid(w, h, color.White)
	outerColor := color.RGBA{0, 100, 255, 255}
	innerColor := color.RGBA{255, 100, 0, 255}
	middleRect := image.Rect(gridOuter, gridOuter, w-gridOuter, h-gridOuter)

	// Draw outer dots
	for y := gridOuter / 2; y < h; y += gridOuter {
		for x := gridOuter / 2; x < w; x += gridOuter {
			inMiddle := x >= middleRect.Min.X && x < middleRect.Max.X && y >= middleRect.Min.Y && y < middleRect.Max.Y
			if inMiddle {
				continue
			}
			for dy := -3 * s; dy <= 3*s; dy++ {
				for dx := -3 * s; dx <= 3*s; dx++ {
					if dx*dx+dy*dy <= 9*s*s {
						img.Set(x+dx, y+dy, outerColor)
					}
				}
			}
		}
	}

	// Draw inner dots
	for y := middleRect.Min.Y + gridInner/2; y < middleRect.Max.Y; y += gridInner {
		for x := middleRect.Min.X + gridInner/2; x < middleRect.Max.X; x += gridInner {
			for dy := -2 * s; dy <= 2*s; dy++ {
				for dx := -2 * s; dx <= 2*s; dx++ {
					if dx*dx+dy*dy <= 4*s*s {
						img.Set(x+dx, y+dy, innerColor)
					}
				}
			}
		}
	}

	return img, middleRect, "dots"
}

func genWin31(s int) (image.Image, image.Rectangle, string) {
	w, h := 96*s, 96*s
	img := image.NewRGBA(image.Rect(0, 0, w, h))

	blue := color.RGBA{0, 0, 170, 255}
	lightGrey := color.RGBA{192, 192, 192, 255}
	white := color.White
	black := color.Black

	border := 4 * s
	titleH := 19 * s

	rect(img, image.Rect(0, 0, w, h), lightGrey)

	// Outer black line
	rect(img, image.Rect(0, 0, w, 1*s), black)
	rect(img, image.Rect(0, 0, 1*s, h), black)
	rect(img, image.Rect(w-1*s, 0, w, h), black)
	rect(img, image.Rect(0, h-1*s, w, h), black)

	// Inner black line
	rect(img, image.Rect(border-1*s, border-1*s, w-border+1*s, border), black)
	rect(img, image.Rect(border-1*s, border-1*s, border, h-border+1*s), black)
	rect(img, image.Rect(w-border, border-1*s, w-border+1*s, h-border+1*s), black)
	rect(img, image.Rect(border-1*s, h-border, w-border+1*s, h-border+1*s), black)

	// Inner content area
	rect(img, image.Rect(border, border+titleH+1*s, w-border, h-border), white)

	// Separator under title
	rect(img, image.Rect(border, border+titleH, w-border, border+titleH+1*s), black)

	// Title bar area
	rect(img, image.Rect(border, border, w-border, border+titleH), blue)

	// Control menu
	btnW, btnH := 19*s, 19*s
	rect(img, image.Rect(border, border, border+btnW, border+btnH), lightGrey)
	rect(img, image.Rect(border+btnW-1*s, border, border+btnW, border+btnH), black) // right border

	// Control menu inset border
	rect(img, image.Rect(border, border, border+btnW, border+1*s), white)
	rect(img, image.Rect(border, border, border+1*s, border+btnH), white)
	rect(img, image.Rect(border+btnW-2*s, border+1*s, border+btnW-1*s, border+btnH), color.RGBA{128, 128, 128, 255})
	rect(img, image.Rect(border+1*s, border+btnH-1*s, border+btnW-1*s, border+btnH), color.RGBA{128, 128, 128, 255})

	// Control box dash
	dashW := 9 * s
	dashH := 3 * s
	dashX := border + (btnW-dashW)/2
	dashY := border + (btnH-dashH)/2
	rect(img, image.Rect(dashX, dashY, dashX+dashW, dashY+dashH), black)
	rect(img, image.Rect(dashX+1*s, dashY+1*s, dashX+dashW-1*s, dashY+dashH-1*s), white)

	// Max button
	maxX := w - border - btnW
	rect(img, image.Rect(maxX, border, maxX+btnW, border+btnH), lightGrey)
	rect(img, image.Rect(maxX, border, maxX+1*s, border+btnH), black) // left border

	// Insets for max btn
	rect(img, image.Rect(maxX+1*s, border, maxX+btnW, border+1*s), white)
	rect(img, image.Rect(maxX+1*s, border, maxX+2*s, border+btnH), white)
	rect(img, image.Rect(maxX+btnW-1*s, border+1*s, maxX+btnW, border+btnH), color.RGBA{128, 128, 128, 255})
	rect(img, image.Rect(maxX+1*s, border+btnH-1*s, maxX+btnW, border+btnH), color.RGBA{128, 128, 128, 255})

	// Min button
	minX := maxX - btnW
	rect(img, image.Rect(minX, border, minX+btnW, border+btnH), lightGrey)
	rect(img, image.Rect(minX, border, minX+1*s, border+btnH), black) // left border

	// Insets for min btn
	rect(img, image.Rect(minX+1*s, border, minX+btnW, border+1*s), white)
	rect(img, image.Rect(minX+1*s, border, minX+2*s, border+btnH), white)
	rect(img, image.Rect(minX+btnW-1*s, border+1*s, minX+btnW, border+btnH), color.RGBA{128, 128, 128, 255})
	rect(img, image.Rect(minX+1*s, border+btnH-1*s, minX+btnW, border+btnH), color.RGBA{128, 128, 128, 255})

	// Draw up arrow (max)
	drawUpArrow := func(cx, cy int) {
		rect(img, image.Rect(cx-3*s, cy+2*s, cx+4*s, cy+3*s), black)
		for i := 0; i < 4; i++ {
			rect(img, image.Rect(cx-i*s, cy-(3-i)*s, cx+(i+1)*s, cy-(3-i)*s+1*s), black)
		}
	}

	// Draw down arrow (min)
	drawDownArrow := func(cx, cy int) {
		rect(img, image.Rect(cx-3*s, cy-3*s, cx+4*s, cy-2*s), black)
		for i := 0; i < 4; i++ {
			rect(img, image.Rect(cx-i*s, cy+(3-i)*s, cx+(i+1)*s, cy+(3-i)*s+1*s), black)
		}
	}

	drawUpArrow(maxX+btnW/2, border+btnH/2)
	drawDownArrow(minX+btnW/2, border+btnH/2)

	// Ensure middle boundary is wide enough to not stretch buttons. Wait, stretching is bad if buttons are inside stretching area.
    // The middle rect is the stretch area. Buttons are at the corners (top left and top right).
    // border + btnW is where the left button ends. We need stretch area to be after this.
    // Let's set middle stretch area correctly.
    // X stretch: from `border + btnW + 2*s` to `minX - 2*s`
    // Y stretch: from `border + titleH + 2*s` to `h - border - 2*s`
    midStartX := border + btnW + 2*s
    midEndX := minX - 2*s
    if midEndX <= midStartX { midEndX = midStartX + 1*s } // fallback

	return img, image.Rect(midStartX, border+titleH+2*s, midEndX, h-border-2*s), "win31_like"
}

func genWin95Window(s int) (image.Image, image.Rectangle, string) {
	w, h := 96*s, 96*s
	img := image.NewRGBA(image.Rect(0, 0, w, h))

	face := color.RGBA{192, 192, 192, 255}
	white := color.White
	darkGrey := color.RGBA{128, 128, 128, 255}
	black := color.Black
	blue := color.RGBA{0, 0, 128, 255} // Win95 title bar blue

	titleH := 18 * s
	border := 4 * s // Win95 outer window border is typically 4px

	// Fill background
	rect(img, image.Rect(0, 0, w, h), face)

	// Window border 3D effect
	// 1. White top/left, black bottom/right (outermost bevel)
	rect(img, image.Rect(0, 0, w, 1*s), face) // Outermost face color line
	rect(img, image.Rect(0, 0, 1*s, h), face)
	rect(img, image.Rect(w-1*s, 0, w, h), black)
	rect(img, image.Rect(0, h-1*s, w, h), black)

	// 2. White top/left, dark grey bottom/right
	rect(img, image.Rect(1*s, 1*s, w-1*s, 2*s), white)
	rect(img, image.Rect(1*s, 1*s, 2*s, h-1*s), white)
	rect(img, image.Rect(w-2*s, 1*s, w-1*s, h-1*s), darkGrey)
	rect(img, image.Rect(1*s, h-2*s, w-1*s, h-1*s), darkGrey)

	// 3. Face color line (width of border - 3)
	rect(img, image.Rect(2*s, 2*s, w-2*s, 3*s), face)
	rect(img, image.Rect(2*s, 2*s, 3*s, h-2*s), face)
	rect(img, image.Rect(w-3*s, 2*s, w-2*s, h-2*s), face)
	rect(img, image.Rect(2*s, h-3*s, w-2*s, h-2*s), face)

	contentX, contentY := border, border+titleH+1*s

	// Title bar
	rect(img, image.Rect(border, border, w-border, border+titleH), blue)

	// Buttons (Close, Max, Min)
	btnW, btnH := 16*s, 14*s
	btnY := border + 2*s

	drawButton := func(x, y int) {
		rect(img, image.Rect(x, y, x+btnW, y+btnH), face)
		rect(img, image.Rect(x, y, x+btnW, y+1*s), white)
		rect(img, image.Rect(x, y, x+1*s, y+btnH), white)
		rect(img, image.Rect(x+btnW-1*s, y, x+btnW, y+btnH), black)
		rect(img, image.Rect(x, y+btnH-1*s, x+btnW, y+btnH), black)
		rect(img, image.Rect(x+btnW-2*s, y+1*s, x+btnW-1*s, y+btnH-1*s), darkGrey)
		rect(img, image.Rect(x+1*s, y+btnH-2*s, x+btnW-1*s, y+btnH-1*s), darkGrey)
	}

	// Close button
	closeX := w - border - 2*s - btnW
	drawButton(closeX, btnY)
	// Draw X
	for i := 0; i < 6; i++ {
		rect(img, image.Rect(closeX+4*s+i*s, btnY+4*s+i*s, closeX+5*s+i*s, btnY+5*s+i*s), black)
		rect(img, image.Rect(closeX+4*s+i*s, btnY+5*s+i*s, closeX+5*s+i*s, btnY+6*s+i*s), black)
		rect(img, image.Rect(closeX+9*s-i*s, btnY+4*s+i*s, closeX+10*s-i*s, btnY+5*s+i*s), black)
		rect(img, image.Rect(closeX+9*s-i*s, btnY+5*s+i*s, closeX+10*s-i*s, btnY+6*s+i*s), black)
	}

	// Max button
	maxX := closeX - btnW - 2*s
	drawButton(maxX, btnY)
	// Draw square
	rect(img, image.Rect(maxX+3*s, btnY+3*s, maxX+13*s, btnY+11*s), black)
	rect(img, image.Rect(maxX+4*s, btnY+5*s, maxX+12*s, btnY+10*s), face)
	rect(img, image.Rect(maxX+4*s, btnY+4*s, maxX+12*s, btnY+5*s), black) // thick top line

	// Min button
	minX := maxX - btnW
	drawButton(minX, btnY)
	// Draw line
	rect(img, image.Rect(minX+4*s, btnY+9*s, minX+10*s, btnY+11*s), black)

	// Draw Window icon placeholder (top left)
	iconX, iconY := border+2*s, border+2*s
	rect(img, image.Rect(iconX, iconY, iconX+14*s, iconY+14*s), face) // Simple grey square for icon
	rect(img, image.Rect(iconX+1*s, iconY+1*s, iconX+13*s, iconY+13*s), white)
	rect(img, image.Rect(iconX+2*s, iconY+2*s, iconX+12*s, iconY+12*s), darkGrey)

	// Client area (White background)
	rect(img, image.Rect(contentX, contentY, w-border, h-border), white)

	// Client area 3D sunken border
	rect(img, image.Rect(contentX-1*s, contentY-1*s, w-border+1*s, contentY), darkGrey)
	rect(img, image.Rect(contentX-1*s, contentY-1*s, contentX, h-border+1*s), darkGrey)
	rect(img, image.Rect(contentX-2*s, contentY-2*s, w-border+2*s, contentY-1*s), black)
	rect(img, image.Rect(contentX-2*s, contentY-2*s, contentX-1*s, h-border+2*s), black)

	rect(img, image.Rect(w-border, contentY-2*s, w-border+1*s, h-border+2*s), white)
	rect(img, image.Rect(contentX-2*s, h-border, w-border+1*s, h-border+1*s), white)
	rect(img, image.Rect(w-border+1*s, contentY-2*s, w-border+2*s, h-border+2*s), face)
	rect(img, image.Rect(contentX-2*s, h-border+1*s, w-border+2*s, h-border+2*s), face)

    // Calculate middle scaling rect correctly
    midStartX := iconX + 14*s + 2*s
    midEndX := minX - 2*s
    if midEndX <= midStartX { midEndX = midStartX + 1*s }

	return img, image.Rect(midStartX, contentY+2*s, midEndX, h-border-2*s), "win95_window"
}

func genWin95(s int) (image.Image, image.Rectangle, string) {
	w, h := 32*s, 32*s
	face := color.RGBA{192, 192, 192, 255}
	white := color.White
	darkGrey := color.RGBA{128, 128, 128, 255}
	black := color.Black

	img := solid(w, h, face)
	// Top & Left (White)
	rect(img, image.Rect(0, 0, w, s), white)
	rect(img, image.Rect(0, 0, s, h), white)

	// Bottom & Right (Black) - Outermost
	rect(img, image.Rect(w-s, 0, w, h), black)
	rect(img, image.Rect(0, h-s, w, h), black)

	// Bottom & Right (Dark Grey) - Inner
	rect(img, image.Rect(w-2*s, s, w-s, h-s), darkGrey)
	rect(img, image.Rect(s, h-2*s, w-s, h-s), darkGrey)

	return img, image.Rect(4*s, 4*s, w-4*s, h-4*s), "win95_like"
}

func genMacSystem3(s int) (image.Image, image.Rectangle, string) {
	w, h := 64*s, 64*s
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	white := color.RGBA{255, 255, 255, 255}
	black := color.RGBA{0, 0, 0, 255}

	draw.Draw(img, img.Bounds(), &image.Uniform{white}, image.Point{}, draw.Src)

	// Outline
	rect(img, image.Rect(0, 0, w, s), black)
	rect(img, image.Rect(0, h-s, w, h), black)
	rect(img, image.Rect(0, 0, s, h), black)
	rect(img, image.Rect(w-s, 0, w, h), black)

	// Title bar outline
	titleBarH := 19 * s
	rect(img, image.Rect(0, titleBarH, w, titleBarH+s), black)

	// Double line for title bar bottom
	rect(img, image.Rect(0, titleBarH+2*s, w, titleBarH+3*s), black)

	// Stripes in title bar
	// Start from y = 2*s, spacing 2*s
	for y := 2 * s; y < titleBarH-s; y += 2 * s {
		rect(img, image.Rect(s, y, w-s, y+s), black)
	}

	// White out center for title
	titleW := 24 * s
	rect(img, image.Rect(w/2-titleW/2, s, w/2+titleW/2, titleBarH), white)

	// Close box on the left
	cbSize := 13 * s
	cbX := 6 * s
	cbY := 3 * s

	// clear space for close box
	rect(img, image.Rect(cbX-2*s, s, cbX+cbSize+2*s, titleBarH), white)

	// Draw close box
	rect(img, image.Rect(cbX, cbY, cbX+cbSize, cbY+cbSize), white)
	rect(img, image.Rect(cbX, cbY, cbX+cbSize, cbY+s), black)               // top
	rect(img, image.Rect(cbX, cbY+cbSize-s, cbX+cbSize, cbY+cbSize), black) // bottom
	rect(img, image.Rect(cbX, cbY, cbX+s, cbY+cbSize), black)               // left
	rect(img, image.Rect(cbX+cbSize-s, cbY, cbX+cbSize, cbY+cbSize), black) // right

	// Inner square for close box
	rect(img, image.Rect(cbX+3*s, cbY+3*s, cbX+cbSize-3*s, cbY+cbSize-3*s), black)
	rect(img, image.Rect(cbX+4*s, cbY+4*s, cbX+cbSize-4*s, cbY+cbSize-4*s), white)

	// Scrollbar area
	sbW := 15 * s
	rect(img, image.Rect(w-sbW-s, titleBarH+3*s, w-sbW, h-sbW-s), black) // vertical scrollbar left line
	rect(img, image.Rect(s, h-sbW-s, w-sbW-s, h-sbW), black)             // horizontal scrollbar top line

	// Resize box at bottom right
	rbSize := 15 * s
	rbX := w - rbSize - s
	rbY := h - rbSize - s

	// clear area
	rect(img, image.Rect(rbX, rbY, w-s, h-s), white)

	// Draw lines to separate resize box
	rect(img, image.Rect(rbX, rbY, w-s, rbY+s), black) // top line of resize box
	rect(img, image.Rect(rbX, rbY, rbX+s, h-s), black) // left line of resize box

	// overlapping squares icon
	rect(img, image.Rect(rbX+3*s, rbY+3*s, rbX+10*s, rbY+10*s), black)
	rect(img, image.Rect(rbX+4*s, rbY+4*s, rbX+9*s, rbY+9*s), white)
	rect(img, image.Rect(rbX+5*s, rbY+5*s, rbX+12*s, rbY+12*s), white) // clear behind front square
	rect(img, image.Rect(rbX+6*s, rbY+6*s, rbX+13*s, rbY+13*s), black)
	rect(img, image.Rect(rbX+7*s, rbY+7*s, rbX+12*s, rbY+12*s), white)

	return img, image.Rect(2*s, titleBarH+3*s, w-sbW-s, h-sbW-s), "mac_system_3_like"
}

func genMacSystem9(s int) (image.Image, image.Rectangle, string) {
	w, h := 64*s, 64*s
	img := image.NewRGBA(image.Rect(0, 0, w, h))

	// Colors
	bg := color.RGBA{204, 204, 204, 255} // Light gray background
	frameDark := color.RGBA{85, 85, 85, 255}
	frameLight := color.RGBA{255, 255, 255, 255}
	titleBarTop := color.RGBA{221, 221, 221, 255}
	titleBarBot := color.RGBA{170, 170, 170, 255}
	black := color.RGBA{0, 0, 0, 255}
	white := color.RGBA{255, 255, 255, 255}

	draw.Draw(img, img.Bounds(), &image.Uniform{bg}, image.Point{}, draw.Src)

	// Outline
	rect(img, image.Rect(0, 0, w, s), frameDark)   // top
	rect(img, image.Rect(0, 0, s, h), frameDark)   // left
	rect(img, image.Rect(w-s, 0, w, h), frameDark) // right
	rect(img, image.Rect(0, h-s, w, h), frameDark) // bottom

	// Inner highlight
	rect(img, image.Rect(s, s, w-s, 2*s), frameLight)
	rect(img, image.Rect(s, s, 2*s, h-s), frameLight)

	// Title bar
	titleBarH := 20 * s

	// gradient in title bar
	for y := 2 * s; y < titleBarH; y++ {
		c := color.RGBA{
			R: uint8(float64(titleBarTop.R) + float64(titleBarBot.R-titleBarTop.R)*float64(y-2*s)/float64(titleBarH-2*s)),
			G: uint8(float64(titleBarTop.G) + float64(titleBarBot.G-titleBarTop.G)*float64(y-2*s)/float64(titleBarH-2*s)),
			B: uint8(float64(titleBarTop.B) + float64(titleBarBot.B-titleBarTop.B)*float64(y-2*s)/float64(titleBarH-2*s)),
			A: 255,
		}
		rect(img, image.Rect(2*s, y, w-2*s, y+1), c)
	}

	// Title bar bottom line
	rect(img, image.Rect(0, titleBarH, w, titleBarH+s), frameDark)
	rect(img, image.Rect(0, titleBarH+s, w, titleBarH+2*s), black) // inner shadow for content area

	// Stripes in title bar
	for y := 5 * s; y < titleBarH-3*s; y += 2 * s {
		rect(img, image.Rect(3*s, y, w-3*s, y+s), frameDark)
		rect(img, image.Rect(3*s, y+s, w-3*s, y+2*s), frameLight)
	}

	// Close box on the left
	cbSize := 12 * s
	cbX := 5 * s
	cbY := 3 * s

	// clear space for close box
	rect(img, image.Rect(cbX-2*s, 2*s, cbX+cbSize+2*s, titleBarH), bg)

	// Draw close box
	rect(img, image.Rect(cbX, cbY, cbX+cbSize, cbY+cbSize), bg)
	rect(img, image.Rect(cbX, cbY, cbX+cbSize, cbY+s), frameDark)                                              // top
	rect(img, image.Rect(cbX, cbY+cbSize-s, cbX+cbSize, cbY+cbSize), frameDark)                                // bottom
	rect(img, image.Rect(cbX, cbY, cbX+s, cbY+cbSize), frameDark)                                              // left
	rect(img, image.Rect(cbX+cbSize-s, cbY, cbX+cbSize, cbY+cbSize), frameDark)                                // right
	rect(img, image.Rect(cbX+s, cbY+s, cbX+cbSize-s, cbY+2*s), frameLight)                                     // inner top highlight
	rect(img, image.Rect(cbX+s, cbY+s, cbX+2*s, cbY+cbSize-s), frameLight)                                     // inner left highlight
	rect(img, image.Rect(cbX+cbSize-2*s, cbY+2*s, cbX+cbSize-s, cbY+cbSize-s), color.RGBA{153, 153, 153, 255}) // inner right shadow
	rect(img, image.Rect(cbX+2*s, cbY+cbSize-2*s, cbX+cbSize-s, cbY+cbSize-s), color.RGBA{153, 153, 153, 255}) // inner bottom shadow

	// Collapse box on the right
	colX := w - 17*s
	colY := 3 * s
	rect(img, image.Rect(colX-2*s, 2*s, colX+cbSize+2*s, titleBarH), bg)

	// Draw collapse box
	rect(img, image.Rect(colX, colY, colX+cbSize, colY+cbSize), bg)
	rect(img, image.Rect(colX, colY, colX+cbSize, colY+s), frameDark)
	rect(img, image.Rect(colX, colY+cbSize-s, colX+cbSize, colY+cbSize), frameDark)
	rect(img, image.Rect(colX, colY, colX+s, colY+cbSize), frameDark)
	rect(img, image.Rect(colX+cbSize-s, colY, colX+cbSize, colY+cbSize), frameDark)
	rect(img, image.Rect(colX+s, colY+s, colX+cbSize-s, colY+2*s), frameLight)
	rect(img, image.Rect(colX+s, colY+s, colX+2*s, colY+cbSize-s), frameLight)
	rect(img, image.Rect(colX+cbSize-2*s, colY+2*s, colX+cbSize-s, colY+cbSize-s), color.RGBA{153, 153, 153, 255}) // inner right shadow
	rect(img, image.Rect(colX+2*s, colY+cbSize-2*s, colX+cbSize-s, colY+cbSize-s), color.RGBA{153, 153, 153, 255}) // inner bottom shadow

	// Inner line for collapse box
	rect(img, image.Rect(colX+3*s, colY+5*s, colX+cbSize-3*s, colY+6*s), frameDark)
	rect(img, image.Rect(colX+3*s, colY+6*s, colX+cbSize-3*s, colY+7*s), frameLight)

	// Scrollbar area
	rect(img, image.Rect(w-16*s, titleBarH+s, w-s, h-16*s), color.RGBA{238, 238, 238, 255})
	rect(img, image.Rect(w-16*s, titleBarH+s, w-15*s, h-16*s), frameDark) // scrollbar left border
	rect(img, image.Rect(w-15*s, titleBarH+s, w-13*s, h-16*s), white)     // scrollbar highlight

	rect(img, image.Rect(s, h-16*s, w-s, h-s), color.RGBA{238, 238, 238, 255})
	rect(img, image.Rect(s, h-16*s, w-s, h-15*s), frameDark) // scrollbar top border
	rect(img, image.Rect(s, h-15*s, w-15*s, h-13*s), white)  // scrollbar highlight

	// Resize handle
	rhX := w - 16*s
	rhY := h - 16*s

	// Draw lines to separate resize box
	rect(img, image.Rect(rhX, rhY, w-s, h-s), bg)
	rect(img, image.Rect(rhX, rhY, w-s, rhY+s), frameDark)        // top line of resize box
	rect(img, image.Rect(rhX, rhY, rhX+s, h-s), frameDark)        // left line of resize box
	rect(img, image.Rect(rhX+s, rhY+s, w-s, rhY+2*s), frameLight) // top line of resize box
	rect(img, image.Rect(rhX+s, rhY+s, rhX+2*s, h-s), frameLight) // left line of resize box

	// diagonal lines for resize
	for i := 0; i < 3; i++ {
		offset := (4 + i*4) * s
		for j := 0; j < 15*s-offset; j++ {
			x := rhX + offset + j
			y := h - s - j
			if x < w-s && y > rhY+s {
				rect(img, image.Rect(x, y, x+s, y+s), frameDark)
				rect(img, image.Rect(x+s, y, x+2*s, y+s), frameLight)
			}
		}
	}

	// Content area
	rect(img, image.Rect(2*s, titleBarH+s, w-16*s, h-16*s), white)
	rect(img, image.Rect(2*s, titleBarH+s, w-16*s, titleBarH+2*s), black) // inner top shadow
	rect(img, image.Rect(2*s, titleBarH+s, 3*s, h-16*s), black)           // inner left shadow

	return img, image.Rect(3*s, titleBarH+3*s, w-17*s, h-17*s), "mac_system_9_like"
}

func genMacOSX(s int) (image.Image, image.Rectangle, string) {
	width := 64 * s
	height := 64 * s
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	draw.Draw(img, img.Bounds(), &image.Uniform{color.Transparent}, image.Point{}, draw.Src)

	titleBarStart := color.RGBA{235, 235, 235, 255}
	titleBarEnd := color.RGBA{210, 210, 210, 255}
	borderColor := color.RGBA{180, 180, 180, 255}

	middle := image.Rect(54*s, 24*s, width-4*s, height-4*s)
	cornerRadius := 8 * s
	smallRad := 4 * s

	// Draw Title Bar Background
	for y := 0; y < 24*s; y++ {
		f := float64(y) / float64(24*s)
		c := interpolate(titleBarStart, titleBarEnd, f)
		rect(img, image.Rect(0, y, width, y+1), c)
	}

	// Draw Window Body Background (White)
	rect(img, image.Rect(0, 24*s, width, height), color.White)

	// Masking out the corners
	for y := 0; y < cornerRadius; y++ {
		for x := 0; x < cornerRadius; x++ {
			dx := cornerRadius - 1 - x
			dy := cornerRadius - 1 - y
			if dx*dx+dy*dy >= cornerRadius*cornerRadius {
				img.Set(x, y, color.Transparent)
			}
		}
	}
	for y := 0; y < cornerRadius; y++ {
		for x := 0; x < cornerRadius; x++ {
			dx := x
			dy := cornerRadius - 1 - y
			if dx*dx+dy*dy >= cornerRadius*cornerRadius {
				img.Set(width-cornerRadius+x, y, color.Transparent)
			}
		}
	}
	for y := 0; y < smallRad; y++ {
		for x := 0; x < smallRad; x++ {
			dx := smallRad - 1 - x
			dy := y
			if dx*dx+dy*dy >= smallRad*smallRad {
				img.Set(x, height-smallRad+y, color.Transparent)
			}
		}
	}
	for y := 0; y < smallRad; y++ {
		for x := 0; x < smallRad; x++ {
			dx := x
			dy := y
			if dx*dx+dy*dy >= smallRad*smallRad {
				img.Set(width-smallRad+x, height-smallRad+y, color.Transparent)
			}
		}
	}

	addBorder(img, borderColor)

	btnY := 12 * s
	btnRad := 5 * s
	gap := 8 * s
	startX := 10 * s
	red := color.RGBA{255, 95, 87, 255}
	yellow := color.RGBA{255, 189, 46, 255}
	green := color.RGBA{40, 201, 64, 255}

	drawCircle(img, startX, btnY, btnRad, red)
	drawCircle(img, startX+gap+2*btnRad, btnY, btnRad, yellow)
	drawCircle(img, startX+2*gap+4*btnRad, btnY, btnRad, green)

	return img, middle, "macosx_like"
}

func genMWM(s int) (image.Image, image.Rectangle, string) {
	w, h := 96*s, 64*s
	bg := color.RGBA{180, 180, 180, 255}
	img := solid(w, h, bg)
	white := color.White
	black := color.Black
	darkGray := color.RGBA{85, 85, 85, 255}

	fw := 5 * s

	rect(img, image.Rect(0, 0, w, s), white)
	rect(img, image.Rect(0, 0, s, h), white)
	rect(img, image.Rect(w-s, 0, w, h), black)
	rect(img, image.Rect(0, h-s, w, h), black)
	rect(img, image.Rect(w-2*s, s, w-s, h-s), darkGray)
	rect(img, image.Rect(s, h-2*s, w-s, h-s), darkGray)

	rect(img, image.Rect(fw-s, fw-s, w-fw+s, fw), darkGray)
	rect(img, image.Rect(fw-s, fw-s, fw, h-fw+s), darkGray)
	rect(img, image.Rect(fw-s, fw-s, w-fw, fw), black)
	rect(img, image.Rect(fw-s, fw-s, fw, h-fw), black)

	rect(img, image.Rect(w-fw, fw-s, w-fw+s, h-fw+s), white)
	rect(img, image.Rect(fw-s, h-fw, w-fw+s, h-fw+s), white)

	rect(img, image.Rect(fw-s, 0, fw, fw-s), black)
	rect(img, image.Rect(fw, s, fw+s, fw-s), white)
	rect(img, image.Rect(0, fw-s, fw-s, fw), black)
	rect(img, image.Rect(s, fw, fw-s, fw+s), white)

	rect(img, image.Rect(w-fw, 0, w-fw+s, fw-s), black)
	rect(img, image.Rect(w-fw+s, s, w-fw+2*s, fw-s), white)
	rect(img, image.Rect(w-fw+s, fw-s, w, fw), black)
	rect(img, image.Rect(w-fw+s, fw, w-s, fw+s), white)

	rect(img, image.Rect(0, h-fw, fw-s, h-fw+s), black)
	rect(img, image.Rect(s, h-fw+s, fw-s, h-fw+2*s), white)
	rect(img, image.Rect(fw-s, h-fw+s, fw, h), black)
	rect(img, image.Rect(fw, h-fw+s, fw+s, h-s), white)

	rect(img, image.Rect(w-fw+s, h-fw, w, h-fw+s), black)
	rect(img, image.Rect(w-fw+s, h-fw+s, w-s, h-fw+2*s), white)
	rect(img, image.Rect(w-fw, h-fw+s, w-fw+s, h), black)
	rect(img, image.Rect(w-fw+s, h-fw+s, w-fw+2*s, h-s), white)

	th := 18 * s

	rect(img, image.Rect(fw, fw+th-2*s, w-fw, fw+th-s), darkGray)
	rect(img, image.Rect(fw, fw+th-2*s, w-fw, fw+th-s), black)
	rect(img, image.Rect(fw, fw+th-s, w-fw, fw+th), white)

	bh := th - 6*s
	bw := bh + 2*s

	bx := fw + 2*s
	by := fw + 2*s
	rect(img, image.Rect(bx, by, bx+bw, by+bh), bg)
	rect(img, image.Rect(bx, by, bx+bw, by+s), white)
	rect(img, image.Rect(bx, by, bx+s, by+bh), white)
	rect(img, image.Rect(bx+bw-s, by, bx+bw, by+bh), black)
	rect(img, image.Rect(bx, by+bh-s, bx+bw, by+bh), black)
	rect(img, image.Rect(bx+bw-2*s, by+s, bx+bw-s, by+bh-s), darkGray)
	rect(img, image.Rect(bx+s, by+bh-2*s, bx+bw-s, by+bh-s), darkGray)

	rect(img, image.Rect(bx+3*s, by+bh/2-s, bx+bw-3*s, by+bh/2+s), darkGray)
	rect(img, image.Rect(bx+3*s, by+bh/2-s, bx+bw-3*s, by+bh/2+s), black)
	rect(img, image.Rect(bx+3*s, by+bh/2+s, bx+bw-3*s, by+bh/2+2*s), white)

	bx2 := w - fw - 2*s - bw
	rect(img, image.Rect(bx2, by, bx2+bw, by+bh), bg)
	rect(img, image.Rect(bx2, by, bx2+bw, by+s), white)
	rect(img, image.Rect(bx2, by, bx2+s, by+bh), white)
	rect(img, image.Rect(bx2+bw-s, by, bx2+bw, by+bh), black)
	rect(img, image.Rect(bx2, by+bh-s, bx2+bw, by+bh), black)
	rect(img, image.Rect(bx2+bw-2*s, by+s, bx2+bw-s, by+bh-s), darkGray)
	rect(img, image.Rect(bx2+s, by+bh-2*s, bx2+bw-s, by+bh-s), darkGray)

	rect(img, image.Rect(bx2+3*s, by+3*s, bx2+bw-3*s, by+bh-3*s), black)
	rect(img, image.Rect(bx2+3*s, by+bh-3*s, bx2+bw-3*s, by+bh-2*s), white)
	rect(img, image.Rect(bx2+bw-3*s, by+3*s, bx2+bw-2*s, by+bh-2*s), white)
	rect(img, image.Rect(bx2+4*s, by+4*s, bx2+bw-4*s, by+bh-4*s), bg)

	bx3 := bx2 - bw + s
	rect(img, image.Rect(bx3, by, bx3+bw, by+bh), bg)
	rect(img, image.Rect(bx3, by, bx3+bw, by+s), white)
	rect(img, image.Rect(bx3, by, bx3+s, by+bh), white)
	rect(img, image.Rect(bx3+bw-s, by, bx3+bw, by+bh), black)
	rect(img, image.Rect(bx3, by+bh-s, bx3+bw, by+bh), black)
	rect(img, image.Rect(bx3+bw-2*s, by+s, bx3+bw-s, by+bh-s), darkGray)
	rect(img, image.Rect(bx3+s, by+bh-2*s, bx3+bw-s, by+bh-s), darkGray)

	rect(img, image.Rect(bx3+bw/2-s, by+bh/2-s, bx3+bw/2+s, by+bh/2+s), black)
	rect(img, image.Rect(bx3+bw/2-s, by+bh/2+s, bx3+bw/2+s, by+bh/2+2*s), white)
	rect(img, image.Rect(bx3+bw/2+s, by+bh/2-s, bx3+bw/2+2*s, by+bh/2+2*s), white)

	mid := image.Rect(26*s, fw+th+6*s, w-36*s, h-fw-6*s)
	return img, mid, "mwm_like"
}

func genNeXT(s int) (image.Image, image.Rectangle, string) {
	w, h := 64*s, 64*s

	black := color.RGBA{0, 0, 0, 255}
	darkGray := color.RGBA{85, 85, 85, 255}
	lightGray := color.RGBA{170, 170, 170, 255}
	white := color.RGBA{255, 255, 255, 255}

	img := solid(w, h, lightGray)

	rect(img, image.Rect(0, 0, w, s), black)   // Top
	rect(img, image.Rect(0, 0, s, h), black)   // Left
	rect(img, image.Rect(w-s, 0, w, h), black) // Right
	rect(img, image.Rect(0, h-s, w, h), black) // Bottom

	rect(img, image.Rect(s, s, w-s, 2*s), white)
	rect(img, image.Rect(s, s, 2*s, h-s), white)
	rect(img, image.Rect(w-2*s, s, w-s, h-s), darkGray)
	rect(img, image.Rect(s, h-2*s, w-s, h-s), darkGray)

	titleHeight := 14 * s
	rect(img, image.Rect(2*s, 2*s, w-2*s, 2*s+titleHeight), black)

	marginLeft := 6 * s
	marginRight := 6 * s
	marginBottom := 6 * s
	marginTop := 2*s + titleHeight + 4*s

	rect(img, image.Rect(marginLeft, marginTop, w-marginRight, marginTop+s), darkGray)
	rect(img, image.Rect(marginLeft, marginTop, marginLeft+s, h-marginBottom), darkGray)
	rect(img, image.Rect(w-marginRight-s, marginTop, w-marginRight, h-marginBottom), white)
	rect(img, image.Rect(marginLeft, h-marginBottom-s, w-marginRight, h-marginBottom), white)

	rect(img, image.Rect(marginLeft+s, marginTop+s, w-marginRight-s, marginTop+2*s), black)
	rect(img, image.Rect(marginLeft+s, marginTop+s, marginLeft+2*s, h-marginBottom-s), black)
	rect(img, image.Rect(w-marginRight-2*s, marginTop+s, w-marginRight-s, h-marginBottom-s), black)
	rect(img, image.Rect(marginLeft+s, h-marginBottom-2*s, w-marginRight-s, h-marginBottom-s), black)

	btnSize := 12 * s
	btnMarginY := 2*s + (titleHeight - btnSize) / 2

	closeX := 2*s + 2*s
	rect(img, image.Rect(closeX, btnMarginY, closeX+btnSize, btnMarginY+btnSize), lightGray)
	rect(img, image.Rect(closeX, btnMarginY, closeX+btnSize, btnMarginY+s), white)
	rect(img, image.Rect(closeX, btnMarginY, closeX+s, btnMarginY+btnSize), white)
	rect(img, image.Rect(closeX+btnSize-s, btnMarginY, closeX+btnSize, btnMarginY+btnSize), darkGray)
	rect(img, image.Rect(closeX, btnMarginY+btnSize-s, closeX+btnSize, btnMarginY+btnSize), darkGray)

	rect(img, image.Rect(closeX+btnSize-2*s, btnMarginY+s, closeX+btnSize-s, btnMarginY+btnSize-s), black)
	rect(img, image.Rect(closeX+s, btnMarginY+btnSize-2*s, closeX+btnSize-s, btnMarginY+btnSize-s), black)

	ixSize := 6 * s
	ixX := closeX + (btnSize - ixSize)/2
	ixY := btnMarginY + (btnSize - ixSize)/2

	for i := 0; i < ixSize; i++ {
		rect(img, image.Rect(ixX+i, ixY+i, ixX+i+s, ixY+i+s), black)
		rect(img, image.Rect(ixX+ixSize-s-i, ixY+i, ixX+ixSize-i, ixY+i+s), black)
	}

	miniX := w - 2*s - 2*s - btnSize
	rect(img, image.Rect(miniX, btnMarginY, miniX+btnSize, btnMarginY+btnSize), lightGray)
	rect(img, image.Rect(miniX, btnMarginY, miniX+btnSize, btnMarginY+s), white)
	rect(img, image.Rect(miniX, btnMarginY, miniX+s, btnMarginY+btnSize), white)
	rect(img, image.Rect(miniX+btnSize-s, btnMarginY, miniX+btnSize, btnMarginY+btnSize), darkGray)
	rect(img, image.Rect(miniX, btnMarginY+btnSize-s, miniX+btnSize, btnMarginY+btnSize), darkGray)

	rect(img, image.Rect(miniX+btnSize-2*s, btnMarginY+s, miniX+btnSize-s, btnMarginY+btnSize-s), black)
	rect(img, image.Rect(miniX+s, btnMarginY+btnSize-2*s, miniX+btnSize-s, btnMarginY+btnSize-s), black)

	rect(img, image.Rect(miniX+3*s, btnMarginY+3*s, miniX+btnSize-3*s, btnMarginY+btnSize-3*s), darkGray)
	rect(img, image.Rect(miniX+3*s, btnMarginY+3*s, miniX+btnSize-3*s, btnMarginY+3*s+s), black)
	rect(img, image.Rect(miniX+3*s, btnMarginY+3*s, miniX+3*s+s, btnMarginY+btnSize-3*s), black)
	rect(img, image.Rect(miniX+btnSize-3*s-s, btnMarginY+3*s, miniX+btnSize-3*s, btnMarginY+btnSize-3*s), white)
	rect(img, image.Rect(miniX+3*s, btnMarginY+btnSize-3*s-s, miniX+btnSize-3*s, btnMarginY+btnSize-3*s), white)
	rect(img, image.Rect(miniX+4*s, btnMarginY+4*s, miniX+btnSize-4*s, btnMarginY+btnSize-4*s), white)

	return img, image.Rect(18*s, marginTop+2*s, w-18*s, h-marginBottom-2*s), "next_like"
}

func genBeOS(s int) (image.Image, image.Rectangle, string) {
	w, h := 80*s, 64*s // Wider frame to fit the tab within left stretch margin
	img := image.NewRGBA(image.Rect(0, 0, w, h))

	yellow := color.RGBA{255, 203, 0, 255}
	lightYellow := color.RGBA{255, 240, 150, 255}
	darkYellow := color.RGBA{200, 160, 0, 255}

	gray := color.RGBA{216, 216, 216, 255}
	lightGray := color.RGBA{255, 255, 255, 255}
	darkerGray := color.RGBA{152, 152, 152, 255}
	darkestGray := color.RGBA{96, 96, 96, 255}
	black := color.RGBA{0, 0, 0, 255}

	topH := 21 * s // Title bar height
	botH := 12 * s // Bottom border

	// BeOS Tab (Title Bar)
	tabW := 45 * s

	leftW := tabW + 5*s // 50 * s - The left non-stretching margin contains the whole tab.
	rightW := 15 * s    // Right border needs to hold the resize handle safely.

	borderW := 5 * s // Actual window border width

	// 1. Fill entire frame with transparent first
	rect(img, image.Rect(0, 0, w, h), color.RGBA{0, 0, 0, 0})

	// Frame background (the gray part)
	rect(img, image.Rect(0, topH, w, h), gray)

	// Outer black border (sides and bottom)
	rect(img, image.Rect(0, topH, 1*s, h), black)
	rect(img, image.Rect(w-1*s, topH, w, h), black)
	rect(img, image.Rect(0, h-1*s, w, h), black)

	// 3D effect on window borders
	// Outer highlights and shadows (just inside the black border)
	rect(img, image.Rect(1*s, topH, 2*s, h-1*s), lightGray)
	rect(img, image.Rect(1*s, h-2*s, w-1*s, h-1*s), darkerGray)
	rect(img, image.Rect(w-2*s, topH, w-1*s, h-1*s), darkerGray)

	// Inner highlights and shadows (just outside the content area)
	rect(img, image.Rect(borderW-2*s, topH, borderW-1*s, h-botH), darkestGray)
	rect(img, image.Rect(borderW-1*s, h-botH+1*s, w-borderW+1*s, h-botH+2*s), lightGray)
	rect(img, image.Rect(w-borderW+1*s, topH, w-borderW+2*s, h-botH), lightGray)

	// Inner black border around the content area
	rect(img, image.Rect(borderW-1*s, topH, borderW, h-botH+1*s), black)
	rect(img, image.Rect(w-borderW, topH, w-borderW+1*s, h-botH+1*s), black)
	rect(img, image.Rect(borderW-1*s, h-botH, w-borderW+1*s, h-botH+1*s), black)
	rect(img, image.Rect(0, topH, w, topH+1*s), black)

	// Tab Background
	rect(img, image.Rect(0, 0, tabW, topH), yellow)

	// Tab outer borders (black)
	rect(img, image.Rect(0, 0, tabW, 1*s), black)
	rect(img, image.Rect(0, 0, 1*s, topH), black)
	rect(img, image.Rect(tabW-1*s, 0, tabW, topH), black)

	// Tab 3D
	rect(img, image.Rect(1*s, 1*s, tabW-1*s, 2*s), lightYellow)      // Top highlight
	rect(img, image.Rect(1*s, 1*s, 2*s, topH), lightYellow)          // Left highlight
	rect(img, image.Rect(tabW-2*s, 1*s, tabW-1*s, topH), darkYellow) // Right shadow

	// Close button (Left side of tab)
	closeBtnSize := 9 * s
	closeBtnX := 5 * s
	closeBtnY := 6 * s
	rect(img, image.Rect(closeBtnX, closeBtnY, closeBtnX+closeBtnSize, closeBtnY+closeBtnSize), gray)
	rect(img, image.Rect(closeBtnX, closeBtnY, closeBtnX+closeBtnSize, closeBtnY+1*s), lightGray)
	rect(img, image.Rect(closeBtnX, closeBtnY, closeBtnX+1*s, closeBtnY+closeBtnSize), lightGray)
	rect(img, image.Rect(closeBtnX, closeBtnY+closeBtnSize-1*s, closeBtnX+closeBtnSize, closeBtnY+closeBtnSize), darkerGray)
	rect(img, image.Rect(closeBtnX+closeBtnSize-1*s, closeBtnY, closeBtnX+closeBtnSize, closeBtnY+closeBtnSize), darkerGray)
	// Outer border for close button
	rect(img, image.Rect(closeBtnX-1*s, closeBtnY-1*s, closeBtnX+closeBtnSize+1*s, closeBtnY), black)
	rect(img, image.Rect(closeBtnX-1*s, closeBtnY+closeBtnSize, closeBtnX+closeBtnSize+1*s, closeBtnY+closeBtnSize+1*s), black)
	rect(img, image.Rect(closeBtnX-1*s, closeBtnY-1*s, closeBtnX, closeBtnY+closeBtnSize+1*s), black)
	rect(img, image.Rect(closeBtnX+closeBtnSize, closeBtnY-1*s, closeBtnX+closeBtnSize+1*s, closeBtnY+closeBtnSize+1*s), black)

	// Zoom button (Right side of tab)
	zoomBtnSize := 9 * s
	zoomBtnX := tabW - 5*s - zoomBtnSize
	zoomBtnY := 6 * s
	rect(img, image.Rect(zoomBtnX, zoomBtnY, zoomBtnX+zoomBtnSize, zoomBtnY+zoomBtnSize), gray)
	rect(img, image.Rect(zoomBtnX, zoomBtnY, zoomBtnX+zoomBtnSize, zoomBtnY+1*s), lightGray)
	rect(img, image.Rect(zoomBtnX, zoomBtnY, zoomBtnX+1*s, zoomBtnY+zoomBtnSize), lightGray)
	rect(img, image.Rect(zoomBtnX, zoomBtnY+zoomBtnSize-1*s, zoomBtnX+zoomBtnSize, zoomBtnY+zoomBtnSize), darkerGray)
	rect(img, image.Rect(zoomBtnX+zoomBtnSize-1*s, zoomBtnY, zoomBtnX+zoomBtnSize, zoomBtnY+zoomBtnSize), darkerGray)
	// Outer border for zoom button
	rect(img, image.Rect(zoomBtnX-1*s, zoomBtnY-1*s, zoomBtnX+zoomBtnSize+1*s, zoomBtnY), black)
	rect(img, image.Rect(zoomBtnX-1*s, zoomBtnY+zoomBtnSize, zoomBtnX+zoomBtnSize+1*s, zoomBtnY+zoomBtnSize+1*s), black)
	rect(img, image.Rect(zoomBtnX-1*s, zoomBtnY-1*s, zoomBtnX, zoomBtnY+zoomBtnSize+1*s), black)
	rect(img, image.Rect(zoomBtnX+zoomBtnSize, zoomBtnY-1*s, zoomBtnX+zoomBtnSize+1*s, zoomBtnY+zoomBtnSize+1*s), black)

	// To make it look more like BeOS, there is a resize handle in the bottom right corner
	// Draw dots/lines for resize handle
	rect(img, image.Rect(w-11*s, h-4*s, w-10*s, h-3*s), darkestGray)
	rect(img, image.Rect(w-9*s, h-4*s, w-8*s, h-3*s), darkestGray)
	rect(img, image.Rect(w-7*s, h-4*s, w-6*s, h-3*s), darkestGray)
	rect(img, image.Rect(w-5*s, h-4*s, w-4*s, h-3*s), darkestGray)

	rect(img, image.Rect(w-9*s, h-6*s, w-8*s, h-5*s), darkestGray)
	rect(img, image.Rect(w-7*s, h-6*s, w-6*s, h-5*s), darkestGray)
	rect(img, image.Rect(w-5*s, h-6*s, w-4*s, h-5*s), darkestGray)

	rect(img, image.Rect(w-7*s, h-8*s, w-6*s, h-7*s), darkestGray)
	rect(img, image.Rect(w-5*s, h-8*s, w-4*s, h-7*s), darkestGray)

	rect(img, image.Rect(w-5*s, h-10*s, w-4*s, h-9*s), darkestGray)

	return img, image.Rect(leftW, topH+1*s, w-rightW, h-botH), "beos_like"
}

func genAmiga(s int) (image.Image, image.Rectangle, string) {
	w, h := 64*s, 64*s
	img := image.NewRGBA(image.Rect(0, 0, w, h))

	blue := color.RGBA{0, 85, 170, 255}
	white := color.RGBA{255, 255, 255, 255}
	black := color.RGBA{0, 0, 0, 255}

	topH := 11 * s
	botH := 3 * s
	leftW := 4 * s
	rightW := 4 * s

	rect(img, image.Rect(0, 0, w, 1*s), black)
	rect(img, image.Rect(0, 0, 1*s, h), black)
	rect(img, image.Rect(w-1*s, 0, w, h), black)
	rect(img, image.Rect(0, h-1*s, w, h), black)

	rect(img, image.Rect(1*s, 1*s, w-1*s, topH), white)
	rect(img, image.Rect(1*s, 1*s, leftW, h-1*s), white)
	rect(img, image.Rect(w-rightW, 1*s, w-1*s, h-1*s), white)
	rect(img, image.Rect(1*s, h-botH, w-1*s, h-1*s), white)

	rect(img, image.Rect(leftW-1*s, topH-1*s, w-rightW+1*s, topH), black)
	rect(img, image.Rect(leftW-1*s, topH, leftW, h-botH+1*s), black)
	rect(img, image.Rect(w-rightW, topH, w-rightW+1*s, h-botH+1*s), black)
	rect(img, image.Rect(leftW-1*s, h-botH, w-rightW+1*s, h-botH+1*s), black)

	stripeY1 := 2 * s
	stripeY2 := 5 * s
	stripeY3 := 8 * s
	stripeH := 1 * s

	gadgetSize := 11 * s
	stripesStartX := 1*s + gadgetSize + 2*s
	stripesEndX := w - 1*s - gadgetSize*2 - 2*s

	rect(img, image.Rect(stripesStartX, stripeY1, stripesEndX, stripeY1+stripeH), blue)
	rect(img, image.Rect(stripesStartX, stripeY2, stripesEndX, stripeY2+stripeH), blue)
	rect(img, image.Rect(stripesStartX, stripeY3, stripesEndX, stripeY3+stripeH), blue)

	drawGadget := func(gx, gy int) {
		rect(img, image.Rect(gx, gy, gx+gadgetSize, gy+topH-1*s), white)
		rect(img, image.Rect(gx+1*s, gy+1*s, gx+gadgetSize-1*s, gy+topH-2*s), black)
		rect(img, image.Rect(gx+2*s, gy+2*s, gx+gadgetSize-2*s, gy+topH-3*s), white)
		rect(img, image.Rect(gx+3*s, gy+3*s, gx+gadgetSize-3*s, gy+topH-4*s), black)
		rect(img, image.Rect(gx+4*s, gy+4*s, gx+gadgetSize-4*s, gy+topH-5*s), white)
	}

	g1X := 1 * s
	g2X := w - 1*s - gadgetSize
	g3X := g2X - gadgetSize + 1*s
	gY := 1 * s

	drawGadget(g1X, gY)
	drawGadget(g3X, gY)
	drawGadget(g2X, gY)

	rect(img, image.Rect(w-rightW-4*s, h-botH, w-1*s, h-1*s), white)
	rect(img, image.Rect(w-rightW-4*s, h-botH, w-rightW-3*s, h-1*s), black)
	rect(img, image.Rect(w-rightW-1*s, h-botH-4*s, w-1*s, h-botH-3*s), black)

	return img, image.Rect(20*s, 13*s, w-24*s, h-7*s), "amiga_like"
}

func buildRetroWindow(s int, buttons string, name string) (image.Image, image.Rectangle, string) {
	w, h := 96*s, 96*s
	img := image.NewRGBA(image.Rect(0, 0, w, h))

	face := color.RGBA{192, 192, 192, 255}
	white := color.White
	darkGrey := color.RGBA{128, 128, 128, 255}
	black := color.Black
	blue := color.RGBA{0, 0, 128, 255} // Win95 title bar blue

	titleH := 18 * s
	border := 4 * s // Win95 outer window border is typically 4px

	// Fill background
	rect(img, image.Rect(0, 0, w, h), face)

	// Window border 3D effect
	// 1. White top/left, black bottom/right (outermost bevel)
	rect(img, image.Rect(0, 0, w, 1*s), face) // Outermost face color line
	rect(img, image.Rect(0, 0, 1*s, h), face)
	rect(img, image.Rect(w-1*s, 0, w, h), black)
	rect(img, image.Rect(0, h-1*s, w, h), black)

	// 2. White top/left, dark grey bottom/right
	rect(img, image.Rect(1*s, 1*s, w-1*s, 2*s), white)
	rect(img, image.Rect(1*s, 1*s, 2*s, h-1*s), white)
	rect(img, image.Rect(w-2*s, 1*s, w-1*s, h-1*s), darkGrey)
	rect(img, image.Rect(1*s, h-2*s, w-1*s, h-1*s), darkGrey)

	// 3. Face color line (width of border - 3)
	rect(img, image.Rect(2*s, 2*s, w-2*s, 3*s), face)
	rect(img, image.Rect(2*s, 2*s, 3*s, h-2*s), face)
	rect(img, image.Rect(w-3*s, 2*s, w-2*s, h-2*s), face)
	rect(img, image.Rect(2*s, h-3*s, w-2*s, h-2*s), face)

	contentX, contentY := border, border+titleH+1*s

	// Title bar
	rect(img, image.Rect(border, border, w-border, border+titleH), blue)

	// Buttons (Close, Max, Min)
	btnW, btnH := 16*s, 14*s
	btnY := border + 2*s

	drawButton := func(x, y int) {
		rect(img, image.Rect(x, y, x+btnW, y+btnH), face)
		rect(img, image.Rect(x, y, x+btnW, y+1*s), white)
		rect(img, image.Rect(x, y, x+1*s, y+btnH), white)
		rect(img, image.Rect(x+btnW-1*s, y, x+btnW, y+btnH), black)
		rect(img, image.Rect(x, y+btnH-1*s, x+btnW, y+btnH), black)
		rect(img, image.Rect(x+btnW-2*s, y+1*s, x+btnW-1*s, y+btnH-1*s), darkGrey)
		rect(img, image.Rect(x+1*s, y+btnH-2*s, x+btnW-1*s, y+btnH-1*s), darkGrey)
	}

	// Close button
	closeX := w - border - 2*s - btnW
	if buttons == "MinimizeMaximizeClose" || buttons == "CloseOnly" {
		drawButton(closeX, btnY)
		// Draw X
		for i := 0; i < 6; i++ {
			rect(img, image.Rect(closeX+4*s+i*s, btnY+4*s+i*s, closeX+5*s+i*s, btnY+5*s+i*s), black)
			rect(img, image.Rect(closeX+4*s+i*s, btnY+5*s+i*s, closeX+5*s+i*s, btnY+6*s+i*s), black)
			rect(img, image.Rect(closeX+9*s-i*s, btnY+4*s+i*s, closeX+10*s-i*s, btnY+5*s+i*s), black)
			rect(img, image.Rect(closeX+9*s-i*s, btnY+5*s+i*s, closeX+10*s-i*s, btnY+6*s+i*s), black)
		}
	}

	maxX := closeX - btnW - 2*s
	minX := maxX - btnW
	if buttons == "MinimizeMaximizeClose" {
		// Max button
		drawButton(maxX, btnY)
		// Draw square
		rect(img, image.Rect(maxX+3*s, btnY+3*s, maxX+13*s, btnY+11*s), black)
		rect(img, image.Rect(maxX+4*s, btnY+5*s, maxX+12*s, btnY+10*s), face)
		rect(img, image.Rect(maxX+4*s, btnY+4*s, maxX+12*s, btnY+5*s), black) // thick top line

		// Min button
		drawButton(minX, btnY)
		// Draw line
		rect(img, image.Rect(minX+4*s, btnY+9*s, minX+10*s, btnY+11*s), black)
	}

	// Draw Window icon placeholder (top left)
	iconX, iconY := border+2*s, border+2*s
	rect(img, image.Rect(iconX, iconY, iconX+14*s, iconY+14*s), face) // Simple grey square for icon
	rect(img, image.Rect(iconX+1*s, iconY+1*s, iconX+13*s, iconY+13*s), white)
	rect(img, image.Rect(iconX+2*s, iconY+2*s, iconX+12*s, iconY+12*s), darkGrey)

	// Client area (White background)
	rect(img, image.Rect(contentX, contentY, w-border, h-border), white)

	// Client area 3D sunken border
	rect(img, image.Rect(contentX-1*s, contentY-1*s, w-border+1*s, contentY), darkGrey)
	rect(img, image.Rect(contentX-1*s, contentY-1*s, contentX, h-border+1*s), darkGrey)
	rect(img, image.Rect(contentX-2*s, contentY-2*s, w-border+2*s, contentY-1*s), black)
	rect(img, image.Rect(contentX-2*s, contentY-2*s, contentX-1*s, h-border+2*s), black)

	rect(img, image.Rect(w-border, contentY-2*s, w-border+1*s, h-border+2*s), white)
	rect(img, image.Rect(contentX-2*s, h-border, w-border+1*s, h-border+1*s), white)
	rect(img, image.Rect(w-border+1*s, contentY-2*s, w-border+2*s, h-border+2*s), face)
	rect(img, image.Rect(contentX-2*s, h-border+1*s, w-border+2*s, h-border+2*s), face)

    // Calculate middle scaling rect correctly
    midStartX := iconX + 14*s + 2*s
	midEndX := closeX - 2*s
	if buttons == "MinimizeMaximizeClose" {
	midEndX = minX - 2*s
	}
    if midEndX <= midStartX { midEndX = midStartX + 1*s }

	return img, image.Rect(midStartX, contentY+2*s, midEndX, h-border-2*s), name
}

func genRetroWindow(s int) (image.Image, image.Rectangle, string) {
	return buildRetroWindow(s, "MinimizeMaximizeClose", "window_retro")
}

func genRetroWindowCloseOnly(s int) (image.Image, image.Rectangle, string) {
	return buildRetroWindow(s, "CloseOnly", "window_retro_close_only")
}

func genRetroWindowMinimizeMaximizeClose(s int) (image.Image, image.Rectangle, string) {
	return buildRetroWindow(s, "MinimizeMaximizeClose", "window_retro_min_max_close")
}


func genPaperWindow(s int) (image.Image, image.Rectangle, string) {
	w, h := 64*s, 64*s
	img := solid(w, h, color.Transparent)

	paperColor := color.RGBA{255, 253, 240, 255}

	// Top border
	rect(img, image.Rect(0, 0, w-4*s, 16*s), paperColor)
	// Left border
	rect(img, image.Rect(0, 16*s, 8*s, h-4*s), paperColor)
	// Right border
	rect(img, image.Rect(w-12*s, 16*s, w-4*s, h-4*s), paperColor)
	// Bottom border
	rect(img, image.Rect(8*s, h-12*s, w-12*s, h-4*s), paperColor)

	return img, image.Rect(8*s, 16*s, w-12*s, h-12*s), "window_paper"
}

// House Window Frame
func genHouseWindow(s int) (image.Image, image.Rectangle, string) {
	w, h := 96*s, 96*s
	img := image.NewRGBA(image.Rect(0, 0, w, h))

	// White PVC/wood color
	frameColor := color.RGBA{245, 245, 245, 255}
	frameDark := color.RGBA{170, 170, 170, 255}
	frameShadow := color.RGBA{110, 110, 110, 255}
	frameHighlight := color.RGBA{255, 255, 255, 255}

	// Glass color
	glassColor := color.RGBA{160, 210, 230, 120}

	outerBorder := 10 * s
	sillH := 16 * s
	innerBorder := 6 * s

	// Fill with transparent
	draw.Draw(img, img.Bounds(), &image.Uniform{color.Transparent}, image.Point{}, draw.Src)

	// Outer frame base
	rect(img, image.Rect(0, 0, w, h-sillH), frameColor)

	// Draw sill (bottom)
	rect(img, image.Rect(0, h-sillH, w, h), frameColor)
	// Sill shadow and highlight
	rect(img, image.Rect(0, h-sillH, w, h-sillH+1*s), frameHighlight)
	rect(img, image.Rect(0, h-1*s, w, h), frameShadow)
	// Sill overhang shadow
	rect(img, image.Rect(0, h-sillH+1*s, w, h-sillH+3*s), frameDark)

	// Frame bevels
	// Left
	rect(img, image.Rect(0, 0, 1*s, h-sillH), frameHighlight)
	// Right
	rect(img, image.Rect(w-1*s, 0, w, h-sillH), frameShadow)
	// Top
	rect(img, image.Rect(0, 0, w, 1*s), frameHighlight)

	// Inner window sash (the part holding the glass)
	sashRect := image.Rect(outerBorder, outerBorder, w-outerBorder, h-sillH-outerBorder/2)
	rect(img, sashRect, frameColor)

	// Sash bevels (inner edge of the outer frame)
    rect(img, image.Rect(sashRect.Min.X-1*s, sashRect.Min.Y-1*s, sashRect.Max.X+1*s, sashRect.Min.Y), frameShadow) // Top inner
    rect(img, image.Rect(sashRect.Min.X-1*s, sashRect.Min.Y-1*s, sashRect.Min.X, sashRect.Max.Y+1*s), frameShadow) // Left inner
    rect(img, image.Rect(sashRect.Max.X, sashRect.Min.Y-1*s, sashRect.Max.X+1*s, sashRect.Max.Y+1*s), frameHighlight) // Right inner
    rect(img, image.Rect(sashRect.Min.X-1*s, sashRect.Max.Y, sashRect.Max.X+1*s, sashRect.Max.Y+1*s), frameHighlight) // Bottom inner

    // Mitre joints for outer frame inner bevels
    for i := 0; i < 1*s; i++ {
        img.Set(sashRect.Min.X-1-i, sashRect.Min.Y-1-i, frameShadow)
        img.Set(sashRect.Max.X+i, sashRect.Min.Y-1-i, frameShadow)
        img.Set(sashRect.Min.X-1-i, sashRect.Max.Y+i, frameShadow)
        img.Set(sashRect.Max.X+i, sashRect.Max.Y+i, frameHighlight)
    }

	glassRect := image.Rect(sashRect.Min.X+innerBorder, sashRect.Min.Y+innerBorder, sashRect.Max.X-innerBorder, sashRect.Max.Y-innerBorder)

    // Sash bevels (outer edge of the inner sash)
    rect(img, image.Rect(sashRect.Min.X, sashRect.Min.Y, sashRect.Max.X, sashRect.Min.Y+1*s), frameHighlight)
    rect(img, image.Rect(sashRect.Min.X, sashRect.Min.Y, sashRect.Min.X+1*s, sashRect.Max.Y), frameHighlight)
    rect(img, image.Rect(sashRect.Max.X-1*s, sashRect.Min.Y, sashRect.Max.X, sashRect.Max.Y), frameShadow)
    rect(img, image.Rect(sashRect.Min.X, sashRect.Max.Y-1*s, sashRect.Max.X, sashRect.Max.Y), frameShadow)

    // Fix Mitre for sash outer bevels
    for i := 0; i < 1*s; i++ {
        img.Set(sashRect.Max.X-1-i, sashRect.Min.Y+i, frameHighlight)
        img.Set(sashRect.Min.X+i, sashRect.Max.Y-1-i, frameHighlight)
    }

    // Sash bevels (inner edge near glass)
    rect(img, image.Rect(glassRect.Min.X-1*s, glassRect.Min.Y-1*s, glassRect.Max.X+1*s, glassRect.Min.Y), frameShadow)
    rect(img, image.Rect(glassRect.Min.X-1*s, glassRect.Min.Y-1*s, glassRect.Min.X, glassRect.Max.Y+1*s), frameShadow)
    rect(img, image.Rect(glassRect.Max.X, glassRect.Min.Y-1*s, glassRect.Max.X+1*s, glassRect.Max.Y+1*s), frameHighlight)
    rect(img, image.Rect(glassRect.Min.X-1*s, glassRect.Max.Y, glassRect.Max.X+1*s, glassRect.Max.Y+1*s), frameHighlight)

    // Mitre for glass inner bevels
    for i := 0; i < 1*s; i++ {
        img.Set(glassRect.Max.X+i, glassRect.Min.Y-1-i, frameShadow)
        img.Set(glassRect.Min.X-1-i, glassRect.Max.Y+i, frameShadow)
    }


	// Inner most shadow around glass
	rect(img, image.Rect(glassRect.Min.X-1*s, glassRect.Min.Y-1*s, glassRect.Max.X+1*s, glassRect.Max.Y+1*s), color.RGBA{40, 40, 40, 200})

	// Fill glass
	rect(img, glassRect, glassColor)

	// Add glare to glass
	for y := glassRect.Min.Y; y < glassRect.Max.Y; y++ {
		for x := glassRect.Min.X; x < glassRect.Max.X; x++ {
			// Diagonal stripe
			d := x - y
			if d > -8*s && d < 8*s {
				draw.Draw(img, image.Rect(x, y, x+1, y+1), &image.Uniform{color.RGBA{255, 255, 255, 80}}, image.Point{}, draw.Over)
			}
			if d > 16*s && d < 20*s {
				draw.Draw(img, image.Rect(x, y, x+1, y+1), &image.Uniform{color.RGBA{255, 255, 255, 40}}, image.Point{}, draw.Over)
			}
		}
	}

	return img, glassRect, "window_house"
}

// WindowGlass aero style
func genGlassWindow(s int) (image.Image, image.Rectangle, string) {
	w, h := 96*s, 96*s
	img := image.NewRGBA(image.Rect(0, 0, w, h))

	// Base aero color (transparent blue/cyan tint)
	glassBase := color.RGBA{190, 220, 230, 150} // Lighter, more transparent base

	rect(img, img.Bounds(), glassBase)

	titleH := 24 * s
	border := 6 * s
	borderL := 6 * s
	borderR := 6 * s

	// Outer border lines
	outerDark := color.RGBA{80, 80, 80, 200}
	outerLight := color.RGBA{255, 255, 255, 220}

	// 1px outer dark border
	drawHLine(img, 0, w, 0, outerDark)
	drawHLine(img, 0, w, h-1, outerDark)
	drawVLine(img, 0, 0, h, outerDark)
	drawVLine(img, w-1, 0, h, outerDark)

	// 1px inner light border
	drawHLine(img, 1, w-1, 1, outerLight)
	drawHLine(img, 1, w-1, h-2, outerLight)
	drawVLine(img, 1, 1, h-1, outerLight)
	drawVLine(img, w-2, 1, h-1, outerLight)

	// Top titlebar reflection
	for y := 2; y < titleH; y++ {
		alpha := 180 - uint8(y*180/titleH) // Stronger white reflection fading out
		rectHighlightOver(img, image.Rect(2, y, w-2, y+1), color.RGBA{255, 255, 255, alpha})
	}

	// Bottom reflection
	for y := h - border; y < h-2; y++ {
		alpha := uint8((y - (h - border)) * 120 / border)
		rectHighlightOver(img, image.Rect(2, y, w-2, y+1), color.RGBA{255, 255, 255, alpha})
	}

	// Side reflections
	for x := 2; x < borderL; x++ {
		alpha := 80 - uint8((x-2)*80/(borderL-2))
		rectHighlightOver(img, image.Rect(x, 2, x+1, h-2), color.RGBA{255, 255, 255, alpha})
	}
	for x := w - borderR; x < w-2; x++ {
		alpha := uint8((x - (w - borderR)) * 80 / (borderR-2))
		rectHighlightOver(img, image.Rect(x, 2, x+1, h-2), color.RGBA{255, 255, 255, alpha})
	}

	// Inner content area
	contentRect := image.Rect(borderL, titleH, w-borderR, h-border)
	innerDark := color.RGBA{100, 100, 100, 180}

	// Inner dark border around content
	drawHLine(img, contentRect.Min.X-1, contentRect.Max.X, contentRect.Min.Y-1, innerDark)
	drawHLine(img, contentRect.Min.X-1, contentRect.Max.X, contentRect.Max.Y, innerDark)
	drawVLine(img, contentRect.Min.X-1, contentRect.Min.Y-1, contentRect.Max.Y, innerDark)
	drawVLine(img, contentRect.Max.X, contentRect.Min.Y-1, contentRect.Max.Y+1, innerDark)

	// Light border inside the content border
	drawHLine(img, contentRect.Min.X, contentRect.Max.X, contentRect.Min.Y, outerLight)
	drawHLine(img, contentRect.Min.X, contentRect.Max.X, contentRect.Max.Y-1, outerLight)
	drawVLine(img, contentRect.Min.X, contentRect.Min.Y, contentRect.Max.Y, outerLight)
	drawVLine(img, contentRect.Max.X-1, contentRect.Min.Y, contentRect.Max.Y, outerLight)

	// Middle
	contentRect2 := image.Rect(contentRect.Min.X+1, contentRect.Min.Y+1, contentRect.Max.X-1, contentRect.Max.Y-1)
	rect(img, contentRect2, color.Transparent)

	// Windows 7 style close, max, min buttons
	btnW, btnH := 20*s, 9*s
	btnY := 0 // Windows aero buttons are flush with the top
	padding := 3 * s

	closeX := w - padding - btnW - 1*s

	drawButton := func(x int, baseColor color.RGBA, glowColor color.RGBA, isClose bool) {
		btnImg := image.NewRGBA(image.Rect(0, 0, btnW, btnH))

		btnBase := image.NewRGBA(btnImg.Bounds())
		draw.Draw(btnBase, btnBase.Bounds(), &image.Uniform{baseColor}, image.Point{}, draw.Src)
		draw.Draw(btnBase, image.Rect(0, btnH/2, btnW, btnH), &image.Uniform{glowColor}, image.Point{}, draw.Over)

		drawHLine(btnBase, 0, btnW, btnH-1, color.RGBA{0, 0, 0, 80})   // dark bottom edge
		drawVLine(btnBase, 0, 0, btnH, color.RGBA{255, 255, 255, 100}) // bright left edge
		if isClose {
			drawVLine(btnBase, btnW-1, 0, btnH, color.RGBA{255, 255, 255, 100}) // close button has light right edge too
		} else {
			drawVLine(btnBase, btnW-1, 0, btnH, color.RGBA{0, 0, 0, 80}) // dark right edge for others
		}

		// We use Over to draw the button image over the glass frame.
		draw.Draw(img, image.Rect(x, btnY, x+btnW, btnY+btnH), btnBase, image.Point{}, draw.Over)
	}

	drawButton(closeX, color.RGBA{180, 50, 50, 150}, color.RGBA{255, 120, 120, 100}, true)

	maxX := closeX - btnW - 1*s
	drawButton(maxX, color.RGBA{130, 150, 170, 150}, color.RGBA{255, 255, 255, 100}, false)

	minX := maxX - btnW - 1*s
	drawButton(minX, color.RGBA{130, 150, 170, 150}, color.RGBA{255, 255, 255, 100}, false)

	// Add icon symbols
	// Close (X)
	cx, cy := closeX+btnW/2, btnY+btnH/2
	for i := -2 * s; i <= 2*s; i++ {
		if i == 0 {
			continue
		}
		rectHighlightOver(img, image.Rect(cx+i, cy+i, cx+i+1, cy+i+1), color.RGBA{255, 255, 255, 255})
		rectHighlightOver(img, image.Rect(cx+i, cy-i, cx+i+1, cy-i+1), color.RGBA{255, 255, 255, 255})
	}
	rectHighlightOver(img, image.Rect(cx, cy, cx+1, cy+1), color.RGBA{255, 255, 255, 255})

	// Max (Square)
	mx, my := maxX+btnW/2, btnY+btnH/2
	rectHighlightOver(img, image.Rect(mx-2*s, my-2*s, mx+2*s, my-2*s+1), color.RGBA{255, 255, 255, 255})
	rectHighlightOver(img, image.Rect(mx-2*s, my+2*s, mx+2*s, my+2*s+1), color.RGBA{255, 255, 255, 255})
	rectHighlightOver(img, image.Rect(mx-2*s, my-2*s, mx-2*s+1, my+2*s+1), color.RGBA{255, 255, 255, 255})
	rectHighlightOver(img, image.Rect(mx+2*s, my-2*s, mx+2*s+1, my+2*s+1), color.RGBA{255, 255, 255, 255})

	// Min (Line)
	mnx, mny := minX+btnW/2, btnY+btnH/2
	rectHighlightOver(img, image.Rect(mnx-2*s, mny+1*s, mnx+2*s, mny+2*s), color.RGBA{255, 255, 255, 255})

	// Rounded corners
	cr := 4 * s
	for y := 0; y < cr; y++ {
		for x := 0; x < cr; x++ {
			dx, dy := x-cr, y-cr
			if dx*dx+dy*dy > cr*cr {
				img.Set(x, y, color.Transparent)
				img.Set(w-1-x, y, color.Transparent)
				img.Set(x, h-1-y, color.Transparent)
				img.Set(w-1-x, h-1-y, color.Transparent)
			}
		}
	}

	// Smooth the outer dark line on rounded corners
	// Top-left
	img.Set(cr, 1, outerDark)
	img.Set(1, cr, outerDark)
	// Top-right
	img.Set(w-cr-1, 1, outerDark)
	img.Set(w-2, cr, outerDark)
	// Bottom-left
	img.Set(1, h-cr-1, outerDark)
	img.Set(cr, h-2, outerDark)
	// Bottom-right
	img.Set(w-cr-1, h-2, outerDark)
	img.Set(w-2, h-cr-1, outerDark)

	// Smooth outer dark corner slightly more (just 1 pixel diag)
	img.Set(cr-1, 2, outerDark)
	img.Set(2, cr-1, outerDark)
	img.Set(w-cr, 2, outerDark)
	img.Set(w-3, cr-1, outerDark)
	img.Set(2, h-cr, outerDark)
	img.Set(cr-1, h-3, outerDark)
	img.Set(w-cr, h-3, outerDark)
	img.Set(w-3, h-cr, outerDark)

	return img, contentRect, "window_glass"
}

func genMetal(s int) (image.Image, image.Rectangle, string) {
	w, h := 96*s, 96*s
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	bw := 16 * s

	baseColor := color.RGBA{190, 192, 195, 255} // Aluminum/Silver

	// Profile function: a simple angled bevel with a flat top
	getProfile := func(t float64) float64 {
		if t < 0.0 {
			return 0.0
		}
		if t > 1.0 {
			return 0.0
		}
		// 0.0 - 0.2: outer bevel
		if t < 0.2 {
			return t * 2.0
		}
		// 0.2 - 0.8: flat top
		if t < 0.8 {
			return 0.4
		}
		// 0.8 - 1.0: inner bevel
		return (1.0 - t) * 2.0
	}

	lx, ly, lz := -1.0, -1.0, 1.0
	ln := math.Sqrt(lx*lx + ly*ly + lz*lz)
	lx, ly, lz = lx/ln, ly/ln, lz/ln

	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			// Calculate distance to edge and gradient of distance
			d := x
			gx, gy := 1.0, 0.0
			if w-1-x < d {
				d = w - 1 - x
				gx, gy = -1.0, 0.0
			}
			if y < d {
				d = y
				gx, gy = 0.0, 1.0
			}
			if h-1-y < d {
				d = h - 1 - y
				gx, gy = 0.0, -1.0
			}

			if d >= bw {
				// Draw Picture inside the frame (Middle)
				// Normalized coordinates inside the picture
				nx := float64(x-bw) / float64(w-2*bw)
				ny := float64(y-bw) / float64(h-2*bw)

				var c color.RGBA
				if ny > 0.6 {
					// Grass
					c = color.RGBA{34, 139, 34, 255}
				} else {
					// Sky
					// Gradient from light blue to dark blue
					c = color.RGBA{
						uint8(135 + 120*ny),
						uint8(206 + 49*ny),
						uint8(235 + 20*ny),
						255,
					}

					// Sun
					dx := nx - 0.8
					dy := ny - 0.2
					if math.Sqrt(dx*dx+dy*dy) < 0.15 {
						c = color.RGBA{255, 215, 0, 255}
					}

					// Mountains
					// Simple sine wave mountains
					mount1 := 0.45 + 0.1*math.Sin(nx*math.Pi*2)
					mount2 := 0.5 + 0.15*math.Sin(nx*math.Pi*3+1.0)

					if ny > mount1 && ny <= 0.6 {
						c = color.RGBA{105, 105, 105, 255} // Dark gray mountain
					}
					if ny > mount2 && ny < mount1 && ny <= 0.6 {
						c = color.RGBA{128, 128, 128, 255} // Lighter gray mountain
					}
				}
				img.Set(x, y, c)
				continue
			}

			t := float64(d) / float64(bw)

			// Numerical derivative
			z1 := getProfile(t)
			z2 := getProfile(t + 0.01)
			slope := (z2 - z1) / 0.01

			// Normal calc
			heightScale := float64(bw) * 0.3
			realSlope := slope * heightScale / float64(bw)

			nx := -realSlope * gx
			ny := -realSlope * gy
			nz := 1.0

			// Brushed metal texture (noise along the frame direction)
			// If gx != 0, it's a vertical border, so we want horizontal brushing (or parallel to edge)
			noise := 0.0
			if gx != 0 {
				noise = math.Sin(float64(y)*0.8) * math.Cos(float64(y)*0.3)
			} else {
				noise = math.Sin(float64(x)*0.8) * math.Cos(float64(x)*0.3)
			}
			// Add a bit of random noise
			noise += (float64((x*123+y*321)%100)/100.0 - 0.5) * 0.5

			nx += noise * 0.1
			ny += noise * 0.1

			nn := math.Sqrt(nx*nx + ny*ny + nz*nz)
			nx, ny, nz = nx/nn, ny/nn, nz/nn

			// Diffuse
			dot := nx*lx + ny*ly + nz*lz
			if dot < 0 {
				dot = 0
			}

			// Specular
			spec := 0.0
			refZ := 2*dot*nz - lz
			if refZ > 0 {
				spec = math.Pow(refZ, 10) // shininess
			}

			// Composite color
			r := float64(baseColor.R) * 0.3
			g := float64(baseColor.G) * 0.3
			b := float64(baseColor.B) * 0.3

			r += float64(baseColor.R) * 0.7 * dot
			g += float64(baseColor.G) * 0.7 * dot
			b += float64(baseColor.B) * 0.7 * dot

			r += 255.0 * spec * 0.5
			g += 255.0 * spec * 0.5
			b += 255.0 * spec * 0.5

			if r > 255 {
				r = 255
			}
			if g > 255 {
				g = 255
			}
			if b > 255 {
				b = 255
			}

			img.Set(x, y, color.RGBA{uint8(r), uint8(g), uint8(b), 255})
		}
	}
	return img, image.Rect(bw, bw, w-bw, h-bw), "metal"
}

func genRidge(s int) (image.Image, image.Rectangle, string) {
	w, h := 48*s, 48*s
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	bw := 8 * s

	baseColor := color.RGBA{190, 192, 195, 255}

	getProfile := func(t float64) float64 {
		if t < 0.0 {
			return 0.0
		}
		if t > 1.0 {
			return 0.0
		}
		// A triangle profile with a flat top
		// 0 - 0.4: up
		// 0.4 - 0.6: flat
		// 0.6 - 1.0: down
		if t < 0.4 {
			return t * 2.5
		}
		if t > 0.6 {
			return (1.0 - t) * 2.5
		}
		return 1.0
	}

	lx, ly, lz := -1.0, -1.0, 1.5
	ln := math.Sqrt(lx*lx + ly*ly + lz*lz)
	lx, ly, lz = lx/ln, ly/ln, lz/ln

	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			dx := x
			if w-1-x < dx {
				dx = w - 1 - x
			}
			dy := y
			if h-1-y < dy {
				dy = h - 1 - y
			}

			if dx >= bw && dy >= bw {
				continue
			}

			d := dx
			if dy < d {
				d = dy
			}

			t := float64(d) / float64(bw)

			// Numerical gradient of t (distance to outer edge)
			d_px := x + 1
			if w-1-(x+1) < d_px {
				d_px = w - 1 - (x + 1)
			}
			d_px_y := dy
			d1 := d_px
			if d_px_y < d1 {
				d1 = d_px_y
			}
			tx := float64(d1) / float64(bw)

			d_py := y + 1
			if h-1-(y+1) < d_py {
				d_py = h - 1 - (y + 1)
			}
			d_py_x := dx
			d2 := d_py_x
			if d_py < d2 {
				d2 = d_py
			}
			ty := float64(d2) / float64(bw)

			z0 := getProfile(t)
			zx := getProfile(tx)
			zy := getProfile(ty)

			nx := z0 - zx
			ny := z0 - zy
			nz := 0.2 // depth scalar

			nn := math.Sqrt(nx*nx + ny*ny + nz*nz)
			if nn > 0 {
				nx, ny, nz = nx/nn, ny/nn, nz/nn
			}

			dot := nx*lx + ny*ly + nz*lz
			if dot < 0 {
				dot = 0
			}

			spec := 0.0
			refZ := 2*dot*nz - lz
			if refZ > 0 {
				spec = math.Pow(refZ, 15)
			}

			r := float64(baseColor.R) * 0.4
			g := float64(baseColor.G) * 0.4
			b := float64(baseColor.B) * 0.4

			r += float64(baseColor.R) * 0.6 * dot
			g += float64(baseColor.G) * 0.6 * dot
			b += float64(baseColor.B) * 0.6 * dot

			r += 255.0 * spec * 0.3
			g += 255.0 * spec * 0.3
			b += 255.0 * spec * 0.3

			if r > 255 { r = 255 }
			if g > 255 { g = 255 }
			if b > 255 { b = 255 }

			img.Set(x, y, color.RGBA{uint8(r), uint8(g), uint8(b), 255})
		}
	}
	return img, image.Rect(8*s, 8*s, w-8*s, h-8*s), "ridge"
}

func genHearts(s int) (image.Image, image.Rectangle, string) {
	w, h := 64*s, 64*s
	img := solid(w, h, color.RGBA{255, 240, 245, 255})
	red := color.RGBA{220, 20, 60, 255}
	drawHeart := func(cx, cy, size int) {
		scale := 1.4
		for y := -size; y <= size; y++ {
			for x := -size; x <= size; x++ {
				xf, yf := float64(x)/float64(size)*scale, float64(y)/float64(size)*scale
				u := xf*xf + yf*yf - 1
				if u*u*u-xf*xf*yf*yf*yf <= 0 {
					img.Set(cx+x, cy-y, red)
				}
			}
		}
	}
	off := 8 * s
	drawHeart(off, off, 6*s)
	drawHeart(w-off, off, 6*s)
	drawHeart(off, h-off, 6*s)
	drawHeart(w-off, h-off, 6*s)

	drawHeart(w/2, off, 6*s)
	drawHeart(w/2, h-off, 6*s)
	drawHeart(off, h/2, 6*s)
	drawHeart(w-off, h/2, 6*s)

	return img, image.Rect(16*s, 16*s, w-16*s, h-16*s), "hearts"
}

func genWaves(s int) (image.Image, image.Rectangle, string) {
	w, h := 64*s, 64*s
	img := solid(w, h, color.RGBA{0, 0, 60, 255}) // Dark Blue Background

	border := 8 * s

	// Colors
	c1 := color.RGBA{30, 144, 255, 255}  // DodgerBlue
	c2 := color.RGBA{0, 191, 255, 255}   // DeepSkyBlue
	c3 := color.RGBA{255, 255, 255, 255} // White

	drawStrip := func(xStart, yStart, wStrip, hStrip int, isVertical bool) {
		for i := 0; i < wStrip; i++ {
			for j := 0; j < hStrip; j++ {
				x, y := xStart+i, yStart+j

				var long, short float64
				var thickness float64

				if isVertical {
					long = float64(y)
					short = float64(i)
					thickness = float64(wStrip)
				} else {
					long = float64(x)
					short = float64(j)
					thickness = float64(hStrip)
				}

				period := float64(border) * 2.0
				freq := 2.0 * math.Pi / period

				// Wave 1
				amp1 := thickness / 4.0
				v1 := amp1*math.Sin(long*freq) + thickness/2.0
				if math.Abs(short-v1) < thickness/4.0 {
					img.Set(x, y, c1)
				}

				// Wave 2
				amp2 := thickness / 4.0
				v2 := amp2*math.Sin(long*freq+math.Pi/2) + thickness/2.0
				if math.Abs(short-v2) < thickness/6.0 {
					img.Set(x, y, c2)
				}

				// Wave 3
				amp3 := thickness / 3.0
				v3 := amp3*math.Sin(long*freq+math.Pi) + thickness/2.0
				if math.Abs(short-v3) < thickness/10.0 {
					img.Set(x, y, c3)
				}
			}
		}
	}

	// Draw Borders
	drawStrip(0, 0, w, border, false)        // Top
	drawStrip(0, h-border, w, border, false) // Bottom
	drawStrip(0, 0, border, h, true)         // Left
	drawStrip(w-border, 0, border, h, true)  // Right

	return img, image.Rect(8*s, 8*s, w-8*s, h-8*s), "waves"
}

func genChains(s int) (image.Image, image.Rectangle, string) {
	w, h := 96*s, 96*s

	bg := color.RGBA{40, 40, 40, 255}
	img := solid(w, h, bg)

	drawLinkMasked := func(cx, cy int, R, r, L float64, isH bool, maskFunc func(x, y int) bool) {
		minX, maxX := cx-int(R+r+L), cx+int(R+r+L)
		minY, maxY := cy-int(R+r+L), cy+int(R+r+L)

		for y := minY; y <= maxY; y++ {
			for x := minX; x <= maxX; x++ {
				if x < 0 || x >= w || y < 0 || y >= h {
					continue
				}
				if maskFunc != nil && !maskFunc(x, y) {
					continue
				}

				dx := float64(x - cx)
				dy := float64(y - cy)

				var dist float64

				if isH {
					if dx > L/2 {
						cx2 := L / 2
						dist = math.Sqrt((dx-cx2)*(dx-cx2)+dy*dy) - R
					} else if dx < -L/2 {
						cx2 := -L / 2
						dist = math.Sqrt((dx-cx2)*(dx-cx2)+dy*dy) - R
					} else {
						dist = math.Abs(dy) - R
					}
				} else {
					if dy > L/2 {
						cy2 := L / 2
						dist = math.Sqrt(dx*dx+(dy-cy2)*(dy-cy2)) - R
					} else if dy < -L/2 {
						cy2 := -L / 2
						dist = math.Sqrt(dx*dx+(dy-cy2)*(dy-cy2)) - R
					} else {
						dist = math.Abs(dx) - R
					}
				}

				distToEdge := r - math.Abs(dist)
				if distToEdge > 0 {
					outlineWidth := 1.0 * float64(s)
					if outlineWidth < 1.0 {
						outlineWidth = 1.0
					}

					var c color.RGBA
					if distToEdge < outlineWidth {
						c = color.RGBA{20, 20, 25, 255}
					} else {
						nz := math.Sqrt(r*r-dist*dist) / r

						nx, ny := 0.0, 0.0
						if isH {
							if dx > L/2 {
								nx = dx - L/2
								ny = dy
							} else if dx < -L/2 {
								nx = dx + L/2
								ny = dy
							} else {
								nx = 0
								ny = dy
							}
						} else {
							if dy > L/2 {
								nx = dx
								ny = dy - L/2
							} else if dy < -L/2 {
								nx = dx
								ny = dy + L/2
							} else {
								nx = dx
								ny = 0
							}
						}
						nl := math.Sqrt(nx*nx + ny*ny)
						if nl > 0 {
							nx /= nl
							ny /= nl
						}
						if dist < 0 {
							nx = -nx
							ny = -ny
						}

						lx, ly, lz := -0.5, -0.5, 1.0
						ll := math.Sqrt(lx*lx + ly*ly + lz*lz)
						lx /= ll
						ly /= ll
						lz /= lz
						dot := nx*lx + ny*ly + nz*lz
						if dot < 0 {
							dot = 0
						}

						spec := nx*lx + ny*ly + nz*lz
						spec = math.Pow(spec, 8)
						if spec < 0 {
							spec = 0
						}

						baseC := float64(140) + 60*nz
						cr := baseC*(0.4+0.6*dot) + 255*spec*0.3
						cg := baseC*(0.4+0.6*dot) + 255*spec*0.3
						cb := (baseC+5)*(0.4+0.6*dot) + 255*spec*0.3

						if cr > 255 {
							cr = 255
						}
						if cg > 255 {
							cg = 255
						}
						if cb > 255 {
							cb = 255
						}

						c = color.RGBA{uint8(cr), uint8(cg), uint8(cb), 255}
					}

					if distToEdge < 0.5 {
						alpha := distToEdge / 0.5
						bgC := img.RGBAAt(x, y)
						c = color.RGBA{
							uint8(float64(c.R)*alpha + float64(bgC.R)*(1-alpha)),
							uint8(float64(c.G)*alpha + float64(bgC.G)*(1-alpha)),
							uint8(float64(c.B)*alpha + float64(bgC.B)*(1-alpha)),
							255,
						}
					}

					img.SetRGBA(x, y, c)
				}
			}
		}
	}

	margin := 12 * s
	R, r, L := 4.0*float64(s), 2.0*float64(s), 14.0*float64(s)

	type LinkInfo struct {
		cx, cy     int
		isH        bool
		phase      int
		redrawMask func(x, y int) bool
	}

	var links []LinkInfo

	// Top edge: cx goes from 12 to 84. ALL H.
	for x := margin + 12*s; x <= w-margin-12*s; x += 12 * s {
		mask := func(vx, vy int) bool { return vy > margin && vx > x } // bottom half, right side
		links = append(links, LinkInfo{x, margin, true, 0, mask})
	}

	// Right edge: cy goes from 24 to 84. ALL V.
	for y := margin + 12*s; y <= h-margin-12*s; y += 12 * s {
		mask := func(vx, vy int) bool { return vx < w-margin && vy > y } // left half, bottom side
		links = append(links, LinkInfo{w - margin, y, false, 0, mask})
	}

	// Bottom edge: cx goes from 72 to 12. ALL H.
	for x := w - margin - 12*s; x >= margin+12*s; x -= 12 * s {
		mask := func(vx, vy int) bool { return vy < h-margin && vx < x } // top half, left side
		links = append(links, LinkInfo{x, h - margin, true, 0, mask})
	}

	// Left edge: cy goes from 72 to 24. ALL V.
	for y := h - margin - 12*s; y >= margin+12*s; y -= 12 * s {
		mask := func(vx, vy int) bool { return vx > margin && vy < y } // right half, top side
		links = append(links, LinkInfo{margin, y, false, 0, mask})
	}

	// Corner links: O-rings
	links = append(links, LinkInfo{margin, margin, false, 2, nil})
	links = append(links, LinkInfo{w - margin, margin, false, 2, nil})
	links = append(links, LinkInfo{margin, h - margin, false, 2, nil})
	links = append(links, LinkInfo{w - margin, h - margin, false, 2, nil})

	// We draw corners first, then edge links, then edge redraw masks.

	for _, link := range links {
		if link.phase == 2 {
			drawLinkMasked(link.cx, link.cy, R, r, 0, link.isH, nil)
		}
	}

	for _, link := range links {
		if link.phase == 0 {
			drawLinkMasked(link.cx, link.cy, R, r, L, link.isH, nil)
		}
	}

	for _, link := range links {
		if link.phase == 0 && link.redrawMask != nil {
			drawLinkMasked(link.cx, link.cy, R, r, L, link.isH, link.redrawMask)
		}
	}

	// Interlock edges into corners
	// Top-Left corner: Top edge starts at x=24.
	drawLinkMasked(margin+12*s, margin, R, r, L, true, func(vx, vy int) bool { return vx < margin+12*s && vy > margin })
	drawLinkMasked(margin, margin+12*s, R, r, L, false, func(vx, vy int) bool { return vy < margin+12*s && vx < margin })

	// Top-Right corner
	drawLinkMasked(w-margin-12*s, margin, R, r, L, true, func(vx, vy int) bool { return vx > w-margin-12*s && vy < margin })
	drawLinkMasked(w-margin, margin+12*s, R, r, L, false, func(vx, vy int) bool { return vy < margin+12*s && vx > w-margin })

	// Bottom-Left corner
	drawLinkMasked(margin+12*s, h-margin, R, r, L, true, func(vx, vy int) bool { return vx < margin+12*s && vy < h-margin })
	drawLinkMasked(margin, h-margin-12*s, R, r, L, false, func(vx, vy int) bool { return vy > h-margin-12*s && vx > margin })

	// Bottom-Right corner
	drawLinkMasked(w-margin-12*s, h-margin, R, r, L, true, func(vx, vy int) bool { return vx > w-margin-12*s && vy > h-margin })
	drawLinkMasked(w-margin, h-margin-12*s, R, r, L, false, func(vx, vy int) bool { return vy > h-margin-12*s && vx < w-margin })

	return img, image.Rect(margin+int(R+r+1.0), margin+int(R+r+1.0), w-margin-int(R+r+1.0), h-margin-int(R+r+1.0)), "chains"
}

func genRainbow(s int) (image.Image, image.Rectangle, string) {
	w, h := 96*s, 96*s
	bw := 28 * s

	img := image.NewRGBA(image.Rect(0, 0, w, h))

	colors := []color.RGBA{
		{255, 0, 0, 255},       // Red
		{255, 127, 0, 255},     // Orange
		{255, 255, 0, 255},     // Yellow
		{0, 255, 0, 255},       // Green
		{0, 0, 255, 255},       // Blue
		{75, 0, 130, 255},      // Indigo
		{148, 0, 211, 255},     // Violet
	}

	lx, ly, lz := -1.0, -1.0, 1.5
	ln := math.Sqrt(lx*lx + ly*ly + lz*lz)
	lx, ly, lz = lx/ln, ly/ln, lz/ln

	getZ := func(px, py int) float64 {
		if px >= bw && px < w-bw && py >= bw && py < h-bw {
			return 0
		}

		dx := px
		if w-1-px < dx { dx = w-1-px }
		dy := py
		if h-1-py < dy { dy = h-1-py }

		d := dx
		if dy < d { d = dy }

		if d >= bw { return 0 }
		if d < 0 { return 0 }

		u := float64(d) / float64(bw)

		bands := 7.0
		uBand := u * bands
		uBandLocal := uBand - math.Floor(uBand)

		v := uBandLocal*2.0 - 1.0
		bump := math.Sqrt(math.Max(0, 1 - v*v))

		uOverall := u*2.0 - 1.0
		overall := math.Sqrt(math.Max(0, 1 - uOverall*uOverall))

		return (bump*0.2 + overall*0.8) * float64(bw) / 2.0
	}

	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if x >= bw && x < w-bw && y >= bw && y < h-bw {
				continue
			}

			dx := x
			if w-1-x < dx { dx = w-1-x }
			dy := y
			if h-1-y < dy { dy = h-1-y }

			d := dx
			if dy < d { d = dy }

			bandWidth := float64(bw) / 7.0
			idx := int(math.Floor(float64(d) / bandWidth))
			if idx > 6 { idx = 6 }
			c := colors[idx]

			zx0 := getZ(x-1, y)
			zx1 := getZ(x+1, y)
			zy0 := getZ(x, y-1)
			zy1 := getZ(x, y+1)

			nx := zx0 - zx1
			ny := zy0 - zy1
			nz := 2.0
			nn := math.Sqrt(nx*nx + ny*ny + nz*nz)
			nx, ny, nz = nx/nn, ny/nn, nz/nn

			dot := nx*lx + ny*ly + nz*lz
			if dot < 0 { dot = 0 }

			ambient := 0.4
			diffuse := 0.6 * dot
			light := ambient + diffuse

			rc := float64(c.R) * light
			gc := float64(c.G) * light
			bc := float64(c.B) * light

			rz := 2*dot*nz - lz
			spec := rz
			if spec < 0 { spec = 0 }
			spec = math.Pow(spec, 30) * 0.3 * 255.0

			rc += spec
			gc += spec
			bc += spec

			if rc > 255 { rc = 255 }
			if gc > 255 { gc = 255 }
			if bc > 255 { bc = 255 }

			img.SetRGBA(x, y, color.RGBA{uint8(rc), uint8(gc), uint8(bc), 255})
		}
	}

	return img, image.Rect(bw, bw, w-bw, h-bw), "rainbow"
}

func genFantasyStone(s int) (image.Image, image.Rectangle, string) {
	w, h := 96*s, 96*s
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	bw := 24 * s

	baseColor := color.RGBA{110, 115, 120, 255}

	lx, ly, lz := -1.0, -1.0, 1.5
	ln := math.Sqrt(lx*lx + ly*ly + lz*lz)
	lx, ly, lz = lx/ln, ly/ln, lz/ln

	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			isBorder := x < bw || x >= w-bw || y < bw || y >= h-bw
			if !isBorder {
				continue // Transparent middle
			}

			bevelWidth := 8 * float64(s)

			getZ := func(px, py int) float64 {
				if px >= bw && px < w-bw && py >= bw && py < h-bw {
					return 0
				} // inner empty area
				do := px
				if w-1-px < do {
					do = w - 1 - px
				}
				if py < do {
					do = py
				}
				if h-1-py < do {
					do = h - 1 - py
				}

				di := -1
				if px < bw {
					di = bw - 1 - px
				} else if px >= w-bw {
					di = px - (w - bw)
				}
				if py < bw && (di == -1 || bw-1-py < di) {
					di = bw - 1 - py
				}
				if py >= h-bw && (di == -1 || py-(h-bw) < di) {
					di = py - (h - bw)
				}
				if di < 0 {
					di = 0
				}

				ed := do
				if di < ed {
					ed = di
				}

				pz := float64(ed) / bevelWidth
				if pz > 1.0 {
					pz = 1.0
				}

				// Add large-scale structure / unevenness to the blocks
				blockNoise := turbulence(float64(px)*0.01, float64(py)*0.01) * 0.3
				pz += blockNoise

				// Add base height noise for stone
				pz += turbulence(float64(px)*0.05, float64(py)*0.05) * 0.1
				return pz
			}

			z0 := getZ(x, y)
			zx := getZ(x+1, y)
			zy := getZ(x, y+1)

			nx := z0 - zx
			ny := z0 - zy
			nz := 0.3 // depth scalar

			// Add high frequency bump map
			bump := turbulence(float64(x)*0.4, float64(y)*0.4) * 0.15
			nx += bump
			ny += bump

			isCrack := false
			crackThresh := 1.5 * float64(s)
			// 45-degree corner cracks
			if math.Abs(float64(x-y)) <= crackThresh && x < bw {
				isCrack = true
			}
			if math.Abs(float64((w-1-x)-y)) <= crackThresh && x >= w-bw {
				isCrack = true
			}
			if math.Abs(float64(x-(h-1-y))) <= crackThresh && x < bw {
				isCrack = true
			}
			if math.Abs(float64((w-1-x)-(h-1-y))) <= crackThresh && x >= w-bw {
				isCrack = true
			}

			// Intersecting block cracks along the edges
			if x >= w/2-s && x <= w/2+s && (y < bw || y >= h-bw) {
				isCrack = true
			}
			if y >= h/2-s && y <= h/2+s && (x < bw || x >= w-bw) {
				isCrack = true
			}

			// Make the joints look like mortar/cracks by modifying normals
			if isCrack {
				// Cracks slope inwards
				if math.Abs(float64(x-y)) <= crackThresh && x < bw {
					if x > y {
						nx = -1.0
						ny = 1.0
					} else {
						nx = 1.0
						ny = -1.0
					}
				} else if math.Abs(float64((w-1-x)-y)) <= crackThresh && x >= w-bw {
					if w-1-x > y {
						nx = 1.0
						ny = 1.0
					} else {
						nx = -1.0
						ny = -1.0
					}
				} else if math.Abs(float64(x-(h-1-y))) <= crackThresh && x < bw {
					if x > h-1-y {
						nx = -1.0
						ny = -1.0
					} else {
						nx = 1.0
						ny = 1.0
					}
				} else if math.Abs(float64((w-1-x)-(h-1-y))) <= crackThresh && x >= w-bw {
					if w-1-x > h-1-y {
						nx = 1.0
						ny = -1.0
					} else {
						nx = -1.0
						ny = 1.0
					}
				}

				if x >= w/2-s && x <= w/2+s && (y < bw || y >= h-bw) {
					if x < w/2 {
						nx = 1.0
						ny = 0
					} else {
						nx = -1.0
						ny = 0
					}
				}
				if y >= h/2-s && y <= h/2+s && (x < bw || x >= w-bw) {
					if y < h/2 {
						nx = 0
						ny = 1.0
					} else {
						nx = 0
						ny = -1.0
					}
				}

				nz = 0.5
			}

			nn := math.Sqrt(nx*nx + ny*ny + nz*nz)
			nx, ny, nz = nx/nn, ny/nn, nz/nn

			dot := nx*lx + ny*ly + nz*lz
			if dot < 0 {
				dot = 0
			}

			// Color calculation
			r := float64(baseColor.R) * (0.3 + 0.7*dot)
			g := float64(baseColor.G) * (0.3 + 0.7*dot)
			b := float64(baseColor.B) * (0.3 + 0.7*dot)

			// Darken deeper parts slightly
			r *= (0.6 + 0.4*z0)
			g *= (0.6 + 0.4*z0)
			b *= (0.6 + 0.4*z0)

			if isCrack {
				r *= 0.3
				g *= 0.3
				b *= 0.3
			}

			// Random surface cracks
			crack := turbulence(float64(x)*0.03, float64(y)*0.03)
			if crack > 0.45 && crack < 0.47 {
				r *= 0.3
				g *= 0.3
				b *= 0.3
			}

			// Adding some variation to stone color
			nval := turbulence(float64(x)*0.02, float64(y)*0.02)
			r += nval * 30
			g += nval * 30
			b += nval * 30

			if r > 255 {
				r = 255
			}
			if g > 255 {
				g = 255
			}
			if b > 255 {
				b = 255
			}
			if r < 0 {
				r = 0
			}
			if g < 0 {
				g = 0
			}
			if b < 0 {
				b = 0
			}

			img.Set(x, y, color.RGBA{uint8(r), uint8(g), uint8(b), 255})
		}
	}

	// Add an outer border line
	for x := 0; x < w; x++ {
		img.Set(x, 0, color.RGBA{30, 35, 40, 255})
		img.Set(x, h-1, color.RGBA{30, 35, 40, 255})
		if x >= bw && x < w-bw {
			img.Set(x, bw-1, color.RGBA{30, 35, 40, 255})
			img.Set(x, h-bw, color.RGBA{30, 35, 40, 255})
		}
	}
	for y := 0; y < h; y++ {
		img.Set(0, y, color.RGBA{30, 35, 40, 255})
		img.Set(w-1, y, color.RGBA{30, 35, 40, 255})
		if y >= bw && y < h-bw {
			img.Set(bw-1, y, color.RGBA{30, 35, 40, 255})
			img.Set(w-bw, y, color.RGBA{30, 35, 40, 255})
		}
	}

	return img, image.Rect(bw, bw, w-bw, h-bw), "fantasy_stone"
}

func genSciFiTech(s int) (image.Image, image.Rectangle, string) {
	w, h := 96*s, 96*s
	img := image.NewRGBA(image.Rect(0, 0, w, h))

	bw := 24 * s // Border width

	// Colors
	baseColor := color.RGBA{15, 18, 22, 255}
	panelColor := color.RGBA{35, 45, 55, 255}
	highlightCyan := color.RGBA{0, 255, 255, 255}
	dimCyan := color.RGBA{0, 150, 200, 255}
	warnOrange := color.RGBA{255, 140, 0, 255}
	lineColor := color.RGBA{10, 12, 16, 255}

	// Base frame
	rect(img, image.Rect(0, 0, w, bw), baseColor)
	rect(img, image.Rect(0, h-bw, w, h), baseColor)
	rect(img, image.Rect(0, bw, bw, h-bw), baseColor)
	rect(img, image.Rect(w-bw, bw, w, h-bw), baseColor)

	// Textured background to base
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if x >= bw && x < w-bw && y >= bw && y < h-bw { continue }
			if (x/s)%4 == 0 && (y/s)%4 == 0 {
				img.SetRGBA(x, y, color.RGBA{25, 30, 35, 255})
			}
		}
	}

	// 45-degree angle inner slope for the dark base background
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if x >= bw && x < w-bw && y >= bw && y < h-bw { continue }

			dx := x - bw
			if x < bw { dx = bw - x - 1 } else if x >= w-bw { dx = x - (w-bw) }
			dy := y - bw
			if y < bw { dy = bw - y - 1 } else if y >= h-bw { dy = y - (h-bw) }

			if dx < 4*s && y >= bw && y < h-bw {
				c := dimCyan
				if dx > 1*s { c = color.RGBA{c.R/2, c.G/2, c.B/2, 255} }
				img.SetRGBA(x, y, c)
			}
			if dy < 4*s && x >= bw && x < w-bw {
				c := dimCyan
				if dy > 1*s { c = color.RGBA{c.R/2, c.G/2, c.B/2, 255} }
				img.SetRGBA(x, y, c)
			}
		}
	}

	minInt := func(a, b int) int {
		if a < b { return a }
		return b
	}

	// Draw raised tech panels with chamfered edges
	drawChamferedPanel := func(x1, y1, x2, y2, chamfer int, c color.RGBA) {
		for y := y1; y < y2; y++ {
			for x := x1; x < x2; x++ {
				dx := x - x1
				if x2 - x <= dx { dx = x2 - x - 1 }
				dy := y - y1
				if y2 - y <= dy { dy = y2 - y - 1 }

				cornerDist := 0
				if x - x1 < chamfer && y - y1 < chamfer { cornerDist = chamfer - (x - x1) - (y - y1) }
				if x2 - 1 - x < chamfer && y - y1 < chamfer { cornerDist = chamfer - (x2 - 1 - x) - (y - y1) }
				if x - x1 < chamfer && y2 - 1 - y < chamfer { cornerDist = chamfer - (x - x1) - (y2 - 1 - y) }
				if x2 - 1 - x < chamfer && y2 - 1 - y < chamfer { cornerDist = chamfer - (x2 - 1 - x) - (y2 - 1 - y) }

				if cornerDist <= 1 {
					cc := c
					if (x+y)%2 == 0 {
						cc = color.RGBA{uint8(minInt(255, int(c.R)*11/10)), uint8(minInt(255, int(c.G)*11/10)), uint8(minInt(255, int(c.B)*11/10)), 255}
					}

					if dx == 0 || dy == 0 || x == x2-1 || y == y2-1 || cornerDist == 1 {
						cc = color.RGBA{c.R/2, c.G/2, c.B/2, 255}
						if x == x1 || y == y1 || (x - x1 + y - y1 == chamfer && x < x1+chamfer) {
							cc = color.RGBA{uint8(minInt(255, int(c.R)*3/2)), uint8(minInt(255, int(c.G)*3/2)), uint8(minInt(255, int(c.B)*3/2)), 255}
						}
					}
					img.SetRGBA(x, y, cc)
				}
			}
		}
	}

	// Panels along the edges
	drawChamferedPanel(12*s, 2*s, w-12*s, bw-4*s, 6*s, panelColor)
	drawChamferedPanel(12*s, h-bw+4*s, w-12*s, h-2*s, 6*s, panelColor)
	drawChamferedPanel(2*s, 12*s, bw-4*s, h-12*s, 6*s, panelColor)
	drawChamferedPanel(w-bw+4*s, 12*s, w-2*s, h-12*s, 6*s, panelColor)

	// Inner glowing edge (cyan)
	rectHighlight(img, image.Rect(bw-2*s, bw-2*s, w-bw+2*s, bw), highlightCyan)
	rectHighlight(img, image.Rect(bw-2*s, h-bw, w-bw+2*s, h-bw+2*s), highlightCyan)
	rectHighlight(img, image.Rect(bw-2*s, bw, bw, h-bw), highlightCyan)
	rectHighlight(img, image.Rect(w-bw, bw, w-bw+2*s, h-bw), highlightCyan)

	// Panel lines (cutouts) - align with middle rectangle
	for y := 24*s; y < h-bw; y += 16*s {
		rectHighlight(img, image.Rect(2*s, y, bw-4*s, y+2*s), lineColor)
		rectHighlight(img, image.Rect(w-bw+4*s, y, w-2*s, y+2*s), lineColor)
	}
	for x := 24*s; x < w-bw; x += 16*s {
		rectHighlight(img, image.Rect(x, 2*s, x+2*s, bw-4*s), lineColor)
		rectHighlight(img, image.Rect(x, h-bw+4*s, x+2*s, h-2*s), lineColor)
	}

	for i := 0; i < 3; i++ {
		// Top Left Corner hazard stripes
		rectHighlight(img, image.Rect(12*s+i*4*s, 4*s, 12*s+i*4*s+2*s, 8*s), warnOrange)
		rectHighlight(img, image.Rect(12*s+i*4*s, 12*s, 12*s+i*4*s+2*s, 16*s), warnOrange)
		rectHighlight(img, image.Rect(4*s, 12*s+i*4*s, 8*s, 12*s+i*4*s+2*s), warnOrange)
		rectHighlight(img, image.Rect(12*s, 12*s+i*4*s, 16*s, 12*s+i*4*s+2*s), warnOrange)

		// Top Right Corner
		rectHighlight(img, image.Rect(w-22*s+i*4*s, 4*s, w-22*s+i*4*s+2*s, 8*s), warnOrange)
		rectHighlight(img, image.Rect(w-22*s+i*4*s, 12*s, w-22*s+i*4*s+2*s, 16*s), warnOrange)
		rectHighlight(img, image.Rect(w-8*s, 12*s+i*4*s, w-4*s, 12*s+i*4*s+2*s), warnOrange)
		rectHighlight(img, image.Rect(w-16*s, 12*s+i*4*s, w-12*s, 12*s+i*4*s+2*s), warnOrange)

		// Bottom Left
		rectHighlight(img, image.Rect(12*s+i*4*s, h-8*s, 12*s+i*4*s+2*s, h-4*s), warnOrange)
		rectHighlight(img, image.Rect(12*s+i*4*s, h-16*s, 12*s+i*4*s+2*s, h-12*s), warnOrange)
		rectHighlight(img, image.Rect(4*s, h-22*s+i*4*s, 8*s, h-22*s+i*4*s+2*s), warnOrange)
		rectHighlight(img, image.Rect(12*s, h-22*s+i*4*s, 16*s, h-22*s+i*4*s+2*s), warnOrange)

		// Bottom Right
		rectHighlight(img, image.Rect(w-22*s+i*4*s, h-8*s, w-22*s+i*4*s+2*s, h-4*s), warnOrange)
		rectHighlight(img, image.Rect(w-22*s+i*4*s, h-16*s, w-22*s+i*4*s+2*s, h-12*s), warnOrange)
		rectHighlight(img, image.Rect(w-8*s, h-22*s+i*4*s, w-4*s, h-22*s+i*4*s+2*s), warnOrange)
		rectHighlight(img, image.Rect(w-16*s, h-22*s+i*4*s, w-12*s, h-22*s+i*4*s+2*s), warnOrange)
	}

	// Data tracks / dim cyan lines (stretchable/repeatable, goes across the middle)
	rectHighlight(img, image.Rect(bw, 8*s, w-bw, 10*s), dimCyan)
	rectHighlight(img, image.Rect(bw, h-10*s, w-bw, h-8*s), dimCyan)
	rectHighlight(img, image.Rect(8*s, bw, 10*s, h-bw), dimCyan)
	rectHighlight(img, image.Rect(w-10*s, bw, w-8*s, h-bw), dimCyan)

	// Corner tech details (squares/nodes)
	drawChamferedPanel(4*s, 4*s, 10*s, 10*s, 2*s, panelColor)
	rectHighlight(img, image.Rect(6*s, 6*s, 8*s, 8*s), highlightCyan)
	rectHighlight(img, image.Rect(7*s, 7*s, 7*s+s, 7*s+s), color.RGBA{255, 255, 255, 255})

	drawChamferedPanel(w-10*s, 4*s, w-4*s, 10*s, 2*s, panelColor)
	rectHighlight(img, image.Rect(w-8*s, 6*s, w-6*s, 8*s), highlightCyan)
	rectHighlight(img, image.Rect(w-7*s, 7*s, w-6*s, 8*s), color.RGBA{255, 255, 255, 255})

	drawChamferedPanel(4*s, h-10*s, 10*s, h-4*s, 2*s, panelColor)
	rectHighlight(img, image.Rect(6*s, h-8*s, 8*s, h-6*s), highlightCyan)
	rectHighlight(img, image.Rect(7*s, h-7*s, 8*s, h-6*s), color.RGBA{255, 255, 255, 255})

	drawChamferedPanel(w-10*s, h-10*s, w-4*s, h-4*s, 2*s, panelColor)
	rectHighlight(img, image.Rect(w-8*s, h-8*s, w-6*s, h-6*s), highlightCyan)
	rectHighlight(img, image.Rect(w-7*s, h-7*s, w-6*s, h-6*s), color.RGBA{255, 255, 255, 255})

	// Add little white glowing dots at the extreme inner corners
	rectHighlight(img, image.Rect(bw-2*s, bw-2*s, bw, bw), color.RGBA{255, 255, 255, 255})
	rectHighlight(img, image.Rect(w-bw, bw-2*s, w-bw+2*s, bw), color.RGBA{255, 255, 255, 255})
	rectHighlight(img, image.Rect(bw-2*s, h-bw, bw, h-bw+2*s), color.RGBA{255, 255, 255, 255})
	rectHighlight(img, image.Rect(w-bw, h-bw, w-bw+2*s, h-bw+2*s), color.RGBA{255, 255, 255, 255})

	return img, image.Rect(bw, bw, w-bw, h-bw), "scifi_tech"
}

func genSignStreet(s int) (image.Image, image.Rectangle, string) {
	w, h := 64*s, 64*s
	img := solid(w, h, color.RGBA{0, 100, 0, 255})
	white := color.RGBA{255, 255, 255, 255}
	margin := s
	thickness := s
	rect(img, image.Rect(margin, margin, w-margin, margin+thickness), white)
	rect(img, image.Rect(margin, h-margin-thickness, w-margin, h-margin), white)
	rect(img, image.Rect(margin, margin, margin+thickness, h-margin), white)
	rect(img, image.Rect(w-margin-thickness, margin, w-margin, h-margin), white)
	return img, image.Rect(8*s, 8*s, w-8*s, h-8*s), "sign_street"
}

func genSignStreetRounded(s int) (image.Image, image.Rectangle, string) {
	w, h := 64*s, 64*s
	img := solid(w, h, color.Transparent)
	green := color.RGBA{0, 100, 0, 255}
	white := color.RGBA{255, 255, 255, 255}

	radOuter := 8.0 * float64(s)
	margin := float64(s)
	thickness := float64(s)

	hw, hh := float64(w)/2, float64(h)/2
	boxW, boxH := hw-radOuter, hh-radOuter

	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			px, py := float64(x)+0.5, float64(y)+0.5

			dx := math.Abs(px-hw) - boxW
			dy := math.Abs(py-hh) - boxH

			distX := dx
			if distX < 0 {
				distX = 0
			}
			distY := dy
			if distY < 0 {
				distY = 0
			}

			outDist := math.Sqrt(distX*distX + distY*distY)

			inDist := math.Max(dx, dy)
			if inDist > 0 {
				inDist = 0
			}

			dist := outDist + inDist

			if dist <= radOuter {
				distToEdge := radOuter - dist

				if distToEdge >= margin && distToEdge <= margin+thickness {
					img.Set(x, y, white)
				} else {
					img.Set(x, y, green)
				}
			}
		}
	}
	return img, image.Rect(12*s, 12*s, w-12*s, h-12*s), "sign_street_rounded"
}

// Helpers

func interpolate(c1, c2 color.RGBA, f float64) color.RGBA {
	return color.RGBA{
		uint8(float64(c1.R)*(1-f) + float64(c2.R)*f),
		uint8(float64(c1.G)*(1-f) + float64(c2.G)*f),
		uint8(float64(c1.B)*(1-f) + float64(c2.B)*f),
		uint8(float64(c1.A)*(1-f) + float64(c2.A)*f),
	}
}

func drawCircle(img *image.RGBA, cx, cy, r int, c color.RGBA) {
	for y := -r; y <= r; y++ {
		for x := -r; x <= r; x++ {
			if x*x+y*y <= r*r {
				if cx+x >= 0 && cx+x < img.Bounds().Dx() && cy+y >= 0 && cy+y < img.Bounds().Dy() {
					img.Set(cx+x, cy+y, c)
				}
			}
		}
	}
}

func addBorder(img *image.RGBA, c color.RGBA) {
	bounds := img.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	var boundary []image.Point

	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			_, _, _, a := img.At(x, y).RGBA()
			if a == 0 {
				continue
			} // Transparent

			isBoundary := false
			if x == 0 || x == w-1 || y == 0 || y == h-1 {
				isBoundary = true
			} else {
				// Check 4 neighbors
				if _, _, _, na := img.At(x-1, y).RGBA(); na == 0 {
					isBoundary = true
				} else if _, _, _, na := img.At(x+1, y).RGBA(); na == 0 {
					isBoundary = true
				} else if _, _, _, na := img.At(x, y-1).RGBA(); na == 0 {
					isBoundary = true
				} else if _, _, _, na := img.At(x, y+1).RGBA(); na == 0 {
					isBoundary = true
				}
			}

			if isBoundary {
				boundary = append(boundary, image.Point{x, y})
			}
		}
	}

	for _, p := range boundary {
		img.Set(p.X, p.Y, c)
	}
}

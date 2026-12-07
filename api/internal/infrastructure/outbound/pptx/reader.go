package pptx

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"fmt"
	"io"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"framenotes/api/internal/domain"
)

type Reader struct{}

func NewReader() *Reader {
	return &Reader{}
}

const maxPartBytes = 64 << 20

var (
	slidePart  = regexp.MustCompile(`^ppt/slides/slide\d+\.xml$`)
	masterPart = regexp.MustCompile(`^ppt/(slideMasters|slideLayouts)/[^/]+\.xml$`)
	latin      = regexp.MustCompile(`<a:latin typeface="([^"+][^"]*)"`)
)

type archive struct {
	files map[string]*zip.File
}

func (a archive) read(name string) ([]byte, error) {
	file, found := a.files[name]
	if !found {
		return nil, fmt.Errorf("missing part %s", name)
	}
	stream, err := file.Open()
	if err != nil {
		return nil, err
	}
	defer stream.Close()
	return io.ReadAll(io.LimitReader(stream, maxPartBytes))
}

func (r *Reader) Facts(ctx context.Context, filePath string) (domain.PPTXFacts, error) {
	opened, err := zip.OpenReader(filePath)
	if err != nil {
		return domain.PPTXFacts{}, fmt.Errorf("open pptx: %w", err)
	}
	defer opened.Close()
	pack := archive{files: map[string]*zip.File{}}
	var names []string
	for _, file := range opened.File {
		pack.files[file.Name] = file
		names = append(names, file.Name)
	}
	sort.Strings(names)
	facts := domain.PPTXFacts{ThemeColors: map[string]string{}, Fills: map[string]float64{}, Backgrounds: map[string]float64{}, TextColors: map[string]float64{}, Fonts: map[string]float64{}}
	themeName := firstMatch(names, regexp.MustCompile(`^ppt/theme/theme\d+\.xml$`))
	if themeName == "" {
		return domain.PPTXFacts{}, domain.ErrPPTXUnreadable
	}
	theme, err := pack.read(themeName)
	if err != nil {
		return domain.PPTXFacts{}, domain.ErrPPTXUnreadable
	}
	readTheme(&facts, theme)
	for _, name := range names {
		if err := ctx.Err(); err != nil {
			return domain.PPTXFacts{}, err
		}
		switch {
		case slidePart.MatchString(name):
			facts.Slides++
			body, err := pack.read(name)
			if err != nil {
				return domain.PPTXFacts{}, domain.ErrPPTXUnreadable
			}
			scanSlide(&facts, string(body))
			facts.Images = append(facts.Images, scanImages(pack, name, string(body), false)...)
		case masterPart.MatchString(name):
			body, err := pack.read(name)
			if err != nil {
				continue
			}
			facts.Images = append(facts.Images, scanImages(pack, name, string(body), true)...)
		}
	}
	if facts.Slides == 0 {
		return domain.PPTXFacts{}, domain.ErrPPTXUnreadable
	}
	return facts, nil
}

func firstMatch(names []string, pattern *regexp.Regexp) string {
	for _, name := range names {
		if pattern.MatchString(name) {
			return name
		}
	}
	return ""
}

func readTheme(facts *domain.PPTXFacts, body []byte) {
	decoder := xml.NewDecoder(strings.NewReader(string(body)))
	var current, font string
	inMajor, inMinor := false, false
	for {
		token, err := decoder.Token()
		if err != nil {
			return
		}
		switch element := token.(type) {
		case xml.StartElement:
			switch element.Name.Local {
			case "dk1", "lt1", "dk2", "lt2", "accent1", "accent2", "accent3", "accent4", "accent5", "accent6":
				current = element.Name.Local
			case "srgbClr":
				if current != "" {
					for _, attribute := range element.Attr {
						if attribute.Name.Local == "val" {
							facts.ThemeColors[current] = attribute.Value
						}
					}
				}
			case "sysClr":
				if current != "" {
					for _, attribute := range element.Attr {
						if attribute.Name.Local == "lastClr" {
							facts.ThemeColors[current] = attribute.Value
						}
					}
				}
			case "majorFont":
				inMajor = true
			case "minorFont":
				inMinor = true
			case "latin":
				for _, attribute := range element.Attr {
					if attribute.Name.Local == "typeface" {
						font = attribute.Value
					}
				}
				if inMajor && facts.MajorFont == "" {
					facts.MajorFont = font
				}
				if inMinor && facts.MinorFont == "" {
					facts.MinorFont = font
				}
			}
		case xml.EndElement:
			switch element.Name.Local {
			case "majorFont":
				inMajor = false
			case "minorFont":
				inMinor = false
			case "dk1", "lt1", "dk2", "lt2", "accent1", "accent2", "accent3", "accent4", "accent5", "accent6":
				current = ""
			}
		}
	}
}

var (
	shapeFill  = regexp.MustCompile(`(?s)<p:spPr>.*?<a:solidFill><a:srgbClr val="([0-9A-Fa-f]{6})"`)
	background = regexp.MustCompile(`(?s)<p:bg>.*?<a:srgbClr val="([0-9A-Fa-f]{6})"`)
	textRun    = regexp.MustCompile(`(?s)<a:rPr[^>]*>.*?<a:solidFill><a:srgbClr val="([0-9A-Fa-f]{6})"`)
)

func scanSlide(facts *domain.PPTXFacts, body string) {
	for _, match := range shapeFill.FindAllStringSubmatch(body, -1) {
		facts.Fills[strings.ToUpper(match[1])]++
	}
	for _, match := range background.FindAllStringSubmatch(body, -1) {
		facts.Backgrounds[strings.ToUpper(match[1])]++
	}
	for _, match := range textRun.FindAllStringSubmatch(body, -1) {
		facts.TextColors[strings.ToUpper(match[1])]++
	}
	for _, match := range latin.FindAllStringSubmatch(body, -1) {
		facts.Fonts[match[1]]++
	}
}

var (
	pictureBlock = regexp.MustCompile(`(?s)<p:pic>.*?</p:pic>`)
	embedID      = regexp.MustCompile(`r:embed="([^"]+)"`)
	offset       = regexp.MustCompile(`<a:off x="(-?\d+)" y="(-?\d+)"/>`)
	extent       = regexp.MustCompile(`<a:ext cx="(\d+)" cy="(\d+)"/>`)
	relation     = regexp.MustCompile(`<Relationship [^>]*?Id="([^"]+)"[^>]*?Target="([^"]+)"`)
	relationAlt  = regexp.MustCompile(`<Relationship [^>]*?Target="([^"]+)"[^>]*?Id="([^"]+)"`)
)

const (
	slideWidth  = 12192000.0
	slideHeight = 6858000.0
	spotGrid    = 8
)

func scanImages(pack archive, part, body string, master bool) []domain.PPTXImage {
	relationships := map[string]string{}
	relsName := path.Join(path.Dir(part), "_rels", path.Base(part)+".rels")
	if raw, err := pack.read(relsName); err == nil {
		for _, match := range relation.FindAllStringSubmatch(string(raw), -1) {
			relationships[match[1]] = match[2]
		}
		for _, match := range relationAlt.FindAllStringSubmatch(string(raw), -1) {
			relationships[match[2]] = match[1]
		}
	}
	var images []domain.PPTXImage
	for _, block := range pictureBlock.FindAllString(body, -1) {
		embed := embedID.FindStringSubmatch(block)
		position, size := offset.FindStringSubmatch(block), extent.FindStringSubmatch(block)
		if embed == nil || position == nil || size == nil {
			continue
		}
		target := relationships[embed[1]]
		if target == "" {
			continue
		}
		name := path.Clean(path.Join(path.Dir(part), target))
		data, err := pack.read(name)
		if err != nil {
			continue
		}
		x, _ := strconv.ParseFloat(position[1], 64)
		y, _ := strconv.ParseFloat(position[2], 64)
		width, _ := strconv.ParseFloat(size[1], 64)
		height, _ := strconv.ParseFloat(size[2], 64)
		sum := sha256.Sum256(data)
		mediaType := map[string]string{".png": "image/png", ".jpg": "image/jpeg", ".jpeg": "image/jpeg", ".webp": "image/webp"}[strings.ToLower(path.Ext(name))]
		if mediaType == "" {
			continue
		}
		images = append(images, domain.PPTXImage{
			Hash:   hex.EncodeToString(sum[:]),
			Area:   width * height / (slideWidth * slideHeight),
			Master: master,
			Spot:   fmt.Sprintf("%d:%d", int(x/slideWidth*spotGrid), int(y/slideHeight*spotGrid)),
			Data:   data,
			Type:   mediaType,
		})
	}
	return images
}

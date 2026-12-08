// SHARED — from ../blueprint/shared/event-themes (copied by blueprint/sync-kit.sh).
// Change it there, not here: the same file is in every project.

package themepack

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"path"
	"strings"
)

const (
	kindPicture = "picture"
	kindFont    = "font"
)

// sniff checks a file is what its name and place say — by its bytes, not
// its name — and returns its media type. Pictures are PNG, JPEG, WebP or a
// plain SVG (see checkSVG); fonts are WOFF2.
func sniff(kind, name string, b []byte) (string, error) {
	ext := strings.ToLower(path.Ext(name))
	switch kind {
	case kindFont:
		if ext != ".woff2" || !bytes.HasPrefix(b, []byte("wOF2")) {
			return "", errors.New("a font must be a .woff2 file")
		}
		return "font/woff2", nil
	case kindPicture:
		switch ext {
		case ".png":
			if bytes.HasPrefix(b, []byte("\x89PNG\r\n\x1a\n")) {
				return "image/png", nil
			}
		case ".jpg", ".jpeg":
			if bytes.HasPrefix(b, []byte{0xFF, 0xD8, 0xFF}) {
				return "image/jpeg", nil
			}
		case ".webp":
			if len(b) >= 12 && string(b[:4]) == "RIFF" && string(b[8:12]) == "WEBP" {
				return "image/webp", nil
			}
		case ".svg":
			if err := checkSVG(b); err != nil {
				return "", err
			}
			return "image/svg+xml", nil
		default:
			return "", errors.New("a picture must be .png, .jpg, .webp or .svg")
		}
		return "", fmt.Errorf("its contents aren't a %s picture", strings.TrimPrefix(ext, "."))
	}
	return "", errors.New("unknown kind of file")
}

// SVG parts that can run code, load something from elsewhere or change
// over time. A pack's SVG is a drawing, nothing else.
var svgRefused = map[string]bool{
	"script": true, "foreignobject": true, "iframe": true, "embed": true, "object": true,
	"audio": true, "video": true, "image": true, "a": true, "handler": true, "listener": true,
	"animate": true, "animatemotion": true, "animatetransform": true, "animatecolor": true, "set": true,
}

// checkSVG accepts a plain drawing: an <svg> root, no scripts, no event
// attributes, no links or references outside the file (only "#id" inside
// it), no DOCTYPE or entities, no animation. The apps also serve SVGs with
// a sandboxing Content-Security-Policy and show them as images, where
// scripts never run; this check is the first of the two locks.
func checkSVG(b []byte) error {
	d := xml.NewDecoder(bytes.NewReader(b))
	d.Strict = true
	depth, root, inStyle := 0, "", false
	for {
		tok, err := d.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("not a valid SVG (%v)", err)
		}
		switch t := tok.(type) {
		case xml.StartElement:
			name := strings.ToLower(t.Name.Local)
			if depth == 0 {
				if root != "" {
					return errors.New("an SVG has one root element")
				}
				root = name
				if name != "svg" {
					return errors.New("not an SVG (its root isn't <svg>)")
				}
			}
			depth++
			if svgRefused[name] {
				return fmt.Errorf("an SVG can't contain <%s>", t.Name.Local)
			}
			inStyle = name == "style"
			for _, a := range t.Attr {
				if err := svgAttr(a); err != nil {
					return err
				}
			}
		case xml.EndElement:
			depth--
			inStyle = false
		case xml.CharData:
			if inStyle {
				if err := cssValue("<style>", string(t)); err != nil {
					return err
				}
			}
		case xml.Directive:
			return errors.New("an SVG can't have a DOCTYPE or entities")
		case xml.ProcInst:
			if t.Target != "xml" {
				return fmt.Errorf("an SVG can't have <?%s?>", t.Target)
			}
		}
	}
	if root == "" {
		return errors.New("not an SVG (empty)")
	}
	return nil
}

func svgAttr(a xml.Attr) error {
	name := strings.ToLower(a.Name.Local)
	v := strings.TrimSpace(a.Value)
	switch {
	case strings.HasPrefix(name, "on"):
		return fmt.Errorf("an SVG can't have event attributes (%s)", a.Name.Local)
	case name == "href" || name == "src":
		if !strings.HasPrefix(v, "#") {
			return fmt.Errorf("an SVG can only point inside itself (%s=%q)", a.Name.Local, short(v))
		}
	}
	return cssValue(a.Name.Local, v)
}

// cssValue refuses what reaches outside the file from a style or attribute:
// url(…) other than url(#id), @import, javascript: and the like.
func cssValue(where, v string) error {
	low := strings.ToLower(v)
	for _, bad := range []string{"javascript:", "vbscript:", "data:text/html", "@import", "expression("} {
		if strings.Contains(low, bad) {
			return fmt.Errorf("an SVG can't use %s (in %s)", bad, where)
		}
	}
	for rest := low; ; {
		i := strings.Index(rest, "url(")
		if i < 0 {
			return nil
		}
		rest = strings.TrimLeft(rest[i+4:], " \t\n\r'\"")
		if !strings.HasPrefix(rest, "#") {
			return fmt.Errorf("an SVG can only point inside itself (url(…) in %s)", where)
		}
	}
}

func short(s string) string {
	if len(s) > 40 {
		return s[:40] + "…"
	}
	return s
}

package access

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/microcosm-cc/bluemonday"
	"regexp"
	"strings"
)

var htmlPolicy = buildPolicy()

func buildPolicy() *bluemonday.Policy {
	p := bluemonday.NewPolicy()
	p.AllowElements("p", "br", "h1", "h2", "h3", "h4", "h5", "h6", "strong", "em", "u", "s", "blockquote", "pre", "code", "ul", "ol", "li", "hr", "span", "mark", "table", "thead", "tbody", "tr", "th", "td", "img", "a", "sup", "sub")
	p.AllowAttrs("colspan", "rowspan").Matching(regexp.MustCompile(`^[1-9][0-9]?$`)).OnElements("th", "td")
	p.AllowAttrs("start").Matching(regexp.MustCompile(`^[0-9]{1,4}$`)).OnElements("ol")
	p.AllowAttrs("src").Matching(regexp.MustCompile(`^(?:/api/assets/[a-f0-9-]{36}|data:image/(?:png|jpeg|webp);base64,[A-Za-z0-9+/=]+)$`)).OnElements("img")
	p.AllowAttrs("alt").OnElements("img")
	p.AllowAttrs("width", "height").Matching(regexp.MustCompile(`^[1-9][0-9]{0,3}$`)).OnElements("img")
	p.AllowAttrs("href").Matching(regexp.MustCompile(`^(?:https?://|mailto:)[^\s]+$`)).OnElements("a")
	p.AllowStyles("text-align").Matching(regexp.MustCompile(`^(left|right|center|justify)$`)).Globally()
	p.AllowStyles("font-family").Matching(regexp.MustCompile(`^[a-zA-Z ,'-]{1,100}$`)).Globally()
	p.AllowStyles("color", "background-color").Matching(regexp.MustCompile(`^(#[0-9a-fA-F]{3,8}|[a-zA-Z]{1,20}|rgb\([0-9, ]+\))$`)).Globally()
	return p
}
func SanitizeHTML(value string) string { return htmlPolicy.Sanitize(value) }

// Validate the canonical Tiptap JSON against the application's node and mark
// allowlist. Limits also bound recursive processing and editor resource usage.
func ValidateContent(name, content string) error {
	if strings.TrimSpace(name) == "" || len(name) > 255 || len(content) > 1<<20 {
		return errors.New("invalid document size or title")
	}
	var root map[string]any
	if err := json.Unmarshal([]byte(content), &root); err != nil {
		return errors.New("invalid document JSON")
	}
	nodes := 0
	var walk func(map[string]any, int) error
	walk = func(node map[string]any, depth int) error {
		nodes++
		if nodes > 10000 || depth > 30 {
			return errors.New("document too complex")
		}
		kind, _ := node["type"].(string)
		switch kind {
		case "doc", "paragraph", "heading", "text", "hardBreak", "horizontalRule", "blockquote", "bulletList", "orderedList", "listItem", "codeBlock", "dynamicField", "image", "table", "tableRow", "tableCell", "tableHeader":
		default:
			return fmt.Errorf("unsupported node %s", kind)
		}
		if kind == "text" {
			if _, ok := node["text"].(string); !ok {
				return errors.New("invalid text")
			}
		}
		if attrs, ok := node["attrs"].(map[string]any); ok {
			for key, value := range attrs {
				switch key {
				case "id", "name", "fieldType", "required", "placeholder", "options", "defaultValue", "level", "textAlign", "start", "language", "src", "alt", "title", "width", "height", "colspan", "rowspan", "colwidth":
				default:
					return errors.New("unsupported node attribute")
				}
				if key == "src" {
					url, ok := value.(string)
					if !ok || !regexp.MustCompile(`^/api/assets/[a-f0-9-]{36}$`).MatchString(url) {
						return errors.New("unsupported image source")
					}
				}
				if key == "textAlign" && value != nil && value != "left" && value != "right" && value != "center" && value != "justify" {
					return errors.New("invalid alignment")
				}
			}
		}
		if marks, ok := node["marks"].([]any); ok {
			for _, raw := range marks {
				mark, ok := raw.(map[string]any)
				if !ok {
					return errors.New("invalid mark")
				}
				kind, _ := mark["type"].(string)
				switch kind {
				case "bold", "italic", "underline", "strike", "code", "highlight", "textStyle", "link", "superscript", "subscript":
				default:
					return errors.New("unsupported mark")
				}
				if attrs, ok := mark["attrs"].(map[string]any); ok {
					for key, value := range attrs {
						if value == nil {
							continue
						}
						text, ok := value.(string)
						if !ok || len(text) > 2048 {
							return errors.New("invalid mark attribute")
						}
						switch key {
						case "fontFamily":
							if !regexp.MustCompile(`^[a-zA-Z ,'-]{1,100}$`).MatchString(text) {
								return errors.New("invalid font")
							}
						case "color", "backgroundColor":
							if !regexp.MustCompile(`^(#[0-9a-fA-F]{3,8}|[a-zA-Z]{1,20}|rgb\([0-9, ]+\))$`).MatchString(text) {
								return errors.New("invalid color")
							}
						case "href":
							if !(strings.HasPrefix(text, "https://") || strings.HasPrefix(text, "http://") || strings.HasPrefix(text, "mailto:")) {
								return errors.New("invalid link")
							}
						case "target", "rel", "class":
							if key == "class" && text != "" {
								return errors.New("invalid class")
							}
						default:
							return errors.New("unsupported mark attribute")
						}
					}
				}
			}
		}
		if children, ok := node["content"].([]any); ok {
			for _, child := range children {
				object, ok := child.(map[string]any)
				if !ok {
					return errors.New("invalid node")
				}
				if err := walk(object, depth+1); err != nil {
					return err
				}
			}
		}
		return nil
	}
	if root["type"] != "doc" {
		return errors.New("root must be doc")
	}
	return walk(root, 0)
}

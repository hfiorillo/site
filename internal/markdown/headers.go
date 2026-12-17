package markdown

import (
	"encoding/xml"
	"io"
	"strings"

	"github.com/hfiorillo/site/models"
)

// Use the rendered IDs, including Goldmark's disambiguation of repeated headings.
// RawToken also handles void HTML tags without requiring a closing </img>.
func indexArticle(html string) ([]models.Section, map[string]string, error) {
	dec := xml.NewDecoder(strings.NewReader(html))
	dec.Strict = false
	dec.Entity = xml.HTMLEntity
	var sections []models.Section
	alts := make(map[string]string)
	var heading models.Section
	for {
		token, err := dec.RawToken()
		if err == io.EOF {
			return sections, alts, nil
		}
		if err != nil {
			return nil, nil, err
		}
		switch t := token.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "h2", "h3":
				heading = models.Section{ID: attribute(t, "id"), Subsection: t.Name.Local == "h3"}
			case "img":
				if alt := attribute(t, "alt"); alt != "" {
					alts[attribute(t, "src")] = alt
				}
			}
		case xml.CharData:
			if heading.ID != "" {
				heading.Title += string(t)
			}
		case xml.EndElement:
			if t.Name.Local == "h2" || t.Name.Local == "h3" {
				if heading.ID != "" && heading.Title != "" {
					sections = append(sections, heading)
				}
				heading = models.Section{}
			}
		}
	}
}

func attribute(tag xml.StartElement, key string) string {
	for _, attr := range tag.Attr {
		if attr.Name.Local == key {
			return attr.Value
		}
	}
	return ""
}

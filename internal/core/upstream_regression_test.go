package core

import (
	"strings"
	"testing"
)

func TestMarkupScannersPreserveUTF8Offsets(t *testing.T) {
	// These Unicode uppercase letters have a different UTF-8 length when lowercased.
	prefix := "ȺİK"
	html := prefix + "<META name='viewport' content='width=device-width'>"
	tags := htmlMetaTags(html)
	if len(tags) != 1 || html[tags[0].openStart:tags[0].openEnd] != html[len(prefix):] {
		t.Fatalf("invalid meta tag offsets: %#v", tags)
	}
	xml := prefix + "<w:t>普通文本</w:t>"
	runs := xmlTextRuns([]byte(xml), "w:t")
	if len(runs) != 1 || runs[0] != "普通文本" {
		t.Fatalf("invalid XML text runs: %#v", runs)
	}
	svg := "<!--" + prefix + "--><svg/>"
	start, end := svgRootStart(svg)
	if start < 0 || end < start || svg[start:end] != "<svg/>" {
		t.Fatalf("invalid SVG offsets: %d %d", start, end)
	}
	input := prefix + " <script type='text/javascript'>hello</script>"
	blocks := htmlScriptBlocks(input)
	if len(blocks) != 1 || !strings.HasPrefix(input[blocks[0].openStart:], "<script") {
		t.Fatalf("invalid script offsets: %#v", blocks)
	}
}

func TestOOXMLRelationshipRetainsEscapedTarget(t *testing.T) {
	input := []byte(`<Relationships><Relationship Id="rId1" Target="media/a&amp;b.png"/><Relationship Id="rId2" Target="media/missing.png"/></Relationships>`)
	result, count := pruneOOXMLRelationships("word/_rels/document.xml.rels", input, map[string]bool{"word/media/a&b.png": true})
	if count != 1 || !strings.Contains(string(result), "a&amp;b.png") || strings.Contains(string(result), "missing.png") {
		t.Fatalf("relationship lookup damaged a valid escaped target: %d %s", count, result)
	}
}

package parser

import (
	"bytes"

	"github.com/yuin/goldmark/ast"
)

// ElementType represents the type of document element.
type ElementType string

const (
	ElementTypeHeading      ElementType = "heading"
	ElementTypeParagraph    ElementType = "paragraph"
	ElementTypeList         ElementType = "list"
	ElementTypeListItem     ElementType = "list_item"
	ElementTypeCodeBlock    ElementType = "code_block"
	ElementTypeFencedCode   ElementType = "fenced_code"
	ElementTypeBlockquote   ElementType = "blockquote"
	ElementTypeThematicBreak ElementType = "thematic_break"
	ElementTypeLink         ElementType = "link"
	ElementTypeImage        ElementType = "image"
	ElementTypeText         ElementType = "text"
	ElementTypeEmphasis     ElementType = "emphasis"
	ElementTypeStrong       ElementType = "strong"
	ElementTypeCodeSpan     ElementType = "code_span"
	ElementTypeHTMLBlock    ElementType = "html_block"
)

// Element represents a document element.
type Element struct {
	// Type is the element type.
	Type ElementType
	// StartLine is the 1-indexed starting line number.
	StartLine int
	// EndLine is the 1-indexed ending line number.
	EndLine int
	// StartOffset is the byte offset where the element starts.
	StartOffset int
	// EndOffset is the byte offset where the element ends.
	EndOffset int
	// Content is the text content of the element.
	Content string
	// Attributes contains element-specific attributes.
	Attributes map[string]string
	// SectionRef is the section this element belongs to.
	SectionRef string
}

// extractElements extracts all elements from the AST.
func extractElements(root ast.Node, source []byte) []Element {
	var elements []Element
	var currentSection string

	ast.Walk(root, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}

		var elem *Element

		switch n := node.(type) {
		case *ast.Heading:
			elem = extractHeading(n, source)
			currentSection = elem.Attributes["ref"]

		case *ast.Paragraph:
			elem = extractParagraph(n, source)

		case *ast.List:
			elem = extractList(n, source)

		case *ast.FencedCodeBlock:
			elem = extractFencedCode(n, source)

		case *ast.CodeBlock:
			elem = extractCodeBlock(n, source)

		case *ast.Blockquote:
			elem = extractBlockquote(n, source)

		case *ast.ThematicBreak:
			elem = extractThematicBreak(n, source)

		case *ast.Link:
			elem = extractLink(n, source)

		case *ast.Image:
			elem = extractImage(n, source)
		}

		if elem != nil {
			elem.SectionRef = currentSection
			elements = append(elements, *elem)
		}

		return ast.WalkContinue, nil
	})

	return elements
}

func extractHeading(h *ast.Heading, source []byte) *Element {
	startOffset := 0
	endOffset := 0
	if h.Lines().Len() > 0 {
		startOffset = h.Lines().At(0).Start
		endOffset = h.Lines().At(h.Lines().Len() - 1).Stop
	}

	title := GetHeadingText(h, source)
	ref := ""
	for i := 0; i < h.Level; i++ {
		ref += "#"
	}
	ref += " " + title

	return &Element{
		Type:        ElementTypeHeading,
		StartLine:   GetLineNumber(source, startOffset),
		EndLine:     GetLineNumber(source, endOffset),
		StartOffset: startOffset,
		EndOffset:   endOffset,
		Content:     title,
		Attributes: map[string]string{
			"level": string(rune('0' + h.Level)),
			"ref":   ref,
		},
	}
}

func extractParagraph(p *ast.Paragraph, source []byte) *Element {
	startOffset := 0
	endOffset := 0
	if p.Lines().Len() > 0 {
		startOffset = p.Lines().At(0).Start
		endOffset = p.Lines().At(p.Lines().Len() - 1).Stop
	}

	return &Element{
		Type:        ElementTypeParagraph,
		StartLine:   GetLineNumber(source, startOffset),
		EndLine:     GetLineNumber(source, endOffset),
		StartOffset: startOffset,
		EndOffset:   endOffset,
		Content:     GetNodeText(p, source),
		Attributes:  map[string]string{},
	}
}

func extractList(l *ast.List, source []byte) *Element {
	// Get bounds from first and last list items
	startOffset := 0
	endOffset := 0

	if first := l.FirstChild(); first != nil {
		if first.Lines().Len() > 0 {
			startOffset = first.Lines().At(0).Start
		}
	}

	for child := l.FirstChild(); child != nil; child = child.NextSibling() {
		if child.Lines().Len() > 0 {
			endOffset = child.Lines().At(child.Lines().Len() - 1).Stop
		}
	}

	listType := "unordered"
	if l.IsOrdered() {
		listType = "ordered"
	}

	marker := string(l.Marker)

	return &Element{
		Type:        ElementTypeList,
		StartLine:   GetLineNumber(source, startOffset),
		EndLine:     GetLineNumber(source, endOffset),
		StartOffset: startOffset,
		EndOffset:   endOffset,
		Content:     GetNodeText(l, source),
		Attributes: map[string]string{
			"type":   listType,
			"marker": marker,
		},
	}
}

func extractFencedCode(fc *ast.FencedCodeBlock, source []byte) *Element {
	startOffset := 0
	endOffset := 0
	if fc.Lines().Len() > 0 {
		startOffset = fc.Lines().At(0).Start
		endOffset = fc.Lines().At(fc.Lines().Len() - 1).Stop
	}

	// Get code content
	var buf bytes.Buffer
	lines := fc.Lines()
	for i := 0; i < lines.Len(); i++ {
		line := lines.At(i)
		buf.Write(line.Value(source))
	}

	language := string(fc.Language(source))

	return &Element{
		Type:        ElementTypeFencedCode,
		StartLine:   GetLineNumber(source, startOffset),
		EndLine:     GetLineNumber(source, endOffset),
		StartOffset: startOffset,
		EndOffset:   endOffset,
		Content:     buf.String(),
		Attributes: map[string]string{
			"language": language,
		},
	}
}

func extractCodeBlock(cb *ast.CodeBlock, source []byte) *Element {
	startOffset := 0
	endOffset := 0
	if cb.Lines().Len() > 0 {
		startOffset = cb.Lines().At(0).Start
		endOffset = cb.Lines().At(cb.Lines().Len() - 1).Stop
	}

	var buf bytes.Buffer
	lines := cb.Lines()
	for i := 0; i < lines.Len(); i++ {
		line := lines.At(i)
		buf.Write(line.Value(source))
	}

	return &Element{
		Type:        ElementTypeCodeBlock,
		StartLine:   GetLineNumber(source, startOffset),
		EndLine:     GetLineNumber(source, endOffset),
		StartOffset: startOffset,
		EndOffset:   endOffset,
		Content:     buf.String(),
		Attributes:  map[string]string{},
	}
}

func extractBlockquote(bq *ast.Blockquote, source []byte) *Element {
	startOffset := 0
	endOffset := 0

	// Walk children to find bounds
	for child := bq.FirstChild(); child != nil; child = child.NextSibling() {
		if child.Lines().Len() > 0 {
			if startOffset == 0 {
				startOffset = child.Lines().At(0).Start
			}
			endOffset = child.Lines().At(child.Lines().Len() - 1).Stop
		}
	}

	return &Element{
		Type:        ElementTypeBlockquote,
		StartLine:   GetLineNumber(source, startOffset),
		EndLine:     GetLineNumber(source, endOffset),
		StartOffset: startOffset,
		EndOffset:   endOffset,
		Content:     GetNodeText(bq, source),
		Attributes:  map[string]string{},
	}
}

func extractThematicBreak(tb *ast.ThematicBreak, source []byte) *Element {
	startOffset := 0
	if tb.Lines().Len() > 0 {
		startOffset = tb.Lines().At(0).Start
	}

	return &Element{
		Type:        ElementTypeThematicBreak,
		StartLine:   GetLineNumber(source, startOffset),
		EndLine:     GetLineNumber(source, startOffset),
		StartOffset: startOffset,
		EndOffset:   startOffset,
		Content:     "",
		Attributes:  map[string]string{},
	}
}

func extractLink(l *ast.Link, source []byte) *Element {
	startOffset := 0
	endOffset := 0

	// Links don't have Lines(), use segment from text node
	if first := l.FirstChild(); first != nil {
		if text, ok := first.(*ast.Text); ok {
			startOffset = text.Segment.Start
			endOffset = text.Segment.Stop
		}
	}

	return &Element{
		Type:        ElementTypeLink,
		StartLine:   GetLineNumber(source, startOffset),
		EndLine:     GetLineNumber(source, endOffset),
		StartOffset: startOffset,
		EndOffset:   endOffset,
		Content:     GetNodeText(l, source),
		Attributes: map[string]string{
			"destination": string(l.Destination),
			"title":       string(l.Title),
		},
	}
}

func extractImage(img *ast.Image, source []byte) *Element {
	startOffset := 0
	endOffset := 0

	if first := img.FirstChild(); first != nil {
		if text, ok := first.(*ast.Text); ok {
			startOffset = text.Segment.Start
			endOffset = text.Segment.Stop
		}
	}

	return &Element{
		Type:        ElementTypeImage,
		StartLine:   GetLineNumber(source, startOffset),
		EndLine:     GetLineNumber(source, endOffset),
		StartOffset: startOffset,
		EndOffset:   endOffset,
		Content:     GetNodeText(img, source),
		Attributes: map[string]string{
			"source": string(img.Destination),
			"alt":    GetNodeText(img, source),
			"title":  string(img.Title),
		},
	}
}

// GetElementsByType returns all elements of a specific type.
func (d *Document) GetElementsByType(t ElementType) []Element {
	var result []Element
	for _, e := range d.Elements {
		if e.Type == t {
			result = append(result, e)
		}
	}
	return result
}

// GetHeadings returns all heading elements.
func (d *Document) GetHeadings() []Element {
	return d.GetElementsByType(ElementTypeHeading)
}

// GetLinks returns all link elements.
func (d *Document) GetLinks() []Element {
	return d.GetElementsByType(ElementTypeLink)
}

// GetCodeBlocks returns all code block elements (fenced and indented).
func (d *Document) GetCodeBlocks() []Element {
	var result []Element
	for _, e := range d.Elements {
		if e.Type == ElementTypeFencedCode || e.Type == ElementTypeCodeBlock {
			result = append(result, e)
		}
	}
	return result
}

// GetLists returns all list elements.
func (d *Document) GetLists() []Element {
	return d.GetElementsByType(ElementTypeList)
}

// GetElementsInSection returns elements within a specific section.
func (d *Document) GetElementsInSection(sectionRef string) []Element {
	var result []Element
	for _, e := range d.Elements {
		if e.SectionRef == sectionRef {
			result = append(result, e)
		}
	}
	return result
}

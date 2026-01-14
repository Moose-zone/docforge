package parser

import (
	"github.com/yuin/goldmark/ast"
)

// Section represents a document section defined by a heading.
type Section struct {
	// Ref is the section reference (e.g., "## Architecture").
	Ref string
	// Title is the heading text without the '#' prefix.
	Title string
	// Depth is the heading level (1-6).
	Depth int
	// StartLine is the 1-indexed line where the section starts.
	StartLine int
	// EndLine is the 1-indexed line where the section ends (exclusive).
	EndLine int
	// StartOffset is the byte offset where the section starts.
	StartOffset int
	// EndOffset is the byte offset where the section ends.
	EndOffset int
	// Parent is the parent section, if any.
	Parent *Section
	// Children are nested subsections.
	Children []*Section
}

// extractSections extracts all sections from the AST.
func extractSections(root ast.Node, source []byte) []Section {
	var sections []Section
	var sectionStack []*Section

	ast.Walk(root, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}

		heading, ok := node.(*ast.Heading)
		if !ok {
			return ast.WalkContinue, nil
		}

		title := GetHeadingText(heading, source)
		depth := heading.Level
		startOffset := 0
		if heading.Lines().Len() > 0 {
			startOffset = heading.Lines().At(0).Start
		}
		startLine := GetLineNumber(source, startOffset)

		// Build the reference (e.g., "## Architecture")
		ref := ""
		for i := 0; i < depth; i++ {
			ref += "#"
		}
		ref += " " + title

		section := Section{
			Ref:         ref,
			Title:       title,
			Depth:       depth,
			StartLine:   startLine,
			StartOffset: startOffset,
		}

		// Find parent section
		for len(sectionStack) > 0 {
			parent := sectionStack[len(sectionStack)-1]
			if parent.Depth < depth {
				section.Parent = parent
				parent.Children = append(parent.Children, &section)
				break
			}
			// Close previous section at same or higher level
			if len(sections) > 0 {
				prevIdx := len(sections) - 1
				if sections[prevIdx].EndLine == 0 {
					sections[prevIdx].EndLine = startLine
					sections[prevIdx].EndOffset = startOffset
				}
			}
			sectionStack = sectionStack[:len(sectionStack)-1]
		}

		sections = append(sections, section)
		sectionStack = append(sectionStack, &sections[len(sections)-1])

		return ast.WalkContinue, nil
	})

	// Close any remaining open sections
	endOffset := len(source)
	endLine := GetLineNumber(source, endOffset)
	for i := range sections {
		if sections[i].EndLine == 0 {
			sections[i].EndLine = endLine
			sections[i].EndOffset = endOffset
		}
	}

	return sections
}

// FindSectionByRef finds a section by its reference string.
func (d *Document) FindSectionByRef(ref string) *Section {
	for i := range d.Sections {
		if d.Sections[i].Ref == ref {
			return &d.Sections[i]
		}
	}
	return nil
}

// FindSectionByTitle finds a section by its title.
func (d *Document) FindSectionByTitle(title string) *Section {
	for i := range d.Sections {
		if d.Sections[i].Title == title {
			return &d.Sections[i]
		}
	}
	return nil
}

// GetSectionContent returns the content of a section including the heading.
func (d *Document) GetSectionContent(s *Section) []byte {
	if s == nil {
		return nil
	}
	if s.EndOffset > len(d.Source) {
		return d.Source[s.StartOffset:]
	}
	return d.Source[s.StartOffset:s.EndOffset]
}

// GetSectionBody returns the content of a section excluding the heading.
func (d *Document) GetSectionBody(s *Section) []byte {
	if s == nil {
		return nil
	}
	// Find the end of the first line (the heading line)
	start := s.StartOffset
	for start < len(d.Source) && d.Source[start] != '\n' {
		start++
	}
	if start < len(d.Source) {
		start++ // Skip the newline
	}
	if s.EndOffset > len(d.Source) {
		return d.Source[start:]
	}
	return d.Source[start:s.EndOffset]
}

// GetTopLevelSections returns sections at depth 1 (H1).
func (d *Document) GetTopLevelSections() []Section {
	var topLevel []Section
	for _, s := range d.Sections {
		if s.Depth == 1 {
			topLevel = append(topLevel, s)
		}
	}
	return topLevel
}

// GetSectionsByDepth returns all sections at a specific depth.
func (d *Document) GetSectionsByDepth(depth int) []Section {
	var result []Section
	for _, s := range d.Sections {
		if s.Depth == depth {
			result = append(result, s)
		}
	}
	return result
}

package parser

import (
	"bytes"
	"fmt"
	"io"
	"os"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
)

// Document represents a parsed markdown document.
type Document struct {
	// Source is the original markdown content.
	Source []byte
	// AST is the parsed abstract syntax tree.
	AST ast.Node
	// Path is the file path if parsed from file.
	Path string
	// Sections contains the extracted document sections.
	Sections []Section
	// Elements contains all parsed document elements.
	Elements []Element
	// Errors contains any non-fatal parsing errors.
	Errors []ParseError
}

// ParseError represents a non-fatal parsing error.
type ParseError struct {
	Line    int
	Column  int
	Message string
}

func (e ParseError) Error() string {
	return fmt.Sprintf("line %d, column %d: %s", e.Line, e.Column, e.Message)
}

// Parser parses markdown documents with best-effort error recovery.
type Parser struct {
	md goldmark.Markdown
}

// New creates a new markdown parser.
func New() *Parser {
	md := goldmark.New(
		goldmark.WithParserOptions(
			parser.WithAutoHeadingID(),
		),
	)
	return &Parser{md: md}
}

// Parse parses markdown content from a byte slice.
func (p *Parser) Parse(source []byte) (*Document, error) {
	doc := &Document{
		Source: source,
	}

	// Parse with goldmark
	reader := text.NewReader(source)
	doc.AST = p.md.Parser().Parse(reader)

	// Extract sections
	doc.Sections = extractSections(doc.AST, source)

	// Extract elements
	doc.Elements = extractElements(doc.AST, source)

	return doc, nil
}

// ParseFile parses a markdown file.
func (p *Parser) ParseFile(path string) (*Document, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read file %s: %w", path, err)
	}

	doc, err := p.Parse(data)
	if err != nil {
		return nil, err
	}
	doc.Path = path
	return doc, nil
}

// ParseReader parses markdown content from an io.Reader.
func (p *Parser) ParseReader(r io.Reader) (*Document, error) {
	var buf bytes.Buffer
	if _, err := io.Copy(&buf, r); err != nil {
		return nil, fmt.Errorf("failed to read content: %w", err)
	}
	return p.Parse(buf.Bytes())
}

// GetHeadingText returns the text content of a heading node.
func GetHeadingText(heading *ast.Heading, source []byte) string {
	var buf bytes.Buffer
	for child := heading.FirstChild(); child != nil; child = child.NextSibling() {
		if textNode, ok := child.(*ast.Text); ok {
			buf.Write(textNode.Segment.Value(source))
		}
	}
	return buf.String()
}

// GetNodeText returns the text content of any node.
func GetNodeText(node ast.Node, source []byte) string {
	var buf bytes.Buffer
	collectText(node, source, &buf)
	return buf.String()
}

func collectText(node ast.Node, source []byte, buf *bytes.Buffer) {
	if textNode, ok := node.(*ast.Text); ok {
		buf.Write(textNode.Segment.Value(source))
	}
	for child := node.FirstChild(); child != nil; child = child.NextSibling() {
		collectText(child, source, buf)
	}
}

// GetLineNumber returns the 1-indexed line number for a byte offset.
func GetLineNumber(source []byte, offset int) int {
	line := 1
	for i := 0; i < offset && i < len(source); i++ {
		if source[i] == '\n' {
			line++
		}
	}
	return line
}

// GetColumn returns the 1-indexed column number for a byte offset.
func GetColumn(source []byte, offset int) int {
	col := 1
	for i := offset - 1; i >= 0 && source[i] != '\n'; i-- {
		col++
	}
	return col
}

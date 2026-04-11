// Package parsers provides document parsing implementations for RAG ingestion
//
// Supported formats:
//   - Text files (.txt)
//   - Markdown (.md, .markdown)
//   - JSON (.json)
//   - CSV (.csv)
//   - PDF (.pdf) - requires external library
//   - Word (.docx)
//   - HTML (.html, .htm)
//
// Usage:
//
//	registry := ingestion.NewParserRegistry()
//	registry.Register(".pdf", parsers.NewPDFParser())
//	registry.Register(".docx", parsers.NewWordParser())
//
//	parser, err := registry.GetParser("document.pdf")
//	if err != nil {
//	    return err
//	}
//
//	doc, err := parser.Parse(ctx, content, "document.pdf")
package parsers

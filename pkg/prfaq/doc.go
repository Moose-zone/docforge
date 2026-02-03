// Package prfaq provides the SDK for PR/FAQ document generation workflow.
//
// The prfaq package allows programmatic access to the PR/FAQ workflow, which
// transforms user writing prompts into Amazon-style PR/FAQ documents. The
// workflow automatically generates research artifacts, scores them for quality,
// builds a structured document, and creates a citations page.
//
// # Basic Usage
//
//	client, err := prfaq.NewClient(".")
//	if err != nil {
//	    log.Fatal(err)
//	}
//
//	sessionID, err := client.Start(ctx, "Your feature description...", func(status *prfaq.Status) {
//	    fmt.Printf("Stage: %s (%.0f%%)\n", status.Stage, status.Progress*100)
//	})
//	if err != nil {
//	    log.Fatal(err)
//	}
//
//	doc, err := client.WaitForDocument(ctx, sessionID)
//	if err != nil {
//	    log.Fatal(err)
//	}
//
//	fmt.Println(doc.Title)
//
// # Features
//
//   - Automatic research generation via web search and LLM synthesis
//   - Quality scoring of research artifacts (0.0-1.0 scale)
//   - Complete PR/FAQ document with all standard sections
//   - Citations page linking claims to supporting research
//   - Section regeneration without restarting workflow
//   - Progress tracking via callbacks
//
// # Document Sections
//
// The generated PR/FAQ document includes:
//   - Headline: Main press release headline
//   - Subheadline: Secondary headline with additional context
//   - Summary: Executive summary paragraph
//   - Problem: Customer pain point description
//   - Solution: How the product solves the problem
//   - Customer Quote: Fictional customer testimonial
//   - Call to Action: Next steps for readers
//   - FAQs: Customer and internal frequently asked questions
//   - Citations: References to supporting research
//
// # Error Handling
//
// The workflow handles errors gracefully - research failures and quality
// scoring issues are logged but don't stop document generation. Claims
// without supporting research are marked as [unverified] in the document.
package prfaq

package stringutils

import "strings"

type PRTemplateResult struct {
	Title     string
	Body      string
	Reviewers []string
	Assignees []string
}

func ParsePRTemplate(s string) PRTemplateResult {
	lines := strings.Split(strings.Trim(s, "\n"), "\n")

	// Trim whitespace from each line but preserve structure
	var trimmedLines []string
	for _, line := range lines {
		trimmedLines = append(trimmedLines, strings.TrimSpace(line))
	}

	// Remove trailing empty lines to find actual content
	for len(trimmedLines) > 0 && trimmedLines[len(trimmedLines)-1] == "" {
		trimmedLines = trimmedLines[:len(trimmedLines)-1]
	}

	result := PRTemplateResult{}

	if len(trimmedLines) > 0 && trimmedLines[0] != "" {
		result.Title = trimmedLines[0]
	}
	if len(trimmedLines) > 1 {
		reviewerStr := trimmedLines[1]
		if reviewerStr != "" {
			for r := range strings.SplitSeq(reviewerStr, ",") {
				if trimmed := strings.TrimSpace(r); trimmed != "" {
					result.Reviewers = append(result.Reviewers, trimmed)
				}
			}
		}
	}
	if len(trimmedLines) > 2 {
		assigneeStr := trimmedLines[2]
		if assigneeStr != "" {
			for a := range strings.SplitSeq(assigneeStr, ",") {
				if trimmed := strings.TrimSpace(a); trimmed != "" {
					result.Assignees = append(result.Assignees, trimmed)
				}
			}
		}
	}
	if len(trimmedLines) > 3 {
		// Find the first non-empty line for the body
		var bodyLines []string
		for _, line := range trimmedLines[3:] {
			if line != "" {
				bodyLines = append(bodyLines, line)
			}
		}
		if len(bodyLines) > 0 {
			result.Body = strings.Join(bodyLines, "\n")
		}
	}

	return result
}

package stringutils

import (
	"reflect"
	"testing"
)

func TestParsePRTemplate(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  PRTemplateResult
	}{
		{
			name:  "empty_input",
			input: "",
			want:  PRTemplateResult{},
		},
		{
			name:  "whitespace_only",
			input: "   \n\n  \t  \n   ",
			want:  PRTemplateResult{},
		},
		{
			name:  "title_only",
			input: "Fix bug in authentication",
			want: PRTemplateResult{
				Title:     "Fix bug in authentication",
				Reviewers: nil,
				Assignees: nil,
				Body:      "",
			},
		},
		{
			name: "title_with_empty_lines",
			input: `

Fix bug in authentication

			`,
			want: PRTemplateResult{
				Title:     "Fix bug in authentication",
				Reviewers: nil,
				Assignees: nil,
				Body:      "",
			},
		},
		{
			name: "title_and_single_reviewer",
			input: `Fix bug in authentication
john-doe`,
			want: PRTemplateResult{
				Title:     "Fix bug in authentication",
				Reviewers: []string{"john-doe"},
				Assignees: nil,
				Body:      "",
			},
		},
		{
			name: "title_and_multiple_reviewers",
			input: `Fix bug in authentication
john-doe,jane-smith,@org/security-team`,
			want: PRTemplateResult{
				Title:     "Fix bug in authentication",
				Reviewers: []string{"john-doe", "jane-smith", "@org/security-team"},
				Assignees: nil,
				Body:      "",
			},
		},
		{
			name: "title_and_reviewers_with_spaces",
			input: `Fix bug in authentication
john-doe, jane-smith , @org/security-team  ,  bob-wilson`,
			want: PRTemplateResult{
				Title:     "Fix bug in authentication",
				Reviewers: []string{"john-doe", "jane-smith", "@org/security-team", "bob-wilson"},
				Assignees: nil,
				Body:      "",
			},
		},
		{
			name: "title_reviewers_and_assignees",
			input: `Fix bug in authentication
john-doe,jane-smith
alice-cooper,bob-dylan`,
			want: PRTemplateResult{
				Title:     "Fix bug in authentication",
				Reviewers: []string{"john-doe", "jane-smith"},
				Assignees: []string{"alice-cooper", "bob-dylan"},
				Body:      "",
			},
		},
		{
			name: "complete_template",
			input: `Fix bug in authentication
john-doe,jane-smith
alice-cooper
This PR fixes a critical authentication bug that was causing users to be logged out unexpectedly.`,
			want: PRTemplateResult{
				Title:     "Fix bug in authentication",
				Reviewers: []string{"john-doe", "jane-smith"},
				Assignees: []string{"alice-cooper"},
				Body:      "This PR fixes a critical authentication bug that was causing users to be logged out unexpectedly.",
			},
		},
		{
			name: "multiline_body",
			input: `Fix bug in authentication
john-doe
alice-cooper
This PR fixes a critical authentication bug.

The issue was in the token validation logic.
It now properly handles edge cases.`,
			want: PRTemplateResult{
				Title:     "Fix bug in authentication",
				Reviewers: []string{"john-doe"},
				Assignees: []string{"alice-cooper"},
				Body:      "This PR fixes a critical authentication bug.\nThe issue was in the token validation logic.\nIt now properly handles edge cases.",
			},
		},
		{
			name: "empty_reviewers_line",
			input: `Fix bug in authentication

alice-cooper
This is the body`,
			want: PRTemplateResult{
				Title:     "Fix bug in authentication",
				Reviewers: nil,
				Assignees: []string{"alice-cooper"},
				Body:      "This is the body",
			},
		},
		{
			name: "empty_assignees_line",
			input: `Fix bug in authentication
john-doe

This is the body`,
			want: PRTemplateResult{
				Title:     "Fix bug in authentication",
				Reviewers: []string{"john-doe"},
				Assignees: nil,
				Body:      "This is the body",
			},
		},
		{
			name: "trailing_commas",
			input: `Fix bug in authentication
john-doe,jane-smith,
alice-cooper,bob-dylan,
Body content`,
			want: PRTemplateResult{
				Title:     "Fix bug in authentication",
				Reviewers: []string{"john-doe", "jane-smith"},
				Assignees: []string{"alice-cooper", "bob-dylan"},
				Body:      "Body content",
			},
		},
		{
			name: "single_comma_only",
			input: `Fix bug in authentication
,
,
Body content`,
			want: PRTemplateResult{
				Title:     "Fix bug in authentication",
				Reviewers: nil,
				Assignees: nil,
				Body:      "Body content",
			},
		},
		{
			name: "complex_with_extra_whitespace",
			input: `

   Fix bug in authentication   

  john-doe , jane-smith,  @org/team  

   alice-cooper,   bob-dylan   

This is a complex body with multiple lines.

It has empty lines and various formatting.
Final line here.

			`,
			want: PRTemplateResult{
				Title:     "Fix bug in authentication",
				Body:      "alice-cooper,   bob-dylan\nThis is a complex body with multiple lines.\nIt has empty lines and various formatting.\nFinal line here.",
				Reviewers: nil,
				Assignees: []string{"john-doe", "jane-smith", "@org/team"},
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := ParsePRTemplate(test.input)
			if !reflect.DeepEqual(got, test.want) {
				t.Errorf("ParsePRTemplate(%q) = %v, want %v", test.input, got, test.want)
			}
		})
	}
}

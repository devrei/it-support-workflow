package httpapp

import (
	"slices"

	"github.com/devrei/it-support-workflow/internal/intake"
)

func validateSubmission(submission intake.Submission) string {
	switch {
	case len(submission.Requester) < 1 || len(submission.Requester) > 60:
		return "Use a fictional display name between 1 and 60 characters."
	case len(submission.Department) < 1 || len(submission.Department) > 60:
		return "Enter a fictional department between 1 and 60 characters."
	case len(submission.Title) < 4 || len(submission.Title) > 100:
		return "Summarize the issue in 4 to 100 characters."
	case len(submission.Request) < 12 || len(submission.Request) > 800:
		return "Describe the issue in 12 to 800 characters."
	case !slices.Contains(intake.Categories, submission.Category):
		return "Choose one of the available service areas."
	case !slices.Contains(intake.RequestKinds, submission.RequestKind):
		return "Choose the kind of help you need."
	case !slices.Contains(intake.Impacts, submission.Impact):
		return "Choose how broadly the issue affects work."
	case !slices.Contains(intake.Urgencies, submission.Urgency):
		return "Choose the urgency that best describes the work impact."
	default:
		return ""
	}
}

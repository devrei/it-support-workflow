package intake

// RoutingDecision contains policy-owned fields that requesters cannot set.
type RoutingDecision struct {
	TicketType   string
	Priority     string
	SupportLevel string
	Queue        string
	SLATarget    string
}

// RequestKinds, Impacts, and Urgencies are the closed intake vocabularies used
// by both HTML controls and server-side validation.
var (
	RequestKinds = []string{
		"Something is broken",
		"Access or change request",
		"How-to or information",
		"Security concern",
	}

	Impacts = []string{
		"One person",
		"A team",
		"Organization-wide",
	}

	Urgencies = []string{
		"Workaround available",
		"Work blocked",
		"Time-critical operations",
	}
)

// Route keeps triage deterministic and inspectable. Requesters describe the
// situation; the service desk owns the operational priority and assignment.
func Route(submission Submission) RoutingDecision {
	ticketType := ticketTypeFor(submission)
	priority := priorityFor(submission)
	queue := queueFor(submission.Category)
	supportLevel := "Tier 1"

	if submission.Impact != "One person" ||
		submission.Urgency == "Time-critical operations" ||
		ticketType == "Security event" ||
		submission.Category == "Permissions and access" ||
		submission.Category == "Service outage" {
		supportLevel = "Tier 2"
	}

	return RoutingDecision{
		TicketType:   ticketType,
		Priority:     priority,
		SupportLevel: supportLevel,
		Queue:        queue,
		SLATarget:    slaFor(priority),
	}
}

func ticketTypeFor(submission Submission) string {
	if submission.RequestKind == "Security concern" || submission.Category == "Security concern" {
		return "Security event"
	}
	if submission.RequestKind == "Access or change request" &&
		(submission.Category == "Identity and access" || submission.Category == "Permissions and access") {
		return "Access request"
	}
	if submission.RequestKind == "Something is broken" || submission.Category == "Service outage" {
		return "Incident"
	}
	return "Service request"
}

func priorityFor(submission Submission) string {
	if submission.Category == "Security concern" || submission.RequestKind == "Security concern" {
		if submission.Urgency == "Time-critical operations" || submission.Impact == "Organization-wide" {
			return "Critical"
		}
		return "High"
	}
	if submission.Category == "Service outage" && submission.Impact == "Organization-wide" {
		return "Critical"
	}

	impactScore := map[string]int{"One person": 0, "A team": 1, "Organization-wide": 2}[submission.Impact]
	urgencyScore := map[string]int{"Workaround available": 0, "Work blocked": 1, "Time-critical operations": 2}[submission.Urgency]
	switch impactScore + urgencyScore {
	case 0:
		return "Low"
	case 1, 2:
		return "Medium"
	case 3:
		return "High"
	default:
		return "Critical"
	}
}

func queueFor(category string) string {
	switch category {
	case "Identity and access", "Permissions and access":
		return "Identity & Access"
	case "Software and licensing":
		return "Application Support"
	case "Device support":
		return "Endpoint Engineering"
	case "Network and VPN", "Service outage":
		return "Network Operations"
	case "Security concern":
		return "Security Operations"
	default:
		return "Service Desk"
	}
}

func slaFor(priority string) string {
	switch priority {
	case "Critical":
		return "15 minutes"
	case "High":
		return "1 hour"
	case "Medium":
		return "4 business hours"
	default:
		return "1 business day"
	}
}

package intake

import "testing"

func TestRoute(t *testing.T) {
	tests := []struct {
		name       string
		submission Submission
		want       RoutingDecision
	}{
		{
			name: "single-user issue with workaround stays at service desk",
			submission: Submission{Category: "Email and collaboration", RequestKind: "Something is broken",
				Impact: "One person", Urgency: "Workaround available"},
			want: RoutingDecision{"Incident", "Low", "Tier 1", "Service Desk", "1 business day"},
		},
		{
			name: "blocked access request routes to identity specialists",
			submission: Submission{Category: "Permissions and access", RequestKind: "Access or change request",
				Impact: "One person", Urgency: "Work blocked"},
			want: RoutingDecision{"Access request", "Medium", "Tier 2", "Identity & Access", "4 business hours"},
		},
		{
			name: "team network incident escalates",
			submission: Submission{Category: "Network and VPN", RequestKind: "Something is broken",
				Impact: "A team", Urgency: "Time-critical operations"},
			want: RoutingDecision{"Incident", "High", "Tier 2", "Network Operations", "1 hour"},
		},
		{
			name: "organization outage is critical",
			submission: Submission{Category: "Service outage", RequestKind: "Something is broken",
				Impact: "Organization-wide", Urgency: "Work blocked"},
			want: RoutingDecision{"Incident", "Critical", "Tier 2", "Network Operations", "15 minutes"},
		},
		{
			name: "security concern cannot be downgraded",
			submission: Submission{Category: "Security concern", RequestKind: "Security concern",
				Impact: "One person", Urgency: "Workaround available"},
			want: RoutingDecision{"Security event", "High", "Tier 2", "Security Operations", "1 hour"},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := Route(test.submission); got != test.want {
				t.Fatalf("Route() = %#v, want %#v", got, test.want)
			}
		})
	}
}

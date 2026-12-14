package main

import "testing"

func intPtr(v int) *int {
	return &v
}

func TestMapTransactionStatus(t *testing.T) {
	tests := []struct {
		name        string
		statusCode  *int
		description string
		want        *int
	}{
		{name: "sent code 19", statusCode: intPtr(19), description: "Sent", want: intPtr(0)},
		{name: "accepted code 37", statusCode: intPtr(37), description: "Accepted", want: intPtr(0)},
		{name: "delivered code 20", statusCode: intPtr(20), description: "Delivered", want: intPtr(2)},
		{name: "failed code 21", statusCode: intPtr(21), description: "Failed", want: intPtr(3)},
		{name: "cancelled code 22", statusCode: intPtr(22), description: "Cancelled", want: intPtr(1)},
		{name: "rejected code 40", statusCode: intPtr(40), description: "Rejected", want: intPtr(1)},
		{name: "cancelled description fallback with nil code", statusCode: nil, description: "Cancelled", want: intPtr(1)},
		{name: "canceled US spelling fallback", statusCode: intPtr(999), description: " Canceled ", want: intPtr(1)},
		{name: "rejected description fallback", statusCode: intPtr(999), description: "rejected", want: intPtr(1)},
		{name: "expired description fallback", statusCode: intPtr(999), description: "Expired", want: intPtr(3)},
		{name: "undelivered description fallback", statusCode: nil, description: "Undelivered", want: intPtr(3)},
		{name: "delivered description fallback", statusCode: nil, description: "Delivered", want: intPtr(2)},
		{name: "sent description fallback", statusCode: nil, description: "Sent", want: intPtr(0)},
		{name: "unknown status stays nil", statusCode: intPtr(999), description: "Pending", want: nil},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := mapTransactionStatus(tc.statusCode, tc.description)
			if tc.want == nil {
				if got != nil {
					t.Fatalf("expected nil, got %d", *got)
				}
				return
			}
			if got == nil {
				t.Fatalf("expected %d, got nil", *tc.want)
			}
			if *got != *tc.want {
				t.Fatalf("expected %d, got %d", *tc.want, *got)
			}
		})
	}
}

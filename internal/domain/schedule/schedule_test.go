package schedule

import "testing"

func TestWeekday_IsValid(t *testing.T) {
	tests := []struct {
		name string
		w    Weekday
		want bool
	}{
		{"Monday", Monday, true},
		{"Tuesday", Tuesday, true},
		{"Wednesday", Wednesday, true},
		{"Thursday", Thursday, true},
		{"Friday", Friday, true},
		{"Saturday", Saturday, true},
		{"Sunday", Sunday, true},
		{"zero", 0, false},
		{"eight", 8, false},
		{"negative", -1, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.w.IsValid(); got != tt.want {
				t.Errorf("Weekday(%d).IsValid() = %v, want %v", tt.w, got, tt.want)
			}
		})
	}
}

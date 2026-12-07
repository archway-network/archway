package cli

import "testing"

func TestEstimateFeesArgCount(t *testing.T) {
	cmd := getQueryEstimateTxFeesCmd()
	for _, tc := range []struct {
		name string
		args []string
		wantErr bool
	}{
		{"missing", nil, true},
		{"gas only", []string{"100000"}, false},
		{"gas and contract", []string{"100000", "contract"}, false},
		{"extra", []string{"100000", "contract", "unexpected"}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := cmd.Args(cmd, tc.args); (err != nil) != tc.wantErr {
				t.Fatalf("Args(%v) = %v, want error: %v", tc.args, err, tc.wantErr)
			}
		})
	}
}

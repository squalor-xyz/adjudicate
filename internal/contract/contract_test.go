// SPDX-License-Identifier: GPL-3.0-or-later

package contract

import (
	"errors"
	"testing"
)

func TestCheckRefusesOnlyAPinThatDiffers(t *testing.T) {
	two, one, zero := 2, Version, 0
	tests := []struct {
		name    string
		pin     *int
		wantErr bool
	}{
		{"no pin", nil, false},
		{"pin equal to the running version", &one, false},
		{"pin to a later version", &two, true},
		{"pin to a non-positive version is not this version either", &zero, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Check(tt.pin)
			if tt.wantErr != (err != nil) {
				t.Fatalf("Check = %v, want error: %v", err, tt.wantErr)
			}
			if err != nil && !errors.Is(err, ErrMismatch) {
				t.Errorf("error %v does not match ErrMismatch", err)
			}
		})
	}
}

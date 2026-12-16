// SPDX-License-Identifier: GPL-3.0-or-later

package commands

import (
	"testing"
)

func TestCheckInputAcceptsAQuery(t *testing.T) {
	for _, q := range []string{"cache", " cache layer ", "-x", "a"} {
		if err := (CheckInput{Query: q}).Check(); err != nil {
			t.Errorf("Check(%q) = %v, want nil", q, err)
		}
	}
}

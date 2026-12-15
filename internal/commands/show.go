// SPDX-License-Identifier: GPL-3.0-or-later

package commands

import (
	"errors"
	"fmt"

	"github.com/squalor-xyz/adjudicate/internal/model"
	"github.com/squalor-xyz/adjudicate/internal/store"
)

// Show returns the record with id as stored. A missing ID or a duplicated one
// is the store's error (store.ErrNotFound, store.ErrDuplicateID): an ordinary
// failure, not a usage error.
func Show(st *store.Store, id int) (model.Record, error) {
	record, err := st.Get(id)
	if errors.Is(err, store.ErrNotFound) {
		if hint := store.SiblingHint(st.SiblingsWith(id)); hint != "" {
			err = fmt.Errorf("%w%s", err, hint)
		}
	}
	return record, err
}

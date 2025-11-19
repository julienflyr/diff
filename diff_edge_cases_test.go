/* This Source Code Form is subject to the terms of the Mozilla Public
 * License, v. 2.0. If a copy of the MPL was not distributed with this
 * file, You can obtain one at http://mozilla.org/MPL/2.0/. */

package diff_test

import (
	"testing"

	"github.com/r3labs/diff/v3"
	"github.com/stretchr/testify/assert"
)

type circularStruct struct {
	ID    int               `diff:"id"`
	Child *circularStruct `diff:"child"`
}

func TestCircularStruct(t *testing.T) {
	a := &circularStruct{ID: 1}
	a.Child = a

	b := &circularStruct{ID: 1}
	b.Child = b

	_, err := diff.Diff(a, b)
	assert.Nil(t, err, "Diffing circular structs should not result in an error")
}

func TestConcurrency(t *testing.T) {
	differ, err := diff.NewDiffer()
	assert.NoError(t, err)

	for i := 0; i < 100; i++ {
		go func() {
			a := map[string]int{"a": 1}
			b := map[string]int{"a": 2}

			_, err := differ.Diff(a, b)
			assert.NoError(t, err)
		}()
	}
}

/* This Source Code Form is subject to the terms of the Mozilla Public
 * License, v. 2.0. If a copy of the MPL was not distributed with this
 * file, You can obtain one at http://mozilla.org/MPL/2.0/. */

package binding_tests

import (
	"testing"

	"github.com/NordSecurity/uniffi-bindgen-go/binding_tests/generated/issue88"
	"github.com/stretchr/testify/assert"
)

// Ensure map keys that are not comparable in Go are still generated into compilable bindings.
// https://github.com/NordSecurity/uniffi-bindgen-go/pull/88

func TestIssue88RecordMapKey(t *testing.T) {
	input := issue88.MapKeyWithBytesString{
		{
			Key: issue88.KeyWithBytes{
				Key: []byte{1, 2, 3, 4},
			},
			Value: "value",
		},
	}

	output := issue88.EchoRecordKeyMap(input)
	if assert.Len(t, output, 1) {
		assert.Equal(t, input[0].Key.Key, output[0].Key.Key)
		assert.Equal(t, input[0].Value, output[0].Value)
	}
}

func TestIssue88SequenceMapKey(t *testing.T) {
	input := issue88.MapSequenceUint32String{
		{
			Key:   []uint32{10, 20, 30},
			Value: "value",
		},
	}

	output := issue88.EchoSequenceKeyMap(input)
	if assert.Len(t, output, 1) {
		assert.Equal(t, input[0].Key, output[0].Key)
		assert.Equal(t, input[0].Value, output[0].Value)
	}
}

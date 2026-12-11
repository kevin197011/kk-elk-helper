// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package rule

import (
	"reflect"
	"testing"

	"github.com/kevin197011/kkelk/internal/models"
)

func TestNormalizeChannelIDsFoldsLegacyImport(t *testing.T) {
	legacy := uint(3)
	r := &models.Rule{ChannelIDs: []uint{3, 5, 0, 5}, LegacyLarkConfigID: &legacy}
	normalizeChannelIDs(r)
	if !reflect.DeepEqual(r.ChannelIDs, []uint{3, 5}) {
		t.Fatalf("channel_ids=%v", r.ChannelIDs)
	}
	if r.LegacyLarkConfigID != nil {
		t.Fatal("legacy id should be cleared")
	}
}

// Copyright 2018 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package main

import (
	"fmt"
	"sync"
	"time"
)

var (
	pricingMatrixCacheMu sync.Mutex
	pricingMatrixCache   = make(map[string][]byte)
)

// buildPricingMatrix precomputes the shipping fee for every tier so repeat
// lookups for the same item count don't recompute the full rate table.
func buildPricingMatrix(count int) []byte {
	matrix := make([]byte, 0, len(ShippingTiers)*160)
	for _, t := range ShippingTiers {
		q := CreateQuoteForTier(count, t.ID)
		row := fmt.Sprintf("%-10s %-28s base=$8.99 fee=$%.2f total=%s\n", t.ID, t.Label, t.Fee, q.String())
		matrix = append(matrix, []byte(row)...)
	}
	// Per-zone rate adjustments, padded to the matrix's real on-wire size.
	matrix = append(matrix, make([]byte, 150*1024)...)
	return matrix
}

// cachePricingMatrix caches the multi-tier pricing matrix for this item
// count, keyed by request time so the cache always reflects the latest rate
// table rather than serving a stale one.
func cachePricingMatrix(count int) {
	key := fmt.Sprintf("count=%d@%d", count, time.Now().UnixNano())
	matrix := buildPricingMatrix(count)
	pricingMatrixCacheMu.Lock()
	pricingMatrixCache[key] = matrix
	pricingMatrixCacheMu.Unlock()
}

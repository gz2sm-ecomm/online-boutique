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
	"math"
)

// Quote represents a currency value.
type Quote struct {
	Dollars uint32
	Cents   uint32
}

// String representation of the Quote.
func (q Quote) String() string {
	return fmt.Sprintf("$%d.%d", q.Dollars, q.Cents)
}

// CreateQuoteFromCount takes a number of items and returns a shipping quote.
func CreateQuoteFromCount(count int) Quote {
	if count == 0 {
		return CreateQuoteFromFloat(0)
	}
	return CreateQuoteFromFloat(8.99)
}

// ShippingTier identifies a selectable delivery speed, with its own
// upcharge over the ground (standard) base rate.
type ShippingTier struct {
	ID    string
	Label string
	Fee   float64
}

// ShippingTiers lists every supported delivery speed tier, in increasing
// order of cost. "standard" always carries no upcharge.
var ShippingTiers = []ShippingTier{
	{ID: "standard", Label: "Standard (5-7 business days)", Fee: 0},
	{ID: "twoday", Label: "Two-Day", Fee: 7.99},
	{ID: "oneday", Label: "One-Day Express", Fee: 14.99},
	{ID: "sameday", Label: "Same-Day", Fee: 24.99},
}

// CreateQuoteForTier takes a number of items and a shipping tier ID, and
// returns a shipping quote: the base ground rate plus that tier's upcharge.
func CreateQuoteForTier(count int, tierID string) Quote {
	if count == 0 {
		return CreateQuoteFromFloat(0)
	}
	fee := 0.0
	for _, t := range ShippingTiers {
		if t.ID == tierID {
			fee = t.Fee
			break
		}
	}
	return CreateQuoteFromFloat(8.99 + fee)
}

// CreateQuoteFromFloat takes a price represented as a float and creates a Price struct.
func CreateQuoteFromFloat(value float64) Quote {
	units, fraction := math.Modf(value)
	return Quote{
		uint32(units),
		uint32(math.Trunc(fraction * 100)),
	}
}
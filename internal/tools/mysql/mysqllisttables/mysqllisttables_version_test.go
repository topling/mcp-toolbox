// Copyright 2026 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package mysqllisttables

import (
	"strings"
	"testing"
)

func TestNeedsJSONArrayAggCompat(t *testing.T) {
	tcs := []struct {
		version string
		want    bool
	}{
		// MySQL: JSON_ARRAYAGG was added in 5.7.22.
		{"5.7.18", true},
		{"5.7.18-log", true},
		{"5.7.18-0ubuntu0.16.04.1", true},
		{"5.7.21", true},
		{"5.7.22", false},
		{"5.7.44", false},
		{"5.6.51-log", true},
		{"5.5.62", true},
		{"8.0.11", false},
		{"8.0.36", false},
		{"8.4.0", false},
		{"8.0.32-0ubuntu0.22.04.2", false},
		// Unknown versions use the compat path rather than risk a hard failure.
		{"", true},
		{"unknown", true},
	}
	for _, tc := range tcs {
		t.Run(tc.version, func(t *testing.T) {
			if got := needsJSONArrayAggCompat(tc.version); got != tc.want {
				t.Fatalf("needsJSONArrayAggCompat(%q) = %v, want %v", tc.version, got, tc.want)
			}
		})
	}
}

func TestListTablesStatementSelection(t *testing.T) {
	if !strings.Contains(listTablesStatement, "JSON_ARRAYAGG") {
		t.Fatal("upstream statement no longer uses JSON_ARRAYAGG; revisit the compatibility gate")
	}
	if strings.Contains(listTablesStatementCompat, "JSON_ARRAYAGG") {
		t.Fatal("compat statement must not use JSON_ARRAYAGG")
	}
	if !strings.Contains(listTablesStatementCompat, "GROUP_CONCAT") {
		t.Fatal("compat statement should use GROUP_CONCAT")
	}
	if !strings.Contains(listTablesStatementCompat, "CAST(CONCAT('[', GROUP_CONCAT") {
		t.Fatal("compat statement should cast GROUP_CONCAT output to JSON")
	}
}

// SPDX-License-Identifier: Apache-2.0

// Copyright 2026 Cisco Systems, Inc. and their affiliates

// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at

// http://www.apache.org/licenses/LICENSE-2.0

// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package search

import (
	"strings"
)

// BuildFTSQuery expands query terms using synonym map and builds FTS5 query string.
func BuildFTSQuery(input string, synonyms map[string]string) string {
	tokens := strings.Fields(strings.ToLower(input))
	var parts []string

	for _, tok := range tokens {
		if exp, ok := synonyms[tok]; ok {
			alternatives := []string{quotePathTerm(tok)}
			for _, term := range strings.Fields(exp) {
				alternatives = append(alternatives, quotePathTerm(term))
			}
			parts = append(parts, "("+strings.Join(alternatives, " OR ")+")")
		} else {
			parts = append(parts, quotePathTerm(tok))
		}
	}

	return strings.Join(parts, " ")
}

// Keep the components of an API or NaC path together as one FTS5 phrase.
func quotePathTerm(term string) string {
	if !strings.ContainsAny(term, "/.-") {
		return term
	}
	return `"` + strings.ReplaceAll(term, `"`, `""`) + `"`
}

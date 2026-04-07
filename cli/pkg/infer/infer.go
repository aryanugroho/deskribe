package infer

import (
	"fmt"
	"strings"

	"github.com/aryanugroho/deskribe/cli/pkg/spec"
)

// InferRelations scans all tables for fields ending in `_id` and attempts
// to match them to existing table names using naming conventions.
// Returns additional relations with confidence scores.
func InferRelations(tables []spec.TableDef, existingRelations []spec.Relation) []spec.Relation {
	// Build a set of table names for fast lookup
	tableNames := make(map[string]bool)
	for _, t := range tables {
		tableNames[t.Name] = true
	}

	// Build a set of already-known relations to avoid duplicates
	knownRelations := make(map[string]bool)
	for _, r := range existingRelations {
		key := r.From + "->" + r.To
		knownRelations[key] = true
	}

	var inferred []spec.Relation

	for _, table := range tables {
		for _, field := range table.Fields {
			if !strings.HasSuffix(field.Name, "_id") {
				continue
			}

			// user_id → users, order_id → orders, category_id → categories
			baseName := strings.TrimSuffix(field.Name, "_id")
			candidates := []string{
				baseName + "s",  // user_id → users
				baseName,       // user_id → user (singular table name)
				baseName + "es", // address_id → addresses
			}

			// Special case: strip trailing 'y' and add 'ies' (category_id → categories)
			if strings.HasSuffix(baseName, "y") {
				candidates = append(candidates, strings.TrimSuffix(baseName, "y")+"ies")
			}

			for _, candidate := range candidates {
				if !tableNames[candidate] {
					continue
				}

				fromKey := fmt.Sprintf("%s.%s", table.Name, field.Name)
				toKey := fmt.Sprintf("%s.id", candidate)
				relationKey := fromKey + "->" + toKey

				if knownRelations[relationKey] {
					continue
				}

				confidence := 0.85
				// Exact plural match gets higher confidence
				if candidate == baseName+"s" {
					confidence = 0.92
				}

				inferred = append(inferred, spec.Relation{
					From:       fromKey,
					To:         toKey,
					Type:       "many-to-one",
					Inferred:   true,
					Confidence: confidence,
				})
				knownRelations[relationKey] = true
				break // Take the first match
			}
		}
	}

	return inferred
}

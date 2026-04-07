package infer

import (
	"testing"

	"github.com/aryanugroho/deskribe/cli/pkg/spec"
	"github.com/stretchr/testify/assert"
)

func TestInferRelations(t *testing.T) {
	tables := []spec.TableDef{
		{Name: "users", Fields: []spec.Field{{Name: "id", Type: "uuid"}}},
		{Name: "orders", Fields: []spec.Field{
			{Name: "id", Type: "uuid"},
			{Name: "user_id", Type: "uuid"},
		}},
		{Name: "categories", Fields: []spec.Field{{Name: "id", Type: "uuid"}}},
		{Name: "products", Fields: []spec.Field{
			{Name: "id", Type: "uuid"},
			{Name: "category_id", Type: "uuid"},
			{Name: "user_id", Type: "uuid"},
		}},
	}

	inferred := InferRelations(tables, nil)

	assert.Len(t, inferred, 3) // orders.user_id→users, products.category_id→categories, products.user_id→users

	// Check that all are marked as inferred
	for _, r := range inferred {
		assert.True(t, r.Inferred)
		assert.Greater(t, r.Confidence, 0.8)
		assert.Equal(t, "many-to-one", r.Type)
	}

	// Check specific relations
	found := make(map[string]bool)
	for _, r := range inferred {
		found[r.From+"->"+r.To] = true
	}
	assert.True(t, found["orders.user_id->users.id"])
	assert.True(t, found["products.user_id->users.id"])
	assert.True(t, found["products.category_id->categories.id"])
}

func TestInferRelations_SkipsDuplicates(t *testing.T) {
	tables := []spec.TableDef{
		{Name: "users", Fields: []spec.Field{{Name: "id", Type: "uuid"}}},
		{Name: "orders", Fields: []spec.Field{
			{Name: "id", Type: "uuid"},
			{Name: "user_id", Type: "uuid"},
		}},
	}

	existing := []spec.Relation{
		{From: "orders.user_id", To: "users.id", Type: "many-to-one", Inferred: false, Confidence: 1.0},
	}

	inferred := InferRelations(tables, existing)
	assert.Len(t, inferred, 0) // Already known, should not duplicate
}

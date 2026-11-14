package update

import (
	"encoding/json"
	"testing"

	"eve-industry-planner/worker/tasks/sde/update/conversion"
)

func sdeRows(t *testing.T, rows ...string) map[string]any {
	t.Helper()
	out := map[string]any{}
	for _, raw := range rows {
		var row map[string]any
		if err := json.Unmarshal([]byte(raw), &row); err != nil {
			t.Fatal(err)
		}
		b, err := json.Marshal(row["_key"])
		if err != nil {
			t.Fatal(err)
		}
		out[string(b)] = row
	}
	return out
}

func conversionInput(t *testing.T, blueprints map[string]any) *sdeMapBuildResult {
	t.Helper()
	return &sdeMapBuildResult{StructuredData: map[string]map[string]any{
		"Blueprints": blueprints,
		"Types": sdeRows(t,
			`{"_key":681,"groupID":105,"name":{"en":"Clay Pigeon Blueprint"},"published":true,"volume":0.01}`,
			`{"_key":165,"groupID":83,"marketGroupID":1000,"name":{"en":"Clay Pigeon"},"published":true,"volume":0.1}`,
			`{"_key":38,"groupID":18,"marketGroupID":1857,"name":{"en":"Nocxium"},"published":true,"volume":0.01}`,
		),
		"TypeMaterials":   {},
		"MarketGroups":    {},
		"DogmaAttributes": {},
		"TypeDogma":       {},
	}}
}

func TestRunSDEConversionStage_buildsRecipeAndSearchEntryFromBlueprintRowKey(t *testing.T) {
	blueprints := sdeRows(t,
		`{"_key":681,"activities":{"copying":{"time":480},"manufacturing":{"materials":[{"quantity":86,"typeID":38}],"products":[{"quantity":1,"typeID":165}],"time":600}},"maxProductionLimit":300}`,
	)

	result, err := runSDEConversionStage(conversionInput(t, blueprints))
	if err != nil {
		t.Fatalf("runSDEConversionStage: %v", err)
	}

	if len(result.RecipeList) != 1 {
		t.Fatalf("recipes: got %d want 1", len(result.RecipeList))
	}
	recipe := result.RecipeList[0]
	if recipe.ItemID != 165 || recipe.BlueprintTypeID != 681 || recipe.JobType != conversion.ManufacturingID {
		t.Fatalf("recipe: got itemID=%d blueprintTypeID=%d jobType=%d", recipe.ItemID, recipe.BlueprintTypeID, recipe.JobType)
	}

	var searchIndex []conversion.ItemName
	if err := json.Unmarshal(result.Files["output/searchIndex.json"], &searchIndex); err != nil {
		t.Fatal(err)
	}
	if len(searchIndex) != 1 || searchIndex[0].ItemID != 165 || searchIndex[0].BlueprintID != 681 {
		t.Fatalf("search index: got %+v", searchIndex)
	}
}

func TestRunSDEConversionStage_failsWhenNoBlueprintBecomesARecipe(t *testing.T) {
	blueprints := sdeRows(t,
		`{"_key":681,"activities":{"copying":{"time":480}},"maxProductionLimit":300}`,
	)

	result, err := runSDEConversionStage(conversionInput(t, blueprints))
	if err == nil {
		t.Fatalf("expected an error, got %d recipes", len(result.RecipeList))
	}
}

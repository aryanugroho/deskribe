package drift

import (
	"fmt"

	"github.com/aryanugroho/deskribe/cli/pkg/spec"
)

// DiffSpec generates human-readable array strings outlining structural changes between API endpoints and database fields natively
func DiffSpec(oldSpec, newSpec *spec.DeskribeSpec) []string {
	var changes []string

	if oldSpec == nil || newSpec == nil {
		return []string{"Full spec replaced or missing baseline. Cannot calculate delta reliably."}
	}

	changes = append(changes, compareAPI(oldSpec.API, newSpec.API)...)
	changes = append(changes, compareDB(oldSpec.Database, newSpec.Database)...)

	if len(changes) == 0 {
		return []string{"Status: Clean (No Drift Detected)"}
	}

	return changes
}

func compareAPI(oldAPI, newAPI spec.APISpec) []string {
	var diffs []string
	
	oldMap := make(map[string]bool)
	for _, r := range oldAPI.Routes {
		sig := fmt.Sprintf("[%s] %s", r.Method, r.Path)
		oldMap[sig] = true
	}

	newMap := make(map[string]bool)
	for _, r := range newAPI.Routes {
		sig := fmt.Sprintf("[%s] %s", r.Method, r.Path)
		newMap[sig] = true
		if !oldMap[sig] {
			diffs = append(diffs, fmt.Sprintf("+ Added API Route: %s", sig))
		}
	}

	for sig := range oldMap {
		if !newMap[sig] {
			diffs = append(diffs, fmt.Sprintf("- Removed API Route: %s", sig))
		}
	}

	return diffs
}

func compareDB(oldDB, newDB spec.DatabaseSpec) []string {
	var diffs []string

	oldTables := make(map[string]spec.TableDef)
	for _, t := range oldDB.Tables {
		oldTables[t.Name] = t
	}

	for _, newTable := range newDB.Tables {
		oldTable, exists := oldTables[newTable.Name]
		if !exists {
			diffs = append(diffs, fmt.Sprintf("+ Added Database Table: %s", newTable.Name))
			continue
		}

		// Field structural evaluation mapping
		oldFields := make(map[string]spec.Field)
		for _, f := range oldTable.Fields {
			oldFields[f.Name] = f
		}
		
		newFields := make(map[string]spec.Field)
		for _, f := range newTable.Fields {
			newFields[f.Name] = f
			oldF, ok := oldFields[f.Name]
			if !ok {
				diffs = append(diffs, fmt.Sprintf("  + Added Field '%s' (%s) to Table '%s'", f.Name, f.Type, newTable.Name))
			} else if oldF.Type != f.Type {
				diffs = append(diffs, fmt.Sprintf("  ~ Modified Field '%s' on Table '%s' from %s to %s", f.Name, newTable.Name, oldF.Type, f.Type))
			}
		}

		for _, oldF := range oldTable.Fields {
			if _, ok := newFields[oldF.Name]; !ok {
				diffs = append(diffs, fmt.Sprintf("  - Dropped Field '%s' from Table '%s'", oldF.Name, newTable.Name))
			}
		}

		// Note: Skipping Indexes/Relations diffing for brevity in MVP diffing algorithm
	}

	for oldTblName := range oldTables {
		found := false
		for _, nt := range newDB.Tables {
			if nt.Name == oldTblName {
				found = true
				break
			}
		}
		if !found {
			diffs = append(diffs, fmt.Sprintf("- Dropped Database Table: %s", oldTblName))
		}
	}

	return diffs
}

package prisma

import (
	"os"
	"regexp"
	"strings"

	"github.com/aryanugroho/deskribe/cli/pkg/spec"
)

type Parser struct{}

func (p *Parser) Name() string { return "prisma" }

// ExtractDatabase parses the provided schema file using regex matching
func (p *Parser) ExtractDatabase(paths []string) (*spec.DatabaseSpec, error) {
	dbSpec := &spec.DatabaseSpec{
		Source: "prisma",
		Tables: []spec.TableDef{},
	}

	if len(paths) == 0 {
		return dbSpec, nil
	}

	contentBytes, err := os.ReadFile(paths[0])
	if err != nil {
		return nil, err
	}
	content := string(contentBytes)

	// Match `model Name { ... }` blocks
	modelRegex := regexp.MustCompile(`model\s+(\w+)\s+\{([^}]+)\}`)
	// Match standard fields: `userId String @db.Uuid`
	fieldRegex := regexp.MustCompile(`^\s*(\w+)\s+([\w\[\]\?]+)(.*)$`)
	// Match table indexes: `@@index([userId, status], name: "custom_idx")`
	indexRegex := regexp.MustCompile(`@@index\(\[([^\]]+)\](.*)\)`)

	matches := modelRegex.FindAllStringSubmatch(content, -1)
	for _, match := range matches {
		if len(match) < 3 {
			continue
		}
		modelName := match[1]
		body := match[2]

		table := spec.TableDef{
			Name: modelName,
		}

		lines := strings.Split(body, "\n")
		for _, line := range lines {
			line = strings.TrimSpace(line)
			if line == "" || strings.HasPrefix(line, "//") {
				continue
			}

			// Handle @@index block
			if strings.HasPrefix(line, "@@index") {
				idxMatch := indexRegex.FindStringSubmatch(line)
				if len(idxMatch) >= 2 {
					rawFields := idxMatch[1]
					fields := parseIndexFields(rawFields)

					idxName := modelName + "_idx_" + strings.Join(fields, "_")
					if strings.Contains(idxMatch[2], "name:") {
						nr := regexp.MustCompile(`name:\s*"([^"]+)"`)
						if nm := nr.FindStringSubmatch(idxMatch[2]); len(nm) >= 2 {
							idxName = nm[1]
						}
					}

					table.Indexes = append(table.Indexes, spec.Index{
						Name:   idxName,
						Fields: fields,
						Unique: false,
					})
				}
				continue
			}

			// Handle field parsing
			if fieldMatch := fieldRegex.FindStringSubmatch(line); len(fieldMatch) >= 3 {
				fieldName := fieldMatch[1]
				fieldType := fieldMatch[2]
				
				table.Fields = append(table.Fields, spec.Field{
					Name: fieldName,
					Type: fieldType,
				})

				// Extract relation manually if `@relation` exists
				hints := fieldMatch[3]
				if strings.Contains(hints, "@relation") {
					dbSpec.Relations = append(dbSpec.Relations, spec.Relation{
						From:       modelName + "." + fieldName,
						To:         fieldType,     // References target model
						Type:       "many-to-one", // Simplified assumption
						Inferred:   false,
						Confidence: 1.0,           // Explicit foreign key
					})
				}
			}
		}
		dbSpec.Tables = append(dbSpec.Tables, table)
	}

	return dbSpec, nil
}

func parseIndexFields(raw string) []string {
	parts := strings.Split(raw, ",")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return parts
}

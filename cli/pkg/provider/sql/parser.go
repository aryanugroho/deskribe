package sql

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/aryanugroho/deskribe/cli/pkg/spec"
)

type Parser struct{}

func (p *Parser) Name() string { return "sql" }

// ExtractDatabase handles multiple paths and recursive directory scanning.
func (p *Parser) ExtractDatabase(paths []string) (*spec.DatabaseSpec, error) {
	dbSpec := &spec.DatabaseSpec{
		Source: p.Name(),
		Tables: []spec.TableDef{},
	}

	if len(paths) == 0 {
		return dbSpec, nil
	}

	allFiles := []string{}
	for _, path := range paths {
		info, err := os.Stat(path)
		if err != nil {
			continue
		}

		if info.IsDir() {
			filepath.Walk(path, func(fp string, fi os.FileInfo, err error) error {
				if err == nil && !fi.IsDir() && (strings.HasSuffix(fp, ".sql") || strings.HasSuffix(fp, ".ddl")) {
					allFiles = append(allFiles, fp)
				}
				return nil
			})
		} else {
			allFiles = append(allFiles, path)
		}
	}

	for _, file := range allFiles {
		contentBytes, err := os.ReadFile(file)
		if err != nil {
			continue
		}
		content := string(contentBytes)

		tables, relations := parseMultipleTables(content)
		indexes := parseIndexes(content)

		// Merge external CREATE INDEX blocks back into matched Table schemas
		for i, table := range tables {
			for _, idx := range indexes {
				if strings.EqualFold(idx.TableName, table.Name) {
					tables[i].Indexes = append(tables[i].Indexes, spec.Index{
						Name:   idx.Name,
						Fields: idx.Fields,
						Unique: idx.Unique,
					})
				}
			}
		}

		dbSpec.Tables = append(dbSpec.Tables, tables...)
		dbSpec.Relations = append(dbSpec.Relations, relations...)
	}

	return dbSpec, nil
}

type ExtractedIndex struct {
	Name      string
	TableName string
	Unique    bool
	Fields    []string
}

// parseIndexes maps standard CREATE INDEX blocks with MySQL/Postgres dialect support.
func parseIndexes(content string) []ExtractedIndex {
	var results []ExtractedIndex
	// Support both Postgres (`"table"`) and MySQL (backticks) delimiters
	re := regexp.MustCompile(`(?i)CREATE\s+(UNIQUE\s+)?INDEX\s+([\"` + "`" + `\w]+)\s+ON\s+([\"` + "`" + `\w]+)\s*\(([^)]+)\)`)
	matches := re.FindAllStringSubmatch(content, -1)
	for _, m := range matches {
		unique := strings.TrimSpace(m[1]) != ""
		idxName := cleanSqlIdentifier(m[2])
		tableName := cleanSqlIdentifier(m[3])
		fieldsRaw := m[4]

		parts := strings.Split(fieldsRaw, ",")
		var fields []string
		for _, p := range parts {
			fields = append(fields, cleanSqlIdentifier(strings.TrimSpace(p)))
		}

		results = append(results, ExtractedIndex{
			Name:      idxName,
			TableName: tableName,
			Unique:    unique,
			Fields:    fields,
		})
	}
	return results
}

func cleanSqlIdentifier(s string) string {
	s = strings.ReplaceAll(s, `"`, "")
	s = strings.ReplaceAll(s, "`", "")
	return s
}

// parseMultipleTables reads SQL DDL syntax for Postgres and MySQL.
func parseMultipleTables(content string) ([]spec.TableDef, []spec.Relation) {
	var tables []spec.TableDef
	var allRelations []spec.Relation

	// Improved regex to handle MySQL/MariaDB backticks and multi-line definitions
	re := regexp.MustCompile(`(?is)CREATE\s+TABLE\s+([\"` + "`" + `\w_]+)\s*\((.*?)\);`)
	matches := re.FindAllStringSubmatch(content, -1)

	for _, match := range matches {
		tableName := cleanSqlIdentifier(match[1])
		body := match[2]

		table := spec.TableDef{
			Name: tableName,
		}

		lines := strings.Split(body, "\n")
		for _, line := range lines {
			line = strings.TrimSpace(line)
			// Strip trailing commas and SQL comments
			line = strings.Split(line, "--")[0]
			line = strings.Split(line, "#")[0]
			line = strings.TrimSuffix(line, ",")
			if line == "" {
				continue
			}

			lower := strings.ToLower(line)

			// 1. Inline Primary Keys (MySQL/Postgres)
			if strings.HasPrefix(lower, "primary key") {
				continue // captured in fields or constraints
			}

			// 2. Foreign Key References
			if strings.Contains(lower, "references") {
				// Pattern 1: Inline (Postgres) -> column_id uuid REFERENCES users(id)
				inlineRe := regexp.MustCompile(`(?i)^(\w+)\s+.*?REFERENCES\s+([\"` + "`" + `\w_]+)\s*\(?([\"` + "`" + `\w_]*)\)?`)
				if inlineMatch := inlineRe.FindStringSubmatch(line); len(inlineMatch) >= 3 {
					fromField := cleanSqlIdentifier(inlineMatch[1])
					targetTable := cleanSqlIdentifier(inlineMatch[2])
					allRelations = append(allRelations, spec.Relation{
						From:       fmt.Sprintf("%s.%s", tableName, fromField),
						To:         targetTable,
						Type:       "many-to-one",
						Inferred:   false,
						Confidence: 1.0,
					})
				}

				// Pattern 2: Block (MySQL/Postgres) -> FOREIGN KEY (user_id) REFERENCES users(id)
				blockRe := regexp.MustCompile(`(?i)FOREIGN\s+KEY\s*\(([\"` + "`" + `\w_]+)\)\s+REFERENCES\s+([\"` + "`" + `\w_]+)\s*\(([\"` + "`" + `\w_]+)\)`)
				if blockMatch := blockRe.FindStringSubmatch(line); len(blockMatch) >= 4 {
					fromField := cleanSqlIdentifier(blockMatch[1])
					targetTable := cleanSqlIdentifier(blockMatch[2])
					allRelations = append(allRelations, spec.Relation{
						From:       fmt.Sprintf("%s.%s", tableName, fromField),
						To:         targetTable,
						Type:       "many-to-one",
						Inferred:   false,
						Confidence: 1.0,
					})
				}
				continue
			}

			// 3. Skip internal table constraints for now (CHECK, UNIQUE, etc.)
			if strings.HasPrefix(lower, "constraint") || strings.HasPrefix(lower, "unique") || strings.HasPrefix(lower, "check") {
				continue
			}

			// 4. Field Parsing
			parts := strings.Fields(line)
			if len(parts) >= 2 {
				name := cleanSqlIdentifier(parts[0])
				typ := strings.ToLower(parts[1])
				
				// Avoid keywords that look like fields
				if strings.EqualFold(name, "constraint") || strings.EqualFold(name, "primary") || strings.EqualFold(name, "foreign") {
					continue
				}

				table.Fields = append(table.Fields, spec.Field{
					Name: name,
					Type: typ,
				})
			}
		}
		tables = append(tables, table)
	}

	return tables, allRelations
}

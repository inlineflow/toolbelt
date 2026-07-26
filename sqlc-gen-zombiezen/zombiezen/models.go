package zombiezen

import (
	"fmt"
	"strings"

	"github.com/delaneyj/toolbelt"
	pluralize "github.com/gertd/go-pluralize"
	"github.com/sqlc-dev/plugin-sdk-go/plugin"
)

func generateModels(req *plugin.GenerateRequest, opts *Options, packageName toolbelt.CasedString) (files []*plugin.File, err error) {
	pluralClient := pluralize.NewClient()
	for _, schema := range req.Catalog.Schemas {
		schemaName := toolbelt.ToCasedString(schema.Name)

		for _, table := range schema.Tables {
			tbl := &GenerateCRUDTable{
				PackageName: packageName,
				Schema:      schemaName,
				Name:        toolbelt.ToCasedString(table.Rel.Name),
				SingleName:  toolbelt.ToCasedString(pluralClient.Singular(table.Rel.Name)),
			}

			if strings.HasSuffix(tbl.Name.Snake, "_fts") {
				continue
			}
			needsToolbelt := false
			for i, column := range table.Columns {
				if column.Name == "id" {
					tbl.HasID = true
				}
				columnName := toolbelt.ToCasedString(column.Name)

				goType, needsTime := toGoType(column, opts)
				if needsTime {
					tbl.NeedsTimePackage = true
				}
				f := GenerateField{
					Column:           i + 1,
					Offset:           i,
					Name:             columnName,
					SQLType:          toolbelt.ToCasedString(toSQLType(column)),
					GoType:           toolbelt.ToCasedString(goType),
					BindGoType:       toolbelt.ToCasedString(goType),
					OriginalName:     column.Name,
					IsNullable:       !column.NotNull,
					DurationFromText: isDurationFromText(column),
				}
				tbl.Fields = append(tbl.Fields, f)

				if usesToolbeltField(f) {
					needsToolbelt = true
				}
				if f.GoType.Original == "time.Duration" || f.GoType.Original == "time.Time" {
					tbl.NeedsTimePackage = true
				}
			}

			tbl.NeedsToolbelt = needsToolbelt

			contents := GenerateModels(tbl)
			filename := fmt.Sprintf("%s_model.go", tbl.SingleName.Pascal)

			files = append(files, &plugin.File{
				Name:     filename,
				Contents: []byte(contents),
			})
		}
	}
	return files, nil
}

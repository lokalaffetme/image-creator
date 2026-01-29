package templates

import (
	"database/sql"
	"encoding/json"
	"internal-image-generator/internal/api/lib/response"
	"internal-image-generator/internal/logging"
	"internal-image-generator/internal/repository/template"
	"net/http"

	"github.com/iancoleman/orderedmap"
)

func New(dbConn *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		templates, err := template.GetAll(dbConn)
		if err != nil {
			response.GenerateError(w, "DataBase error: "+err.Error(), http.StatusInternalServerError)
			return
		} else if len(templates) == 0 {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write([]byte("[]"))
			return
		}

		type templateResponse struct {
			Name   string   `json:"name"`
			Fields []string `json:"fields"`
		}

		var result []templateResponse
		for _, t := range templates {
			var fieldsMap orderedmap.OrderedMap
			if err := json.Unmarshal([]byte(t.Fields), &fieldsMap); err != nil {
				logging.ApplicationLogger.Warnf("Invalid fields format in template '%s': %v, raw_fields=%s",
					t.Name, err, t.Fields,
				)
				continue
			}

			fields := make([]string, 0, len(fieldsMap.Keys()))
			for _, k := range fieldsMap.Keys() {
				fields = append(fields, k)
			}

			result = append(result, templateResponse{
				Name:   t.Name,
				Fields: fields,
			})
		}

		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		err = json.NewEncoder(w).Encode(result)
		if err != nil {
			response.GenerateError(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}
}

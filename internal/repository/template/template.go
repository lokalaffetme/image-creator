package template

import (
	"database/sql"
)

type Template struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	Path   string `json:"path"`
	Ticker string `json:"ticker"`
	Fields string `json:"fields"`
}

func FindByName(database *sql.DB, name string) (*Template, error) {
	query := "SELECT id, name, path, ticker, fields FROM templates WHERE name = ?"
	row := database.QueryRow(query, name)

	var template Template
	scanErr := row.Scan(&template.ID, &template.Name, &template.Path, &template.Ticker, &template.Fields)

	if scanErr != nil {
		if scanErr == sql.ErrNoRows {
			return nil, nil
		}
		return nil, scanErr
	}
	return &template, nil
}

func GetAll(database *sql.DB) ([]Template, error) {
	rows, queryErr := database.Query("SELECT id, name, path, ticker, fields FROM templates")
	if queryErr != nil {
		return nil, queryErr
	}
	defer rows.Close()

	templates := make([]Template, 0)
	for rows.Next() {
		var current Template
		scanErr := rows.Scan(&current.ID, &current.Name, &current.Path, &current.Ticker, &current.Fields)
		if scanErr != nil {
			return nil, scanErr
		}
		templates = append(templates, current)
	}

	if rowsErr := rows.Err(); rowsErr != nil {
		return nil, rowsErr
	}

	return templates, nil
}

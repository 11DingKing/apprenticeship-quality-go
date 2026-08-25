package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
)

type ExportRepo struct{ DB *sql.DB }

func (r ExportRepo) Placements(ctx context.Context, status string) (string, error) {
	rows, e := r.DB.QueryContext(ctx, "SELECT id,status FROM placements WHERE status=?", status)
	if e != nil {
		return "", e
	}
	defer rows.Close()
	out := [][2]string{}
	for rows.Next() {
		var id int64
		var st string
		if e := rows.Scan(&id, &st); e != nil {
			return "", e
		}
		out = append(out, [2]string{fmt.Sprint(id), st})
	}
	b, e := json.Marshal(out)
	return string(b), e
}

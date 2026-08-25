package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"
)

type ExportService struct{ DB *sql.DB }

func (s ExportService) Placements(ctx context.Context, status string) (string, error) {
	rows, e := s.DB.QueryContext(ctx, "SELECT id,student_id,position_id,status,start_date FROM placements WHERE status=? ORDER BY id", status)
	if e != nil {
		return "", e
	}
	defer rows.Close()
	type item struct {
		ID, StudentID, PositionID int64
		Status, Start             string
	}
	out := []item{}
	for rows.Next() {
		var i item
		if e := rows.Scan(&i.ID, &i.StudentID, &i.PositionID, &i.Status, &i.Start); e != nil {
			return "", e
		}
		out = append(out, i)
	}
	b, e := json.Marshal(out)
	if e != nil {
		return "", fmt.Errorf("encode placements: %w", e)
	}
	return string(b), nil
}
func (s ExportService) GeneratedAt() time.Time { return time.Now().UTC() }

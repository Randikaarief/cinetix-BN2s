package database

import (
	"context"
	"fmt"

	"github.com/cinetix/api/internal/pkg"
	"github.com/jackc/pgx/v5/pgconn"
)

type DBExecutor interface {
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
}

// GenerateSeatsForStudio generates row_label (A, B, C...) x seat_number (1..totalCols).
// Back 2 rows are marked VIP (1.50x) when totalRows >= 6.
func GenerateSeatsForStudio(ctx context.Context, exec DBExecutor, studioID int64, totalRows, totalCols int) error {
	for r := 0; r < totalRows; r++ {
		rowLabel := pkg.RowLabel(r)
		seatType := "regular"
		multiplier := 1.00
		if totalRows >= 6 && r >= totalRows-2 {
			seatType = "vip"
			multiplier = 1.50
		}

		for col := 1; col <= totalCols; col++ {
			_, err := exec.Exec(ctx, `
				INSERT INTO seats (studio_id, row_label, seat_number, type, price_multiplier, is_active)
				VALUES ($1, $2, $3, $4, $5, TRUE)
				ON CONFLICT (studio_id, row_label, seat_number) DO NOTHING
			`, studioID, rowLabel, col, seatType, multiplier)
			if err != nil {
				return fmt.Errorf("insert seat %s%d: %w", rowLabel, col, err)
			}
		}
	}
	return nil
}

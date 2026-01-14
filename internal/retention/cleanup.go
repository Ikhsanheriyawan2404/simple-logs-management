package retention

import (
  "context"
  "database/sql"
  "time"
)

func Run(ctx context.Context, db *sql.DB, days int, interval time.Duration) {
  ticker := time.NewTicker(interval)
  defer ticker.Stop()

  cleanup := func() {
    cutoff := time.Now().UTC().AddDate(0, 0, -days).Format(time.RFC3339)
    _, _ = db.Exec(`DELETE FROM logs WHERE timestamp < ?`, cutoff)
  }

  cleanup()

  for {
    select {
    case <-ctx.Done():
      return
    case <-ticker.C:
      cleanup()
    }
  }
}

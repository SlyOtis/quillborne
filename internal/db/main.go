package db

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	sdb "github.com/nimling/samna-auth-middleware/v2/disciple/sdb"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/pgdialect"
	"github.com/uptrace/bun/driver/pgdriver"
)

type DB struct {
	*bun.DB
}

var db DB

func Init(logger echo.Logger) error {
	values := map[string]string{}
	for _, key := range []string{"PGHOST", "PGPORT", "PGDATABASE", "PGUSER", "PGPASSWORD"} {
		value, ok := os.LookupEnv(key)
		if !ok || value == "" {
			return errors.New(key + " not set")
		}
		values[key] = value
	}

	sslMode := os.Getenv("PGSSLMODE")
	if sslMode == "" {
		sslMode = "verify-full"
	}

	dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s", values["PGUSER"], values["PGPASSWORD"], values["PGHOST"], values["PGPORT"], values["PGDATABASE"], sslMode)
	logger.Infof("database postgres://%s:*****@%s:%s/%s?sslmode=%s", values["PGUSER"], values["PGHOST"], values["PGPORT"], values["PGDATABASE"], sslMode)

	sqlDB := sql.OpenDB(pgdriver.NewConnector(pgdriver.WithDSN(dsn)))
	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetMaxIdleConns(2)
	sqlDB.SetConnMaxLifetime(2 * time.Minute)
	sqlDB.SetConnMaxIdleTime(15 * time.Second)

	db = DB{DB: bun.NewDB(sqlDB, pgdialect.New())}
	db.RegisterModel((*TagObject)(nil))
	return nil
}

func Instance() *DB {
	return &db
}

func ApplyWithAccess(userID uuid.UUID, objectType string, requiredAccess sdb.ClaimAccess) func(*bun.SelectQuery) *bun.SelectQuery {
	parts := strings.SplitN(objectType, ".", 2)
	table := parts[len(parts)-1]
	join := fmt.Sprintf(
		`JOIN claimius.get_objects('%[1]s', '%[2]s', %[3]d) ga ON ga.object_id = %[4]s.id`,
		userID, objectType, requiredAccess, table,
	)
	return func(q *bun.SelectQuery) *bun.SelectQuery {
		return q.
			Join(join).
			ColumnExpr("?TableAlias.*").
			ColumnExpr("ga.user_claim_id AS access_user_claim_id").
			ColumnExpr("ga.claim_id AS access_claim_id").
			ColumnExpr("ga.claim_name AS access_claim_name").
			ColumnExpr("ga.sa_access AS access_sa_access").
			ColumnExpr("ga.scope AS access_scope").
			ColumnExpr("ga.sa_owner_id AS access_sa_owner_id").
			ColumnExpr("ga.sa_root_id AS access_sa_root_id").
			ColumnExpr("ga.sa_location_id AS access_sa_location_id").
			ColumnExpr("ga.direct_grant AS access_direct_grant")
	}
}

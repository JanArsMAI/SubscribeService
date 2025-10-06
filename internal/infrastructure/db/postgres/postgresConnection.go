package postgres

import (
	"fmt"

	"github.com/JanArsMAI/SubscribeService/internal/config"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

func NewPostgresConnection(cfg *config.PostgresConfig) (*sqlx.DB, error) {
	connectionString := fmt.Sprintf("user=%s password=%s dbname=%s host=%s port=%s sslmode=%s",
		cfg.Username,
		cfg.Password,
		cfg.DbName,
		cfg.Host,
		cfg.Port,
		cfg.Ssl,
	)
	db, err := sqlx.Connect("postgres", connectionString)
	if err != nil {
		return nil, fmt.Errorf("error while connecting to db: %w", err)
	}
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("error while Pinging db: %w", err)
	}
	return db, nil
}

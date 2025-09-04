package postgres

import (
	"database/sql"
	"fmt"
	"salesTracker/internal/config"
	"salesTracker/internal/models"
	"time"

	_ "github.com/lib/pq"
)

type Storage struct {
	DB *sql.DB
}

func InitDB(dbCfg *config.Database) (*Storage, error) {
	connStr := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		dbCfg.Host,
		dbCfg.Port,
		dbCfg.User,
		dbCfg.Password,
		dbCfg.DBName,
		dbCfg.SSLMode,
	)

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to the database: %w", err)
	}

	if err = db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to connect to the database: %w", err)
	}

	return &Storage{DB: db}, nil
}

func (s *Storage) Close() error {
	return s.DB.Close()
}

func (s *Storage) Create(input models.ItemCreateInput) (int64, error) {
	date, err := time.Parse("2006-01-02", input.Date)
	if err != nil {
		return 0, fmt.Errorf("invalid date format: %w", err)
	}

	query := `
		INSERT INTO items (amount, date, category, description)
		VALUES ($1, $2, $3, $4)
		RETURNING id
	`

	var id int64
	err = s.DB.QueryRow(query, input.Amount, date, input.Category, input.Description).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("failed to create item: %w", err)
	}

	return id, nil
}

func (s *Storage) GetAll(category *string, fromDate, toDate *time.Time) ([]models.Item, error) {
	query := `
		SELECT id, amount, date, category, description
		FROM items
		WHERE 1=1
	`

	args := []interface{}{}
	argIndex := 1

	if category != nil {
		query += fmt.Sprintf(" AND category = $%d", argIndex)
		args = append(args, *category)
		argIndex++
	}

	if fromDate != nil {
		query += fmt.Sprintf(" AND date >= $%d", argIndex)
		args = append(args, *fromDate)
		argIndex++
	}

	if toDate != nil {
		query += fmt.Sprintf(" AND date <= $%d", argIndex)
		args = append(args, *toDate)
	}

	query += " ORDER BY date DESC"

	rows, err := s.DB.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to get items: %w", err)
	}
	defer rows.Close()

	var items []models.Item
	for rows.Next() {
		var item models.Item
		// Используем time.Time вместо string для даты
		var date time.Time
		err = rows.Scan(&item.ID, &item.Amount, &date, &item.Category, &item.Description)
		if err != nil {
			return nil, fmt.Errorf("failed to scan item: %w", err)
		}

		item.Date = date
		items = append(items, item)
	}

	return items, nil
}

func (s *Storage) GetByID(id int64) (*models.Item, error) {
	query := `
		SELECT id, amount, date, category, description
		FROM items
		WHERE id = $1
	`

	var item models.Item
	var date time.Time
	err := s.DB.QueryRow(query, id).Scan(&item.ID, &item.Amount, &date, &item.Category, &item.Description)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get item by id: %w", err)
	}

	item.Date = date
	return &item, nil
}

func (s *Storage) Update(id int64, input models.ItemUpdateInput) error {
	query := "UPDATE items SET "
	args := []interface{}{}
	argIndex := 1

	if input.Amount != nil {
		query += fmt.Sprintf("amount = $%d, ", argIndex)
		args = append(args, *input.Amount)
		argIndex++
	}

	if input.Date != nil {
		date, err := time.Parse("2006-01-02", *input.Date)
		if err != nil {
			return fmt.Errorf("invalid date format: %w", err)
		}
		query += fmt.Sprintf("date = $%d, ", argIndex)
		args = append(args, date)
		argIndex++
	}

	if input.Category != nil {
		query += fmt.Sprintf("category = $%d, ", argIndex)
		args = append(args, *input.Category)
		argIndex++
	}

	if input.Description != nil {
		query += fmt.Sprintf("description = $%d, ", argIndex)
		args = append(args, *input.Description)
		argIndex++
	}

	if len(args) > 0 {
		query = query[:len(query)-2]
		query += fmt.Sprintf(" WHERE id = $%d", argIndex)
		args = append(args, id)
	} else {
		return nil
	}

	_, err := s.DB.Exec(query, args...)
	if err != nil {
		return fmt.Errorf("failed to update item: %w", err)
	}

	return nil
}

func (s *Storage) Delete(id int64) error {
	query := "DELETE FROM items WHERE id = $1"
	_, err := s.DB.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to deleteItem item: %w", err)
	}
	return nil
}

func (s *Storage) GetAnalytics(fromDate, toDate time.Time) (*models.AnalyticsResponse, error) {
	query := `
		SELECT 
			COALESCE(SUM(amount), 0) as sum,
			COALESCE(AVG(amount), 0) as avg,
			COUNT(*) as count,
			COALESCE(PERCENTILE_CONT(0.5) WITHIN GROUP (ORDER BY amount), 0) as median,
			COALESCE(PERCENTILE_CONT(0.9) WITHIN GROUP (ORDER BY amount), 0) as percentile_90
		FROM items
		WHERE date >= $1 AND date <= $2
	`

	var result models.AnalyticsResponse
	err := s.DB.QueryRow(query, fromDate, toDate).Scan(
		&result.Sum,
		&result.Avg,
		&result.Count,
		&result.Median,
		&result.Percentile90,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get analytics: %w", err)
	}

	return &result, nil
}

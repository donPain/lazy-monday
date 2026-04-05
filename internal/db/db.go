package db

import (
	"database/sql"
	"strings"

	"github.com/eduardopaino/monday-tui/internal/model"
	_ "modernc.org/sqlite"
)

type DB struct {
	conn *sql.DB
}

// NewDB abre a conexão com o banco SQLite e garante que as tabelas existam
func NewDB(dbPath string) (*DB, error) {
	conn, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}

	db := &DB{conn: conn}
	if err := db.initSchema(); err != nil {
		return nil, err
	}

	return db, nil
}

// initSchema cria as tabelas se elas não existirem
func (db *DB) initSchema() error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS accounts (
			id TEXT PRIMARY KEY,
			name TEXT,
			slug TEXT,
			first_day_of_week TEXT,
			show_holidays BOOLEAN,
			sign_up_product_kind TEXT,
			country_code TEXT,
			plan_tier TEXT,
			plan_max_users INTEGER,
			plan_period TEXT
		);`,
		`CREATE TABLE IF NOT EXISTS boards (
			id TEXT PRIMARY KEY,
			name TEXT,
			description TEXT,
			board_kind TEXT
		);`,
		`CREATE TABLE IF NOT EXISTS groups (
			id TEXT PRIMARY KEY,
			board_id TEXT,
			title TEXT,
			color TEXT,
			FOREIGN KEY(board_id) REFERENCES boards(id) ON DELETE CASCADE
		);`,
		`CREATE TABLE IF NOT EXISTS items (
			id TEXT PRIMARY KEY,
			group_id TEXT,
			name TEXT,
			created_at TEXT,
			updated_at TEXT,
			FOREIGN KEY(group_id) REFERENCES groups(id) ON DELETE CASCADE
		);`,
		`CREATE TABLE IF NOT EXISTS column_values (
			id TEXT,
			item_id TEXT,
			column_id TEXT,
			text TEXT,
			value TEXT,
			type TEXT,
			PRIMARY KEY(item_id, column_id),
			FOREIGN KEY(item_id) REFERENCES items(id) ON DELETE CASCADE
		);`,
		`CREATE TABLE IF NOT EXISTS config (
			key TEXT PRIMARY KEY,
			value TEXT
		);`,
		`CREATE TABLE IF NOT EXISTS time_entries (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			item_id TEXT NOT NULL,
			entry_date TEXT NOT NULL,
			start_time TEXT NOT NULL,
			end_time TEXT NOT NULL,
			duration_minutes INTEGER NOT NULL,
			created_at TEXT DEFAULT CURRENT_TIMESTAMP,
			synced_to_monday INTEGER NOT NULL DEFAULT 0,
			sync_error TEXT DEFAULT ''
		);`,
	}

	for _, q := range queries {
		if _, err := db.conn.Exec(q); err != nil {
			return err
		}
	}

	migrations := []string{
		`ALTER TABLE time_entries ADD COLUMN synced_to_monday INTEGER NOT NULL DEFAULT 0;`,
		`ALTER TABLE time_entries ADD COLUMN sync_error TEXT DEFAULT '';`,
	}
	for _, q := range migrations {
		if _, err := db.conn.Exec(q); err != nil && !strings.Contains(strings.ToLower(err.Error()), "duplicate column name") {
			return err
		}
	}
	return nil
}

// Close fecha a conexão com o banco
func (db *DB) Close() error {
	return db.conn.Close()
}

// SaveAccount salva ou atualiza os dados da conta
func (db *DB) SaveAccount(acc *model.Account) error {
	query := `INSERT OR REPLACE INTO accounts 
		(id, name, slug, first_day_of_week, show_holidays, sign_up_product_kind, country_code, plan_tier, plan_max_users, plan_period) 
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	_, err := db.conn.Exec(query,
		acc.ID, acc.Name, acc.Slug, acc.FirstDayOfWeek, acc.ShowHolidays,
		acc.SignUpProductKind, acc.CountryCode, acc.Plan.Tier, acc.Plan.MaxUsers, acc.Plan.Period)
	return err
}

// GetAccount recupera a conta salva
func (db *DB) GetAccount() (*model.Account, error) {
	query := `SELECT id, name, slug, first_day_of_week, show_holidays, sign_up_product_kind, country_code, plan_tier, plan_max_users, plan_period FROM accounts LIMIT 1`
	row := db.conn.QueryRow(query)

	var acc model.Account
	err := row.Scan(&acc.ID, &acc.Name, &acc.Slug, &acc.FirstDayOfWeek, &acc.ShowHolidays,
		&acc.SignUpProductKind, &acc.CountryCode, &acc.Plan.Tier, &acc.Plan.MaxUsers, &acc.Plan.Period)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &acc, err
}

// SaveConfig salva um valor de configuração genérico
func (db *DB) SaveConfig(key, value string) error {
	query := `INSERT OR REPLACE INTO config (key, value) VALUES (?, ?)`
	_, err := db.conn.Exec(query, key, value)
	return err
}

// GetConfig busca um valor de configuração
func (db *DB) GetConfig(key string) (string, error) {
	query := `SELECT value FROM config WHERE key = ?`
	var value string
	err := db.conn.QueryRow(query, key).Scan(&value)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return value, err
}

// SaveBoards salva ou atualiza uma lista de boards
func (db *DB) SaveBoards(boards []model.Board) error {
	tx, err := db.conn.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	query := `INSERT OR REPLACE INTO boards (id, name, description, board_kind) VALUES (?, ?, ?, ?)`
	stmt, err := tx.Prepare(query)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, b := range boards {
		if _, err := stmt.Exec(b.ID, b.Name, b.Description, b.BoardKind); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// GetBoards recupera todos os boards salvos
func (db *DB) GetBoards() ([]model.Board, error) {
	query := `SELECT id, name, description, board_kind FROM boards`
	rows, err := db.conn.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var boards []model.Board
	for rows.Next() {
		var b model.Board
		if err := rows.Scan(&b.ID, &b.Name, &b.Description, &b.BoardKind); err != nil {
			return nil, err
		}
		boards = append(boards, b)
	}
	return boards, nil
}

// SaveItems salva ou atualiza itens e seus valores de colunas
func (db *DB) SaveItems(groupID string, items []model.Item) error {
	tx, err := db.conn.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	itemQuery := `INSERT OR REPLACE INTO items (id, group_id, name, created_at, updated_at) VALUES (?, ?, ?, ?, ?)`
	itemStmt, err := tx.Prepare(itemQuery)
	if err != nil {
		return err
	}
	defer itemStmt.Close()

	colQuery := `INSERT OR REPLACE INTO column_values (item_id, column_id, text, value, type) VALUES (?, ?, ?, ?, ?)`
	colStmt, err := tx.Prepare(colQuery)
	if err != nil {
		return err
	}
	defer colStmt.Close()

	for _, item := range items {
		if _, err := itemStmt.Exec(item.ID, groupID, item.Name, item.CreatedAt, item.UpdatedAt); err != nil {
			return err
		}
		for _, cv := range item.ColumnValues {
			if _, err := colStmt.Exec(item.ID, cv.ID, cv.Text, cv.Value, cv.Type); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}

func (db *DB) SaveTimeEntry(entry *model.TimeEntry) error {
	query := `INSERT INTO time_entries (item_id, entry_date, start_time, end_time, duration_minutes) VALUES (?, ?, ?, ?, ?)`
	result, err := db.conn.Exec(query, entry.ItemID, entry.EntryDate, entry.StartTime, entry.EndTime, entry.DurationMinutes)
	if err != nil {
		return err
	}
	id, err := result.LastInsertId()
	if err == nil {
		entry.ID = id
	}
	return nil
}

func (db *DB) DeleteTimeEntry(id int64) error {
	_, err := db.conn.Exec(`DELETE FROM time_entries WHERE id = ?`, id)
	return err
}

func (db *DB) UpdateTimeEntrySyncStatus(id int64, synced bool, syncError string) error {
	syncedFlag := 0
	if synced {
		syncedFlag = 1
		syncError = ""
	}
	_, err := db.conn.Exec(`UPDATE time_entries SET synced_to_monday = ?, sync_error = ? WHERE id = ?`, syncedFlag, syncError, id)
	return err
}

func (db *DB) GetTimeEntries(itemID string) ([]model.TimeEntry, error) {
	rows, err := db.conn.Query(`SELECT id, item_id, entry_date, start_time, end_time, duration_minutes, created_at, synced_to_monday, sync_error FROM time_entries WHERE item_id = ? ORDER BY entry_date DESC, start_time DESC`, itemID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	entries := []model.TimeEntry{}
	for rows.Next() {
		var entry model.TimeEntry
		var syncedFlag int
		if err := rows.Scan(&entry.ID, &entry.ItemID, &entry.EntryDate, &entry.StartTime, &entry.EndTime, &entry.DurationMinutes, &entry.CreatedAt, &syncedFlag, &entry.SyncError); err != nil {
			return nil, err
		}
		entry.SyncedToMonday = syncedFlag == 1
		entries = append(entries, entry)
	}
	return entries, nil
}

func (db *DB) GetTimeEntryTotalMinutes(itemID string) (int, error) {
	var total sql.NullInt64
	err := db.conn.QueryRow(`SELECT COALESCE(SUM(duration_minutes), 0) FROM time_entries WHERE item_id = ?`, itemID).Scan(&total)
	if err != nil {
		return 0, err
	}
	if !total.Valid {
		return 0, nil
	}
	return int(total.Int64), nil
}

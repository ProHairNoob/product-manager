package db

import (
	"database/sql"
	"errors"
	"fmt"

	//"time"
	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
	// sqlite3 "modernc.org/sqlite/lib"
)

var migrations = []string{
	// Version 1
	`CREATE TABLE IF NOT EXISTS products(
	id UUID NOT NULL,
	sku TEXT NOT NULL UNIQUE,
	name TEXT NOT NULL,
	description TEXT NULL,
	quantity INTEGER NOT NULL,
	unit TEXT NOT NULL  DEFAULT 'unit')`,
}

var (
	ErrSkuAlreadyExists = errors.New("SKU number already exists")
	ErrProductNotFound  = errors.New("Product not found")
)

type product struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Sku         string  `json:"sku"`
	Quantity    float64 `json:"quantity"`
	Unit        string  `json:"unit"`
}

func migrate(db *sql.DB) error {
	var currentVersion int
	if err := db.QueryRow("PRAGMA user_version;").Scan(&currentVersion); err != nil {
		return fmt.Errorf("error: failed to read user version %w", err)
	}

	for i := currentVersion; i < len(migrations); i++ {
		nextVersion := i + 1
		tx, err := db.Begin()
		if err != nil {
			return fmt.Errorf("begin tx for v%d: %w", nextVersion, err)
		}
		_, err = tx.Exec(migrations[i])
		if err != nil {
			tx.Rollback()
			return fmt.Errorf("error: migration v%d failed %w", nextVersion, err)
		}
		_, err = tx.Exec(fmt.Sprintf("PRAGMA user_version = %d;", nextVersion))
		if err != nil {
			return fmt.Errorf("failed to update user_version to %d: %w", nextVersion, err)
		}
		err = tx.Commit()
		if err != nil {
			return fmt.Errorf("commit tx for v%d: %w", nextVersion, err)
		}

	}
	return nil
}

func InitDB(dir string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", dir)
	if err != nil {
		fmt.Println(err)
		return db, err
	}
	err = db.Ping()
	if err != nil {
		fmt.Println(err)
		return db, err
	}
	db.SetMaxOpenConns(1)
	err = migrate(db)
	if err != nil {
		panic(err)
	}
	return db, err
}

func InsertProduct(
	dbConn *sql.DB,
	uuid string,
	sku string,
	title string,
	description string,
	quantity float64,
	unit string,
) error {
	_, err := dbConn.Exec(
		"INSERT INTO products (id,sku,title,description,quantity,unit) VALUES (?,?,?,?,?,?)",
		uuid,
		sku,
		title,
		description,
		quantity,
		unit,
	)
	if err != nil {
		var sqliteErr *sqlite.Error
		if errors.As(err, *sqliteErr) && sqliteErr.Code() == sqlite3.SQLITE_CONSTRAINT_UNIQUE {
			return ErrSkuAlreadyExists
		}
		return fmt.Errorf("%w", err)

	}
	return err
}

func DeleteProduct(dbConn *sql.DB, uuid string) error {
	result, err := dbConn.Exec("DELETE FROM products WHERE uuid = ?", uuid)
	if err != nil {
		return fmt.Errorf("%w", err)
	}
	n, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("%w", err)
	}
	if n == 0 {
		return ErrProductNotFound
	}
	return err
}

func UpdateProduct(
	dbConn *sql.DB,
	uuid string,
	sku string,
	title string,
	description string,
	quantity float64,
	unit string,
) error {
	result, err := dbConn.Exec(
		"UPDATE products SET sku = ?,title = ?,description = ? ,quantity = ?, unit = ? WHERE uuid = ?",
		sku,
		title,
		description,
		quantity,
		unit,
		uuid,
	)
	if err != nil {
		return fmt.Errorf("%w", err)
	}
	n, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("%w", err)
	}
	if n == 0 {
		return ErrProductNotFound
	}
	return err
}

func GetProducts(dbConn *sql.DB, limit int64, page int64) ([]product, error) {
	offset := (page - 1) * limit
	row, err := dbConn.Query(
		"SELECT id,sku,title,description,quantity,unit FROM products LIMIT ? OFFSET ?",
		limit,
		offset,
	)
	if err != nil {
		return nil, fmt.Errorf("%w", err)
	}
	defer row.Close()
	products := []product{}
	for row.Next() {
		var productList product
		err := row.Scan(
			&productList.ID,
			&productList.Sku,
			&productList.Title,
			&productList.Description,
			&productList.Unit,
			&productList.Quantity,
		)
		if err != nil {
			return nil, fmt.Errorf("%w", err)
		}
		products = append(products, productList)

	}
	if err = row.Err(); err != nil {
		return nil, fmt.Errorf("%w", err)
	}
	return products, err
}

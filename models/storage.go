package models

import "database/sql"

type Server struct {
	DB *sql.DB
}

package configs

import (
	"database/sql"
	"log"

	_ "github.com/denisenkom/go-mssqldb"
)

var DB *sql.DB

func InitDB() {
	connString := "sqlserver://sa2:pass@localhost:1433?database=goDb"
	var err error
	DB, err = sql.Open("sqlserver", connString)
	if err != nil {
		log.Fatal(err)
	}

	// Create recipes table
	sqlStmt := `IF NOT EXISTS (SELECT * FROM sysobjects WHERE name='recipes' AND xtype='U')
       CREATE TABLE recipes (
              id INT IDENTITY(1,1) PRIMARY KEY,
              title NVARCHAR(200),
              prep_time INT,
              cook_time INT
       );`
	_, err = DB.Exec(sqlStmt)
	if err != nil {
		log.Fatal(err)
	}

	// Create ingredients table
	sqlStmt = `IF NOT EXISTS (SELECT * FROM sysobjects WHERE name='ingredients' AND xtype='U')
       CREATE TABLE ingredients (
              id INT IDENTITY(1,1) PRIMARY KEY,
              recipe_id INT,
              name NVARCHAR(200),
              quantity NVARCHAR(100),
              FOREIGN KEY (recipe_id) REFERENCES recipes(id)
       );`
	_, err = DB.Exec(sqlStmt)
	if err != nil {
		log.Fatal(err)
	}

	// Create steps table
	sqlStmt = `IF NOT EXISTS (SELECT * FROM sysobjects WHERE name='steps' AND xtype='U')
       CREATE TABLE steps (
              id INT IDENTITY(1,1) PRIMARY KEY,
              recipe_id INT,
              step_number INT,
              description NVARCHAR(MAX),
              FOREIGN KEY (recipe_id) REFERENCES recipes(id)
       );`
	_, err = DB.Exec(sqlStmt)
	if err != nil {
		log.Fatal(err)
	}
}

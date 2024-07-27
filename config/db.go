package config

import (
  "gitlab.com/greensys1/common/log"
  "fmt"
  "os"

  "github.com/jmoiron/sqlx"
  _ "github.com/lib/pq"
)

var db *sqlx.DB

// InitDB database
func InitDB() {
  adapter := os.Getenv("DB_ADAPTER")
  switch adapter {
  case "postgres":
    postgresConn()
  default:
    log.Panicf("Adapter was not defined: %s", adapter)
  }
}

// postgresConn: setup mysql database connection using the configuration from database.yaml
func postgresConn() {
  var (
    connectionString string
    err              error
  )

  connectionString = fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
    os.Getenv("DB_HOST"),
    os.Getenv("DB_PORT"),
    os.Getenv("DB_USERNAME"),
    os.Getenv("DB_PASSWORD"),
    os.Getenv("DB_NAME"),
  )

  // connMaxLifetime, _ := strconv.Atoi(os.Getenv("CONN_MAX_LIFETIME"))
  // maxIdleConns, _ := strconv.Atoi(os.Getenv("MAX_IDLE_CONNS"))
  // maxOpenConns, _ := strconv.Atoi(os.Getenv("MAX_OPEN_CONNS"))
  db, err = sqlx.Connect("postgres", connectionString)
  if err != nil {
    log.Panic(err)
  }
  // db.SetConnMaxLifetime(time.Duration(connMaxLifetime))
  // db.SetMaxIdleConns(maxIdleConns)
  // db.SetMaxOpenConns(maxOpenConns)
  log.Info("Connect DB successfully!")
}

// DB : return DB's MYSQL database connection instance.
func DB() *sqlx.DB {
  return db
}

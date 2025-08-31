package env

import (
	"os"
	"strconv"
)

type initApp struct {
	Name    string
	Prefork bool
}
type initDB struct {
	Name     string
	Host     string
	Port     int
	Username string
	Password string
	Pool     struct {
		MaxidleConns int
		MaxOpenConns int
		MaxIdleTime  int
		MaxLifetime  int
	}
}
type initJwt struct {
	Secret string
}

var (
	App *initApp
	DB  *initDB
	Jwt *initJwt
)

func InitENV() {
	app := new(initApp)
	db := new(initDB)
	jwt := new(initJwt)

	// app
	app.Name = os.Getenv("APP_NAME")
	app.Prefork = envAsBool(os.Getenv("APP_PREFORK"))

	// db
	db.Name = os.Getenv("DB_NAME")
	db.Host = os.Getenv("DB_HOST")
	db.Port = envAsInt(os.Getenv("DB_PORT"))
	db.Username = os.Getenv("DB_USERNAME")
	db.Password = os.Getenv("DB_PASSWORD")
	db.Pool.MaxidleConns = envAsInt(os.Getenv("DB_MAX_IDLE_CONNS"))
	db.Pool.MaxOpenConns = envAsInt(os.Getenv("DB_MAX_OPEN_CONNS"))
	db.Pool.MaxIdleTime = envAsInt(os.Getenv("DB_MAX_IDLE_TIME"))
	db.Pool.MaxLifetime = envAsInt(os.Getenv("DB_MAX_LIFETIME"))

	// jwt
	jwt.Secret = os.Getenv("JWT_SECRET")

	App = app
	DB = db
	Jwt = jwt
}
func envAsBool(value string) bool {
	v, err := strconv.ParseBool(value)
	if err != nil {
		return false
	}
	return v
}
func envAsInt(value string) int {
	v, err := strconv.Atoi(value)
	if err != nil {
		return 0
	}
	return v
}

package database

import(
	"database/sql"
	_"github.com/lib/pq"
	"fmt"
)

func ConnectPostgresDB(host,port,user,password,dbname,sslmode string) (*sql.DB, error) {
	dsn:=fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",host,port,user,password,dbname,sslmode)

	db,err:=sql.Open("postgres",dsn)
	if err!=nil{
		return nil,err
	}

	if err = db.Ping(); err != nil {
		db.Close()
		return nil, err
	}
	
	return db, nil
}
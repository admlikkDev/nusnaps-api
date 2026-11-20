package config

import (
	"fmt"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDatabase() *gorm.DB{
	dsn := "root:@tcp(127.0.0.1:3306)/nusnaps?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		panic(fmt.Sprintf("Gagal koneksi ke MySQL: %v", err))
	}

	fmt.Println("Berhasil terhubung ke database MySQL!")
	DB = db
	return DB
}

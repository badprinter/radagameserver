package storage

import (
	"errors"
	"log"

	"github.com/badprinter/radagameserver/internal/models"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var Instance storage

type storage struct {
	db *gorm.DB
}

func InitDatabaseInstance() {
	// dsn := fmt.Sprint(
	// 	config.Config.POSTGRES_USER,
	// 	":",
	// 	config.Config.POSTGRES_PASSWORD,
	// 	"@",
	// 	config.Config.POSTGRES_HOST,
	// 	":",
	// 	config.Config.POSTGRES_PORT,
	// 	"/",
	// 	config.Config.POSTGRES_DB,
	// )
	db, err := gorm.Open(sqlite.Open("./database.db"), &gorm.Config{})
	if err != nil {
		log.Println("Don't open database")
		log.Fatalln(err)
	}
	log.Println("Connected at database")
	Instance = storage{db: db}
	Instance.registerModels()
}

func (s storage) registerModels() {
	s.db.AutoMigrate(
		&models.User{},
		&models.Author{},
		&models.Game{},
	)
}

func (s storage) Create(r models.CustomTable) error {
	if result := s.db.Create(r); result.Error != nil {
		log.Println(result.Error)
		return errors.New("failet to create model")
	}
	return nil
}

func (s storage) Read(r models.CustomTable) error {
	if result := s.db.First(r, r.GetId()); result.Error != nil {
		log.Println(result.Error)
		return errors.New("failet read model")
	}
	return nil
}

func (s storage) Update(r models.CustomTable) error {
	if result := s.db.Save(r); result.Error != nil {
		log.Println(result.Error)
		return errors.New("failet update model")
	}
	return nil
}

func (s storage) Delete(r models.CustomTable) error {
	if result := s.db.Delete(r, r.GetId()); result.Error != nil {
		log.Println(result.Error)
		return errors.New("failet save model")
	}
	return nil
}

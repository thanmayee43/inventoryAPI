package database

import (
	"errors"
	"fmt"

	"design.com/tpounjula/inventory/models"
	"design.com/tpounjula/inventory/utils"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// create a variable to store the database instance
var DB *gorm.DB

// InitDatabase creates a connection to the database
func InitDatabase(dbName string) {

	// initialize some variables
	// for the MySQL data source
	var (
		databaseUser     string = utils.GetEnvVariable("DB_USER")
		databasePassword string = utils.GetEnvVariable("DB_PASSWORD")
		databaseHost     string = utils.GetEnvVariable("DB_HOST")
		databasePort     string = utils.GetEnvVariable("DB_PORT")
		databaseName     string = dbName
	)

	// declare the data source for MySQL
	var dataSource string = fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local", databaseUser, databasePassword, databaseHost, databasePort, databaseName)

	// create a variable to store an error
	var err error

	// create a connection to the database
	DB, err = gorm.Open(mysql.Open(dataSource), &gorm.Config{})

	// if connection fails, print out the errors
	if err != nil {
		panic(err.Error())
	}

	// if connection is successful, print out this message
	fmt.Println("Connected to the database")

	DB.AutoMigrate(&models.User{}, &models.Item{})
}

func SeedItem() (models.Item, error) {
	Item, err := utils.CreateFaker[models.Item]()

	if err != nil {
		return models.Item{}, err
	}

	DB.Create(&Item)

	fmt.Printf("Item seeded successfully: %v\n", Item)
	return Item, nil
}

func SeedUser() (models.User, error) {
	user, err := utils.CreateFaker[models.User]()

	if err != nil {
		return models.User{}, err
	}

	password, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)

	if err != nil {
		return models.User{}, err
	}

	DB.Create(&models.User{
		ID:       user.ID,
		Email:    user.Email,
		Password: string(password),
	})

	fmt.Printf("User seeded successfully: %v\n", user)
	return user, nil
}

func CleanSeeders() {
	itemResult := DB.Exec("TRUNCATE items")
	userResult := DB.Exec("TRUNCATE users")

	isFailed := itemResult.Error != nil || userResult.Error != nil

	if isFailed {
		panic(errors.New("failed to clean seeders"))
	} else {
		fmt.Printf("Seeders are cleaned successfully\n")
	}
}

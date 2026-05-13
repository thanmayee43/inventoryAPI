package services

import (
	"errors"
	"time"

	"design.com/tpounjula/inventory/database"
	"design.com/tpounjula/inventory/models"
	"github.com/google/uuid"
)

var storage []models.Item = []models.Item{}

func GetAllItems() []models.Item {
	items := []models.Item{}

	database.DB.Order("created_at desc").Find(&items)

	return items
}

func GetItemByID(id string) (models.Item, error) {
	var item models.Item

	result := database.DB.First(&item, "id = ?", id)

	if result.RowsAffected == 0 {
		return models.Item{}, errors.New("Item not found")
	}

	return item, nil
}

func CreateItem(itemRequest models.ItemRequest) models.Item {
	newItem := models.Item{
		ID:        uuid.New().String(),
		Name:      itemRequest.Name,
		Price:     itemRequest.Price,
		Quantity:  itemRequest.Quantity,
		CreatedAt: time.Now(),
	}
	database.DB.Create(&newItem)
	return newItem
}

func UpdateItem(id string, itemRequest models.ItemRequest) (models.Item, error) {
	item, err := GetItemByID(id)

	if err != nil {
		return models.Item{}, err
	}

	item.Name = itemRequest.Name
	item.Price = itemRequest.Price
	item.Quantity = itemRequest.Quantity
	item.UpdatedAt = time.Now()

	database.DB.Save(&item)
	return item, nil
}

func DeleteItem(id string) error {
	item, err := GetItemByID(id)

	if err != nil {
		return err
	}

	database.DB.Delete(&item)

	return nil
}

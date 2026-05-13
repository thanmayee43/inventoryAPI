package handlers

import (
	"net/http"

	"design.com/tpounjula/inventory/models"
	"design.com/tpounjula/inventory/services"
	"design.com/tpounjula/inventory/utils"
	"github.com/gofiber/fiber/v2"
)

func GetAllItemsHandler(c *fiber.Ctx) error {
	isValid, err := utils.CheckToken(c)

	if isValid == false {
		return c.Status(http.StatusBadRequest).JSON(models.Response[any]{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}

	items := services.GetAllItems()
	return c.JSON(models.Response[[]models.Item]{
		Success: true,
		Message: "Items retrieved successfully",
		Data:    items,
	})
}

func GetItemByIDHandler(c *fiber.Ctx) error {

	isValid, err := utils.CheckToken(c)

	if isValid == false {
		return c.Status(http.StatusBadRequest).JSON(models.Response[any]{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}

	id := c.Params("id")
	item, err := services.GetItemByID(id)
	if err != nil {
		return c.Status(http.StatusNotFound).JSON(models.Response[any]{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}
	return c.JSON(models.Response[models.Item]{
		Success: true,
		Message: "Item retrieved successfully",
		Data:    item,
	})
}

func CreateItemHandler(c *fiber.Ctx) error {

	isValid, err := utils.CheckToken(c)

	if isValid == false {
		return c.Status(http.StatusBadRequest).JSON(models.Response[any]{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}

	var item *models.ItemRequest = new(models.ItemRequest)
	if err := c.BodyParser(&item); err != nil {
		return c.Status(http.StatusBadRequest).JSON(models.Response[any]{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}

	errors := item.ValidateStruct()
	if errors != nil {
		return c.Status(http.StatusBadRequest).JSON(models.Response[[]*models.ErrorResponse]{
			Success: false,
			Message: "Validation failed",
			Data:    errors,
		})
	}
	createdItem := services.CreateItem(*item)
	return c.Status(http.StatusCreated).JSON(models.Response[models.Item]{
		Success: true,
		Message: "Item created successfully",
		Data:    createdItem,
	})
}

func UpdateItemHandler(c *fiber.Ctx) error {

	isValid, err := utils.CheckToken(c)

	if isValid == false {
		return c.Status(http.StatusBadRequest).JSON(models.Response[any]{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}

	id := c.Params("id")
	var item *models.ItemRequest = new(models.ItemRequest)
	if err := c.BodyParser(&item); err != nil {
		return c.Status(http.StatusBadRequest).JSON(models.Response[any]{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}
	errors := item.ValidateStruct()
	if errors != nil {
		return c.Status(http.StatusBadRequest).JSON(models.Response[[]*models.ErrorResponse]{
			Success: false,
			Message: "Validation failed",
			Data:    errors,
		})
	}
	updatedItem, error := services.UpdateItem(id, *item)
	if error != nil {
		return c.Status(http.StatusNotFound).JSON(models.Response[any]{
			Success: false,
			Message: error.Error(),
			Data:    nil,
		})
	}
	return c.JSON(models.Response[models.Item]{
		Success: true,
		Message: "Item updated successfully",
		Data:    updatedItem,
	})
}

func DeleteItemHandler(c *fiber.Ctx) error {

	isValid, err := utils.CheckToken(c)

	if isValid == false {
		return c.Status(http.StatusBadRequest).JSON(models.Response[any]{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}

	id := c.Params("id")
	error := services.DeleteItem(id)
	if error != nil {
		return c.Status(http.StatusNotFound).JSON(models.Response[any]{
			Success: false,
			Message: error.Error(),
			Data:    nil,
		})
	}
	return c.JSON(models.Response[any]{
		Success: true,
		Message: "Item deleted successfully",
		Data:    nil,
	})
}

func SignUpHandler(c *fiber.Ctx) error {
	var userInput *models.UserRequest = new(models.UserRequest)

	if err := c.BodyParser(userInput); err != nil {
		return c.Status(http.StatusBadRequest).JSON(models.Response[any]{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}

	err := userInput.ValidateStruct()

	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(models.Response[[]*models.ErrorResponse]{
			Success: false,
			Message: "Validation failed",
			Data:    err,
		})
	}

	token, error := services.SignUp(*userInput)

	if error != nil {
		return c.Status(http.StatusInternalServerError).JSON(models.Response[any]{
			Success: false,
			Message: error.Error(),
			Data:    nil,
		})
	}

	return c.JSON(models.Response[string]{
		Success: true,
		Message: "User signed up successfully.",
		Data:    token,
	})
}

func LoginHandler(c *fiber.Ctx) error {
	var userInput *models.UserRequest = new(models.UserRequest)

	if err := c.BodyParser(userInput); err != nil {
		return c.Status(http.StatusBadRequest).JSON(models.Response[any]{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}

	error := userInput.ValidateStruct()

	if error != nil {
		return c.Status(http.StatusBadRequest).JSON(models.Response[[]*models.ErrorResponse]{
			Success: false,
			Message: "Validation failed",
			Data:    error,
		})
	}

	token, err := services.Login(*userInput)

	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(models.Response[any]{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}

	return c.JSON(models.Response[string]{
		Success: true,
		Message: "User logged in successfully.",
		Data:    token,
	})
}

package controller

import (
	"evermos-api/usecase"

	"github.com/gofiber/fiber/v2"
)

type TokoController struct {
	tokoUsecase *usecase.TokoUsecase
}

func NewTokoController(u *usecase.TokoUsecase) *TokoController {
	return &TokoController{tokoUsecase: u}
}

func (c *TokoController) GetMyToko(ctx *fiber.Ctx) error {
	userID := uint(ctx.Locals("user_id").(float64))

	toko, err := c.tokoUsecase.GetMyToko(userID)
	if err != nil {
		return ctx.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"status":  "error",
			"message": err.Error(),
		})
	}

	return ctx.Status(fiber.StatusOK).JSON(fiber.Map{
		"status": "success",
		"data":   toko,
	})
}

func (c *TokoController) UpdateMyToko(ctx *fiber.Ctx) error {
	userID := uint(ctx.Locals("user_id").(float64))

	var req usecase.UpdateTokoRequest
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Data tidak valid",
		})
	}

	toko, err := c.tokoUsecase.UpdateMyToko(userID, req)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "error",
			"message": err.Error(),
		})
	}

	return ctx.Status(fiber.StatusOK).JSON(fiber.Map{
		"status": "success",
		"data":   toko,
	})
}

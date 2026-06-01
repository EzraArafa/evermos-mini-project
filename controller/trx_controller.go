package controller

import (
	"evermos-api/usecase"

	"github.com/gofiber/fiber/v2"
)

type TrxController struct {
	trxUsecase *usecase.TrxUsecase
}

func NewTrxController(u *usecase.TrxUsecase) *TrxController {
	return &TrxController{trxUsecase: u}
}

func (c *TrxController) Checkout(ctx *fiber.Ctx) error {
	userID := uint(ctx.Locals("user_id").(float64))

	var req usecase.CheckoutRequest
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Data tidak valid",
		})
	}

	err := c.trxUsecase.Checkout(userID, req)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": err.Error(),
		})
	}

	return ctx.Status(fiber.StatusCreated).JSON(fiber.Map{
		"status":  "success",
		"message": "Checkout berhasil",
	})
}

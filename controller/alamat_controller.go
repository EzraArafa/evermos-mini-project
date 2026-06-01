package controller

import (
	"evermos-api/usecase"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

type AlamatController struct {
	alamatUsecase *usecase.AlamatUsecase
}

func NewAlamatController(u *usecase.AlamatUsecase) *AlamatController {
	return &AlamatController{alamatUsecase: u}
}

func (c *AlamatController) CreateAlamat(ctx *fiber.Ctx) error {
	userID := uint(ctx.Locals("user_id").(float64))

	var req usecase.AlamatRequest
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Data tidak valid",
		})
	}

	alamat, err := c.alamatUsecase.CreateAlamat(userID, req)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "error",
			"message": err.Error(),
		})
	}

	return ctx.Status(fiber.StatusCreated).JSON(fiber.Map{
		"status": "success",
		"data":   alamat,
	})
}

func (c *AlamatController) GetMyAlamat(ctx *fiber.Ctx) error {
	userID := uint(ctx.Locals("user_id").(float64))

	alamats, err := c.alamatUsecase.GetMyAlamat(userID)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "error",
			"message": err.Error(),
		})
	}

	return ctx.Status(fiber.StatusOK).JSON(fiber.Map{
		"status": "success",
		"data":   alamats,
	})
}

func (c *AlamatController) UpdateAlamat(ctx *fiber.Ctx) error {
	userID := uint(ctx.Locals("user_id").(float64))
	alamatID, err := strconv.Atoi(ctx.Params("id"))
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "ID tidak valid",
		})
	}

	var req usecase.AlamatRequest
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Data tidak valid",
		})
	}

	alamat, err := c.alamatUsecase.UpdateAlamat(uint(alamatID), userID, req)
	if err != nil {
		return ctx.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"status":  "error",
			"message": err.Error(),
		})
	}

	return ctx.Status(fiber.StatusOK).JSON(fiber.Map{
		"status": "success",
		"data":   alamat,
	})
}

func (c *AlamatController) DeleteAlamat(ctx *fiber.Ctx) error {
	userID := uint(ctx.Locals("user_id").(float64))
	alamatID, err := strconv.Atoi(ctx.Params("id"))
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "ID tidak valid",
		})
	}

	err = c.alamatUsecase.DeleteAlamat(uint(alamatID), userID)
	if err != nil {
		return ctx.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"status":  "error",
			"message": err.Error(),
		})
	}

	return ctx.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "success",
		"message": "Alamat berhasil dihapus",
	})
}

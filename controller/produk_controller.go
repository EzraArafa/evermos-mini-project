package controller

import (
	"evermos-api/usecase"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

type ProdukController struct {
	produkUsecase *usecase.ProdukUsecase
}

func NewProdukController(u *usecase.ProdukUsecase) *ProdukController {
	return &ProdukController{produkUsecase: u}
}

func (c *ProdukController) CreateProduk(ctx *fiber.Ctx) error {
	userID := uint(ctx.Locals("user_id").(float64))

	var req usecase.ProdukRequest
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Data tidak valid",
		})
	}

	produk, err := c.produkUsecase.CreateProduk(userID, req)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "error",
			"message": err.Error(),
		})
	}

	return ctx.Status(fiber.StatusCreated).JSON(fiber.Map{
		"status": "success",
		"data":   produk,
	})
}

func (c *ProdukController) GetAllProduk(ctx *fiber.Ctx) error {
	produks, err := c.produkUsecase.GetAllProduk()
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "error",
			"message": err.Error(),
		})
	}

	return ctx.Status(fiber.StatusOK).JSON(fiber.Map{
		"status": "success",
		"data":   produks,
	})
}

func (c *ProdukController) GetProdukByID(ctx *fiber.Ctx) error {
	id, err := strconv.Atoi(ctx.Params("id"))
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "ID tidak valid",
		})
	}

	produk, err := c.produkUsecase.GetProdukByID(uint(id))
	if err != nil {
		return ctx.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"status":  "error",
			"message": err.Error(),
		})
	}

	return ctx.Status(fiber.StatusOK).JSON(fiber.Map{
		"status": "success",
		"data":   produk,
	})
}

func (c *ProdukController) UpdateProduk(ctx *fiber.Ctx) error {
	userID := uint(ctx.Locals("user_id").(float64))
	id, err := strconv.Atoi(ctx.Params("id"))
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "ID tidak valid",
		})
	}

	var req usecase.ProdukRequest
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Data tidak valid",
		})
	}

	produk, err := c.produkUsecase.UpdateProduk(uint(id), userID, req)
	if err != nil {
		return ctx.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"status":  "error",
			"message": err.Error(),
		})
	}

	return ctx.Status(fiber.StatusOK).JSON(fiber.Map{
		"status": "success",
		"data":   produk,
	})
}

func (c *ProdukController) DeleteProduk(ctx *fiber.Ctx) error {
	userID := uint(ctx.Locals("user_id").(float64))
	id, err := strconv.Atoi(ctx.Params("id"))
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "ID tidak valid",
		})
	}

	err = c.produkUsecase.DeleteProduk(uint(id), userID)
	if err != nil {
		return ctx.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"status":  "error",
			"message": err.Error(),
		})
	}

	return ctx.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "success",
		"message": "Produk berhasil dihapus",
	})
}

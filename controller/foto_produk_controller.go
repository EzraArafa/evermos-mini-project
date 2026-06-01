package controller

import (
	"evermos-api/usecase"
	"fmt"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
)

type FotoProdukController struct {
	fotoUsecase *usecase.FotoProdukUsecase
}

func NewFotoProdukController(u *usecase.FotoProdukUsecase) *FotoProdukController {
	return &FotoProdukController{fotoUsecase: u}
}

func (c *FotoProdukController) UploadFoto(ctx *fiber.Ctx) error {
	userID := uint(ctx.Locals("user_id").(float64))

	produkIDStr := ctx.FormValue("id_produk")
	produkID, err := strconv.Atoi(produkIDStr)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "ID Produk tidak valid",
		})
	}

	file, err := ctx.FormFile("foto")
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "File foto tidak ditemukan",
		})
	}

	filename := fmt.Sprintf("%d-%s", time.Now().Unix(), file.Filename)
	path := fmt.Sprintf("./public/uploads/%s", filename)

	err = ctx.SaveFile(file, path)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "error",
			"message": "Gagal menyimpan file",
		})
	}

	url := fmt.Sprintf("http://localhost:8080/uploads/%s", filename)

	foto, err := c.fotoUsecase.CreateFoto(userID, uint(produkID), url)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": err.Error(),
		})
	}

	return ctx.Status(fiber.StatusCreated).JSON(fiber.Map{
		"status": "success",
		"data":   foto,
	})
}

package controller

import (
	"evermos-api/usecase"

	"github.com/gofiber/fiber/v2"
)

type UserController struct {
	userUsecase *usecase.UserUsecase
}

func NewUserController(u *usecase.UserUsecase) *UserController {
	return &UserController{userUsecase: u}
}

func (c *UserController) Register(ctx *fiber.Ctx) error {
	var req usecase.RegisterRequest
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Data tidak valid",
		})
	}

	if req.Email == "" || req.KataSandi == "" || req.NoTelp == "" {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Email, kata sandi, dan no telepon wajib diisi",
		})
	}

	err := c.userUsecase.Register(req)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": err.Error(),
		})
	}

	return ctx.Status(fiber.StatusCreated).JSON(fiber.Map{
		"status":  "success",
		"message": "Registrasi berhasil, toko otomatis dibuat",
	})
}

func (c *UserController) Login(ctx *fiber.Ctx) error {
	var req usecase.LoginRequest
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Data tidak valid",
		})
	}

	token, err := c.userUsecase.Login(req)
	if err != nil {
		return ctx.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"status":  "error",
			"message": err.Error(),
		})
	}

	return ctx.Status(fiber.StatusOK).JSON(fiber.Map{
		"status": "success",
		"token":  token,
	})
}

func (c *UserController) GetMyProfile(ctx *fiber.Ctx) error {
	userID := uint(ctx.Locals("user_id").(float64))

	user, err := c.userUsecase.GetMyProfile(userID)
	if err != nil {
		return ctx.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"status":  "error",
			"message": err.Error(),
		})
	}

	return ctx.Status(fiber.StatusOK).JSON(fiber.Map{
		"status": "success",
		"data":   user,
	})
}

func (c *UserController) UpdateMyProfile(ctx *fiber.Ctx) error {
	userID := uint(ctx.Locals("user_id").(float64))

	var req usecase.UpdateProfileRequest
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Data tidak valid",
		})
	}

	user, err := c.userUsecase.UpdateMyProfile(userID, req)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "error",
			"message": err.Error(),
		})
	}

	return ctx.Status(fiber.StatusOK).JSON(fiber.Map{
		"status": "success",
		"data":   user,
	})
}

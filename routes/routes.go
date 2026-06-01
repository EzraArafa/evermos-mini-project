package routes

import (
	"evermos-api/controller"
	"evermos-api/middleware"

	"github.com/gofiber/fiber/v2"
)

func SetupRoutes(app *fiber.App,
	userController *controller.UserController,
	tokoController *controller.TokoController,
	alamatController *controller.AlamatController,
	kategoriController *controller.KategoriController,
	produkController *controller.ProdukController,
	fotoController *controller.FotoProdukController,
	trxController *controller.TrxController) {

	app.Static("/uploads", "./public/uploads")

	app.Post("/register", userController.Register)
	app.Post("/login", userController.Login)

	api := app.Group("/api", middleware.Protected())

	api.Get("/users/me", userController.GetMyProfile)
	api.Put("/users/me", userController.UpdateMyProfile)

	api.Get("/toko/me", tokoController.GetMyToko)
	api.Put("/toko/me", tokoController.UpdateMyToko)

	api.Post("/alamat", alamatController.CreateAlamat)
	api.Get("/alamat", alamatController.GetMyAlamat)
	api.Put("/alamat/:id", alamatController.UpdateAlamat)
	api.Delete("/alamat/:id", alamatController.DeleteAlamat)

	api.Post("/kategori", kategoriController.CreateKategori)
	api.Get("/kategori", kategoriController.GetAllKategori)
	api.Get("/kategori/:id", kategoriController.GetKategoriByID)
	api.Put("/kategori/:id", kategoriController.UpdateKategori)
	api.Delete("/kategori/:id", kategoriController.DeleteKategori)

	api.Post("/produk", produkController.CreateProduk)
	api.Get("/produk", produkController.GetAllProduk)
	api.Get("/produk/:id", produkController.GetProdukByID)
	api.Put("/produk/:id", produkController.UpdateProduk)
	api.Delete("/produk/:id", produkController.DeleteProduk)

	api.Post("/produk/foto", fotoController.UploadFoto)

	api.Post("/trx", trxController.Checkout)
}

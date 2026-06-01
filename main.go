package main

import (
	"evermos-api/config"
	"evermos-api/controller"
	"evermos-api/domain"
	"evermos-api/repository"
	"evermos-api/routes"
	"evermos-api/usecase"
	"log"

	"github.com/gofiber/fiber/v2"
)

func main() {
	config.ConnectDB()

	config.DB.AutoMigrate(
		&domain.User{},
		&domain.Toko{},
		&domain.Alamat{},
		&domain.Kategori{},
		&domain.Produk{},
		&domain.FotoProduk{},
		&domain.LogProduk{},
		&domain.Trx{},
		&domain.DetailTrx{},
	)

	userRepo := repository.NewUserRepository(config.DB)
	userUsecase := usecase.NewUserUsecase(userRepo)
	userController := controller.NewUserController(userUsecase)

	tokoRepo := repository.NewTokoRepository(config.DB)
	tokoUsecase := usecase.NewTokoUsecase(tokoRepo)
	tokoController := controller.NewTokoController(tokoUsecase)

	alamatRepo := repository.NewAlamatRepository(config.DB)
	alamatUsecase := usecase.NewAlamatUsecase(alamatRepo)
	alamatController := controller.NewAlamatController(alamatUsecase)

	kategoriRepo := repository.NewKategoriRepository(config.DB)
	kategoriUsecase := usecase.NewKategoriUsecase(kategoriRepo)
	kategoriController := controller.NewKategoriController(kategoriUsecase)

	produkRepo := repository.NewProdukRepository(config.DB)
	produkUsecase := usecase.NewProdukUsecase(produkRepo, tokoRepo)
	produkController := controller.NewProdukController(produkUsecase)

	fotoRepo := repository.NewFotoProdukRepository(config.DB)
	fotoUsecase := usecase.NewFotoProdukUsecase(fotoRepo, produkRepo, tokoRepo)
	fotoController := controller.NewFotoProdukController(fotoUsecase)

	trxRepo := repository.NewTrxRepository(config.DB)
	trxUsecase := usecase.NewTrxUsecase(trxRepo, produkRepo)
	trxController := controller.NewTrxController(trxUsecase)

	app := fiber.New()

	routes.SetupRoutes(app, userController, tokoController, alamatController, kategoriController, produkController, fotoController, trxController)

	log.Fatal(app.Listen(":8080"))
}

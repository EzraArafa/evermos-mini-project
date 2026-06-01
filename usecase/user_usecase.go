package usecase

import (
	"errors"
	"evermos-api/domain"
	"evermos-api/repository"
	"os"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type UserUsecase struct {
	userRepo *repository.UserRepository
}

func NewUserUsecase(repo *repository.UserRepository) *UserUsecase {
	return &UserUsecase{userRepo: repo}
}

type RegisterRequest struct {
	Nama      string `json:"nama"`
	KataSandi string `json:"kata_sandi"`
	NoTelp    string `json:"no_telp"`
	Email     string `json:"email"`
	NamaToko  string `json:"nama_toko"`
}

func (u *UserUsecase) Register(req RegisterRequest) error {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.KataSandi), bcrypt.DefaultCost)
	if err != nil {
		return errors.New("gagal memproses kata sandi")
	}

	user := domain.User{
		Nama:      req.Nama,
		KataSandi: string(hashedPassword),
		NoTelp:    req.NoTelp,
		Email:     req.Email,
	}

	err = u.userRepo.CreateUser(&user)
	if err != nil {
		if strings.Contains(err.Error(), "Duplicate entry") {
			return errors.New("email atau nomor telepon sudah terdaftar")
		}
		return err
	}

	toko := domain.Toko{
		IDUser:   user.ID,
		NamaToko: req.NamaToko,
	}

	err = u.userRepo.CreateToko(&toko)
	if err != nil {
		return err
	}

	return nil
}

type LoginRequest struct {
	Email     string `json:"email"`
	KataSandi string `json:"kata_sandi"`
}

func (u *UserUsecase) Login(req LoginRequest) (string, error) {
	user, err := u.userRepo.FindByEmail(req.Email)
	if err != nil {
		return "", errors.New("email atau kata sandi salah")
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.KataSandi), []byte(req.KataSandi))
	if err != nil {
		return "", errors.New("email atau kata sandi salah")
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id":  user.ID,
		"is_admin": user.IsAdmin,
		"exp":      time.Now().Add(time.Hour * 72).Unix(),
	})

	tokenString, err := token.SignedString([]byte(os.Getenv("JWT_SECRET")))
	if err != nil {
		return "", errors.New("gagal memproses token")
	}

	return tokenString, nil
}

type UpdateProfileRequest struct {
	Nama         string `json:"nama"`
	JenisKelamin string `json:"jenis_kelamin"`
	Tentang      string `json:"tentang"`
	Pekerjaan    string `json:"pekerjaan"`
	IDProvinsi   string `json:"id_provinsi"`
	IDKota       string `json:"id_kota"`
}

func (u *UserUsecase) GetMyProfile(id uint) (*domain.User, error) {
	return u.userRepo.FindByID(id)
}

func (u *UserUsecase) UpdateMyProfile(id uint, req UpdateProfileRequest) (*domain.User, error) {
	user, err := u.userRepo.FindByID(id)
	if err != nil {
		return nil, errors.New("user tidak ditemukan")
	}

	if req.Nama != "" {
		user.Nama = req.Nama
	}
	if req.JenisKelamin != "" {
		user.JenisKelamin = req.JenisKelamin
	}
	if req.Tentang != "" {
		user.Tentang = req.Tentang
	}
	if req.Pekerjaan != "" {
		user.Pekerjaan = req.Pekerjaan
	}
	if req.IDProvinsi != "" {
		user.IDProvinsi = req.IDProvinsi
	}
	if req.IDKota != "" {
		user.IDKota = req.IDKota
	}

	err = u.userRepo.UpdateUser(user)
	if err != nil {
		return nil, errors.New("gagal mengupdate profil")
	}

	return user, nil
}

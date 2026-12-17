package handlers

import (
	"net/http"
	"shoplist/configs"
	"shoplist/db"
	"shoplist/middlewares"
	"shoplist/models"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"
)

func signUp(c echo.Context) error {
	username := c.FormValue("username")
	password := c.FormValue("password")
	if username == "" || password == "" {
		return echo.ErrBadRequest
	}
	err := db.CreateUser(&models.User{
		Username: username,
		Password: password,
	})
	if err != nil {
		return c.String(http.StatusConflict, "User already exists")
	}
	return c.String(http.StatusOK, "User "+username+" Created")
}

func login(c echo.Context) error {
	username := c.FormValue("username")
	password := c.FormValue("password")
	if username == "" || password == "" {
		return echo.ErrBadRequest
	}
	user := new(models.User)
	// Throws unauthorized error
	if valid, err := db.ValidateUser(username, password, user); !valid || err != nil {
		return echo.ErrUnauthorized
	}

	// Set custom claims
	claims := &middlewares.JwtCustomClaim{
		UserId: user.ID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour * 24)),
		},
	}

	// Create token with claims
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// Generate encoded token and send it as response.
	t, err := token.SignedString(configs.JWT_SECRET)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, echo.Map{
		"token": t,
	})
}

func AuthRouter(r *echo.Echo) {

	r.POST("/login", login)
	r.POST("/signup", signUp)

}

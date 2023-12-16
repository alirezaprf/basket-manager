package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"shoplist/db"
	"shoplist/middlewares"
	"shoplist/models"
	"strconv"

	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

func default_error(c echo.Context) error {
	return c.String(http.StatusInternalServerError, "Something went wrong")
}
func invalid_json_error(c echo.Context) error {
	return c.String(http.StatusBadRequest, "Invalid Json Object for data")
}

func isValidJSON(s string) bool {
	if len(s) == 0 {
		return true
	}
	var js json.RawMessage
	return json.Unmarshal([]byte(s), &js) == nil
}

func getUidofJWT(c echo.Context) (uint, error) {
	user := c.Get("user").(*jwt.Token)

	claims := user.Claims.(*middlewares.JwtCustomClaim)
	uid := claims.UserId

	if user.Valid {
		return uid, nil
	}
	return 0, errors.New("user not valid")
}

// BasketRouter os responsible to bind everey api endpoint related to /basket
func BasketRouter(router *echo.Echo) {
	basket_group := router.Group("/basket")

	basket_group.Use(middlewares.JWTMiddleware)

	basket_group.GET("/", get_baskets)         // returns a list of baskets
	basket_group.POST("/", create_basket)      // creates a new basket
	basket_group.PATCH("/:id", update_basket)  // updates the given basket
	basket_group.GET("/:id", get_my_basket)    // reutrns the given basket
	basket_group.DELETE("/:id", delete_basket) //deletes the given backset
}

func get_baskets(c echo.Context) error {
	uid, err := getUidofJWT(c)
	if err != nil {
		return echo.ErrUnauthorized
	}
	baskets, err := db.GetBaskets(uid)
	if err != nil {
		return c.String(http.StatusInternalServerError, err.Error())
	}
	return c.JSON(http.StatusOK, baskets)

}
func create_basket(c echo.Context) error {

	b := models.Basket{}
	uid, err := getUidofJWT(c)
	if err != nil {
		return echo.ErrUnauthorized
	}
	c.Bind(&b)
	b.UserID = uid

	if !isValidJSON(b.Data) {
		return invalid_json_error(c)
	}

	err = db.CreateBasket(&b)
	if err != nil {
		return default_error(c)
	}
	return c.JSON(http.StatusOK, map[string]any{
		"id":      b.ID,
		"user_id": uid,
	})

}
func update_basket(c echo.Context) error {

	uid, err := getUidofJWT(c)
	if err != nil {
		return echo.ErrUnauthorized
	}

	id_param := c.Param("id")
	id, err := strconv.ParseUint(id_param, 10, 64)

	if err != nil {
		return c.String(http.StatusBadRequest, "Param Id is missing/invalid")
	}
	b := models.Basket{}

	c.Bind(&b)
	b.UserID = uid

	if !isValidJSON(b.Data) {
		return invalid_json_error(c)
	}

	b.ID = uint(id)

	updated, err := db.UpdateBasket(&b, map[string]any{
		"data":  b.Data,
		"state": b.State,
	})
	if err != nil {
		return default_error(c)
	}
	if !updated {
		return c.String(http.StatusBadRequest, "Invalid ID / Completed Order")
	}
	return c.JSON(http.StatusOK, map[string]any{
		"id":      id,
		"updated": updated,
		"data":    b,
	})

}
func get_my_basket(c echo.Context) error {
	uid, err := getUidofJWT(c)
	if err != nil {
		return echo.ErrUnauthorized
	}

	id_param := c.Param("id")
	id, err := strconv.ParseUint(id_param, 10, 64)

	if err != nil {
		return c.String(http.StatusBadRequest, "Param Id is missing/invalid")
	}
	b := models.Basket{ID: uint(id), UserID: uid}

	err = db.Getbasket(&b)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return c.String(http.StatusNotFound, "Not Found")
		}
		return default_error(c)
	}
	return c.JSON(http.StatusOK, b)
}
func delete_basket(c echo.Context) error {
	uid, err := getUidofJWT(c)
	if err != nil {
		return echo.ErrUnauthorized
	}

	id_param := c.Param("id")
	id, err := strconv.ParseUint(id_param, 10, 64)

	if err != nil {
		return c.String(http.StatusBadRequest, "Param Id is missing/invalid")
	}
	b := models.Basket{
		ID:     uint(id),
		UserID: uid,
	}
	deleted, err := db.DeleteBasket(&b)
	if err != nil {
		return default_error(c)
	}
	return c.JSON(http.StatusOK, map[string]any{
		"id":      id,
		"deleted": deleted,
	})
}

// func restricted(c echo.Context) error {
// user := c.Get("user").(*jwt.Token)
// claims := user.Claims.(*jwtCustomClaims)
// uid := claims.UserId
// 	return c.String(http.StatusOK, "Welcome ")
// }

// func main() {
// 	e := echo.New()

// 	// Middleware
// 	e.Use(middleware.Logger())
// 	e.Use(middleware.Recover())

// 	// Login route
// 	e.POST("/login", login)

// 	// Unauthenticated route
// 	e.GET("/", accessible)

// 	// Restricted group
// 	r := e.Group("/restricted")

// 	// Configure middleware with the custom claims type
// 	config := echojwt.Config{
// 		NewClaimsFunc: func(c echo.Context) jwt.Claims {
// 			return new(jwtCustomClaims)
// 		},
// 		SigningKey: []byte("secret"),
// 	}
// 	r.Use(echojwt.WithConfig(config))
// 	r.GET("", restricted)

// 	e.Logger.Fatal(e.Start(":1323"))
// }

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
	return c.String(http.StatusBadRequest, "Invalid basket payload")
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

// BasketRouter registers the authenticated basket endpoints.
func BasketRouter(router *echo.Echo) {
	basket_group := router.Group("/basket")

	basket_group.Use(middlewares.JWTMiddleware)

	basket_group.GET("/", get_baskets)         // returns a list of baskets
	basket_group.POST("/", create_basket)      // creates a new basket
	basket_group.PATCH("/:id", update_basket)  // updates the given basket
	basket_group.GET("/:id", get_my_basket)    // returns the given basket
	basket_group.DELETE("/:id", delete_basket) // deletes the given basket
}

func get_baskets(c echo.Context) error {
	uid, err := getUidofJWT(c)
	if err != nil {
		return echo.ErrUnauthorized
	}
	baskets, err := db.GetBaskets(uid)
	if err != nil {
		return default_error(c)
	}
	return c.JSON(http.StatusOK, baskets)

}
func create_basket(c echo.Context) error {

	b := models.Basket{}
	uid, err := getUidofJWT(c)
	if err != nil {
		return echo.ErrUnauthorized
	}
	if err := c.Bind(&b); err != nil || !isValidJSON(b.Data) {
		return invalid_json_error(c)
	}
	b = models.Basket{Data: b.Data, State: b.State, UserID: uid}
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
	id, err := strconv.ParseUint(id_param, 10, strconv.IntSize)

	if err != nil || id == 0 {
		return c.String(http.StatusBadRequest, "Param Id is missing/invalid")
	}
	var changes struct {
		Data  *string `json:"data"`
		State *string `json:"state"`
	}
	if err := c.Bind(&changes); err != nil {
		return invalid_json_error(c)
	}
	values := map[string]any{}
	if changes.Data != nil {
		if !json.Valid([]byte(*changes.Data)) {
			return invalid_json_error(c)
		}
		values["data"] = *changes.Data
	}
	if changes.State != nil {
		if *changes.State != "PENDING" && *changes.State != "COMPLETED" {
			return invalid_json_error(c)
		}
		values["state"] = *changes.State == "COMPLETED"
	}
	if len(values) == 0 {
		return invalid_json_error(c)
	}
	b := models.Basket{ID: uint(id), UserID: uid}
	updated, err := db.UpdateBasket(&b, values)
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
	id, err := strconv.ParseUint(id_param, 10, strconv.IntSize)

	if err != nil || id == 0 {
		return c.String(http.StatusBadRequest, "Param Id is missing/invalid")
	}
	b := models.Basket{ID: uint(id), UserID: uid}

	err = db.GetBasket(&b)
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
	id, err := strconv.ParseUint(id_param, 10, strconv.IntSize)

	if err != nil || id == 0 {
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

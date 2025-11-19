package controller

import (
	"crypto/sha256"
	"fmt"
	"net/http"

	"golang.org/x/crypto/bcrypt"
	"roomres/api/action"
	"roomres/api/controller/auth"
	. "roomres/api/model"

	"github.com/labstack/echo"
)

type AdminAuthController struct {
	Context    echo.Context
	UserAction *action.UserAction
	AuthKey    string
}

func NewAuthController(context echo.Context, authKey string) *AdminAuthController {
	return &AdminAuthController{
		Context:    context,
		UserAction: action.NewUserAction(context),
		AuthKey:    authKey,
	}
}

func (m *AdminAuthController) Login() error {

	user := &User{}
	if err := m.Context.Bind(&user); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Input data is wrong")
	}

	admin, err := m.UserAction.GetUserByName(user.Username)

	if err != nil {
		return echo.NewHTTPError(http.StatusUnauthorized, "Username or password is wrong")
	}

	//fmt.Printf("passwrds >>%s<< ,  >>%s<< \n", admin.Password, user.Password)

	err = bcrypt.CompareHashAndPassword([]byte(admin.Password), []byte(user.Password))
	if err != nil {
		return echo.NewHTTPError(http.StatusUnauthorized, "Username or password is wrong")
	}

	// if admin.Password != user.Password {
	// 	return echo.NewHTTPError(http.StatusUnauthorized, "Username or password is wrong")
	// }
	// generate encoded token and send it as response.
	t, err := auth.GenerateToken(admin.Username, m.AuthKey, admin.Id)
	if err != nil {
		return echo.NewHTTPError(http.StatusExpectationFailed, "Something is wrong")
	}

	return m.Context.JSON(http.StatusOK, LoginResult{
		Token: t,
		User:  admin,
	})
}

func GenerateHash(value string) string {
	// value = strings.ToLower(strings.TrimSpace(value))
	hash := sha256.New()
	hash.Write([]byte(value))
	return fmt.Sprintf("%x", hash.Sum(nil))
}

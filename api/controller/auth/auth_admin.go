package auth

import (
	"fmt"
	"net/http"
	"roomres/action/auth"
	"roomres/repository"
	"roomres/rrcontext"

	"github.com/dgrijalva/jwt-go"
	"github.com/labstack/echo"

	"github.com/labstack/gommon/log"
)

func invalidUser(c echo.Context) bool {

	fmt.Printf("TESTTESTTEST  !!!!!! \n")

	token := c.Get("user").(*jwt.Token)
	claims := token.Claims.(jwt.MapClaims)

	userId := claims["sub"].(float64)

	if userId == 0 {
		return true
	}

	repositoryFactory := c.Get("repositoryFactory").(*repository.RepositoryFactory)
	user := repositoryFactory.CreateUserRepository().Get(int(userId))

	if user == nil {
		return true
	}

	return false
}

func AuthAdminRequired(f func(c echo.Context, rrContext *rrcontext.Context) error, authAction *auth.AuthAction, GetRRContext func(c echo.Context, authAction *auth.AuthAction) *rrcontext.Context) echo.HandlerFunc {
	return func(c echo.Context) (err error) {
		// checking expire date
		if expiredFromToken(c) {
			log.Error("Token is expired.")
			return echo.NewHTTPError(http.StatusUnauthorized, "Token is expired")
		}
		rrContext := GetRRContext(c, authAction)

		if !rrContext.User.IsAdminOnly() || rrContext.User.Status != repository.USER_STATUS_ACTIVE {
			log.Error("Invalid user")
			return echo.NewHTTPError(http.StatusUnauthorized, "User not found")
		}

		f(c, rrContext)

		return nil
	}
}

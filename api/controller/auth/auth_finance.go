package auth

import (
	"net/http"
	"roomres/action/auth"
	"roomres/rrcontext"

	"github.com/labstack/echo"

	"github.com/labstack/gommon/log"
)

func AuthFinanceRequired(f func(c echo.Context, rrContext *rrcontext.Context) error, authAction *auth.AuthAction, GetRRContext func(c echo.Context, authAction *auth.AuthAction) *rrcontext.Context) echo.HandlerFunc {
	return func(c echo.Context) (err error) {
		// checking expire date
		if expiredFromToken(c) {
			log.Error("Token is expired.")
			return echo.NewHTTPError(http.StatusUnauthorized, "Token is expired")
		}
		rrContext := GetRRContext(c, authAction)
		if !rrContext.User.IsAdmin() {
			log.Error("Invalid user")
			return echo.NewHTTPError(http.StatusUnauthorized, "User not found")
		}

		f(c, rrContext)

		return nil
	}
}

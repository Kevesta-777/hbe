package auth

import (
	"net/http"
	"roomres/action/auth"
	"roomres/repository"
	"roomres/utils"
	"time"

	"github.com/labstack/echo"
	"github.com/labstack/gommon/log"
	"github.com/patrickmn/go-cache"

	jwt "github.com/dgrijalva/jwt-go"
	"gopkg.in/mgo.v2/bson"
)

// GenerateAPIToken returns a token after generating it with user info
func GenerateAPIToken(username string, authKey string, userId int) (string, error) {
	// Create token
	token := jwt.New(jwt.SigningMethodHS256)

	// Set claims
	claims := token.Claims.(jwt.MapClaims)
	claims["username"] = username
	claims["sub"] = float64(userId)
	claims["exp"] = time.Now().Add(time.Hour * (24*7*2 + 12)).Unix()

	// Generate encoded token and return
	return token.SignedString([]byte(authKey))
}

// InfoFromAPIToken retrieves user info from the token
func InfoFromAPIToken(c echo.Context) (bson.ObjectId, string) {
	token := c.Get("user").(*jwt.Token)
	claims := token.Claims.(jwt.MapClaims)

	var objid bson.ObjectId
	var role string

	// Retrieve object id of clientGenerateToken
	if claims["idx"] != nil {
		idx := claims["idx"].(string)
		if bson.IsObjectIdHex(idx) {
			objid = bson.ObjectIdHex(idx)
		}
	}

	// Retrieve role: admin, user
	if claims["role"] != nil {
		role = claims["role"].(string)
	}

	return objid, role
}

// expiredFromAPIToken checks if the token has expired
func expiredFromAPIToken(c echo.Context) bool {
	tokenInterface := c.Get("user")
	if tokenInterface == nil {
		log.Error("Token is missing from context.")
		return true // Consider token expired or missing
	}

	token, ok := tokenInterface.(*jwt.Token)
	if !ok {
		log.Error("Token is not of type *jwt.Token.")
		return true // Consider token expired or invalid
	}

	claims := token.Claims.(jwt.MapClaims)
	exp := claims["exp"].(float64)

	return exp <= float64(time.Now().Unix())
}

// APIAuthRequired middleware to ensure user is authenticated
func APIAuthRequired(f func(c echo.Context) error) echo.HandlerFunc {
	return func(c echo.Context) (err error) {
		if expiredFromAPIToken(c) {
			log.Error("Token is expired.")
			return echo.NewHTTPError(http.StatusUnauthorized, "Token is expired")
		}

		tokenInterface := c.Get("user")
		if tokenInterface == nil {
			log.Error("Token is missing from context.")
			return echo.NewHTTPError(http.StatusUnauthorized, "Token is missing")
		}

		token, ok := tokenInterface.(*jwt.Token)
		if !ok {
			log.Error("Token is not of type *jwt.Token.")
			return echo.NewHTTPError(http.StatusUnauthorized, "Invalid token format")
		}

		claims := token.Claims.(jwt.MapClaims)
		userId := int(claims["sub"].(float64))

		authAction := c.Get("authAction").(*auth.AuthAction)

		_, agency := GetAPIUserAndAgencyByUserId(c, userId)

		if agency.SettingsCheckMfa() {
			result := authAction.CheckMfaVerification(userId)
			if !result {
				log.Error("Access is not allowed.")
				return echo.NewHTTPError(http.StatusUnauthorized, "Access is not allowed.")
			}
		}

		return f(c)
	}
}

// GetAPIUserAndAgencyByUserId retrieves user and agency information by user ID
func GetAPIUserAndAgencyByUserId(c echo.Context, userId int) (user *repository.User, agency *repository.Agency) {
	localCache := c.Get("localCache").(*cache.Cache)
	authAction := c.Get("authAction").(*auth.AuthAction)

	if userCache, found := localCache.Get(utils.LocalCacheUserKey(userId)); found {
		user = userCache.(*repository.User)
	} else {
		user = authAction.GetUser(userId)
	}

	if agencyCache, found := localCache.Get(utils.LocalCacheAgencyKey(user.AgencyId)); found {
		agency = agencyCache.(*repository.Agency)
	} else {
		agency = authAction.GetAgency(user.AgencyId)
	}

	return
}

package auth

import (
	"fmt"
	"github.com/patrickmn/go-cache"
	"net/http"
	"roomres/action/auth"
	"roomres/repository"
	"roomres/utils"
	"time"

	jwt "github.com/dgrijalva/jwt-go"
	"github.com/labstack/echo"
	"github.com/labstack/gommon/log"
	"gopkg.in/mgo.v2/bson"
)

// GenerateToken returns token after generate with user
func GenerateToken(username string, authKey string, userId int) (string, error) {
	// create token
	token := jwt.New(jwt.SigningMethodHS256)

	// set claims
	claims := token.Claims.(jwt.MapClaims)
	claims["username"] = username
	claims["sub"] = float64(userId)
	claims["exp"] = time.Now().Add(time.Hour * (24*7*2 + 12)).Unix()
	//claims["exp"] = time.Now().Add(time.Hour * (24*7 + 12)).Unix()
	//claims["exp"] = time.Now().Add(time.Minute).Unix()

	// generate encoded token and send it as response.
	t, err := token.SignedString([]byte(authKey))
	return t, err
}

// InfoFromToken returns idx from token
func InfoFromToken(c echo.Context) (bson.ObjectId, string) {
	token := c.Get("user").(*jwt.Token)
	claims := token.Claims.(jwt.MapClaims)

	var objid bson.ObjectId
	var role string
	// retrieve object id of clientGenerateToken
	if claims["idx"] != nil {
		var idx string
		idx = claims["idx"].(string)
		if bson.IsObjectIdHex(idx) {
			objid = bson.ObjectIdHex(idx)
		}

	}
	// retrieve role: admin, user
	if claims["role"] != nil {
		role = claims["role"].(string)
	}

	return objid, role
}

func expiredFromToken(c echo.Context) bool {

	token := c.Get("user").(*jwt.Token)
	claims := token.Claims.(jwt.MapClaims)

	fmt.Printf("token %v\n", claims["sub"])

	return false

	// exp, err := time.Parse(time.RFC3339, claims["exp"].(string))
	// if err != nil {

	// 	fmt.Printf("ERROR claming token %s", claims["exp"].(string))

	// 	return true
	// }
	exp := claims["exp"].(float64)

	//fmt.Printf("TOKEN TIME=%f %f\n", exp, float64(time.Now().Unix()))
	if exp > (float64(time.Now().Unix())) {
		return false
	} else {
		return true
	}
}

// AuthRequired run function when user logged in.
func AuthRequired(f func(c echo.Context) error) echo.HandlerFunc {
	return func(c echo.Context) (err error) {
		// checking expire date
		if expiredFromToken(c) {
			log.Error("Token is expired.")
			return echo.NewHTTPError(http.StatusUnauthorized, "Token is expired")
		}

		path := c.Path()
		if path != "/v2/loyalty/getuserinfo" &&
			path != "/v2/pendo/checkUserTracking" &&
			path != "/v2/mfa/sendcode" &&
			path != "/v2/mfa/submitcode" {
			// Bypass above 4 apis because they should be used before mfa verification
			authAction := c.Get("authAction").(*auth.AuthAction)
			token := c.Get("user").(*jwt.Token)
			claims := token.Claims.(jwt.MapClaims)
			userId := int(claims["sub"].(float64))

			_, agency := GetUserAndAgencyByUserId(c, userId)

			if agency.SettingsCheckMfa() {
				result := authAction.CheckMfaVerification(userId)
				if !result {
					log.Error("Access is not allowed.")
					return echo.NewHTTPError(http.StatusUnauthorized, "Access is not allowed.")
				}
			}
		}

		f(c)

		return nil
	}
}

func GetUserAndAgencyByUserId(c echo.Context, userId int) (user *repository.User, agency *repository.Agency) {
	localCache := c.Get("localCache").(*cache.Cache)
	authAction := c.Get("authAction").(*auth.AuthAction)

	if userCache, found := localCache.Get(utils.LocalCacheUserKey(userId)); found {
		user = userCache.(*repository.User)
		//fmt.Println("cache - GetUserAndAgencyByUserId", "user", userId)
	} else {
		user = authAction.GetUser(userId)
	}

	if agencyCache, found := localCache.Get(utils.LocalCacheAgencyKey(user.AgencyId)); found {
		agency = agencyCache.(*repository.Agency)
		//fmt.Println("cache - GetUserAndAgencyByUserId", "agency", user.AgencyId)
	} else {
		agency = authAction.GetAgency(user.AgencyId)
	}

	return
}

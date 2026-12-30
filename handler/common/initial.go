package common

import (
	"elichika/config"
	"elichika/encrypt"
	"elichika/locale"
	"elichika/router"
	"elichika/shutdown"
	"elichika/userdata"
	"elichika/utils"

	"encoding/json"

	"io"
	"log"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

func initial(ctx *gin.Context) {
	if shutdown.IsShutdown() {
		ctx.Abort()
		return
	}
	shutdown.StartConnection()
	defer shutdown.FinishConnection()
	body, err := io.ReadAll(ctx.Request.Body)
	utils.CheckErr(err)

	defer ctx.Request.Body.Close()

	log.Println("Accepting: ", ctx.Request.URL.String())

	lang, _ := ctx.GetQuery("l")
	if lang == "" {
		lang = "ja"
	}
	loc := locale.EnsureLoaded(lang)
	locale.RememberLocale(lang)
	ctx.Set("locale", loc)
	ctx.Set("gamedata", loc.Gamedata)
	ctx.Set("dictionary", loc.Dictionary)
	ctx.Set("sign_key", config.DefaultSessionKey)

	userId, userIdErr := strconv.Atoi(ctx.Query("u"))
	ctx.Set("user_id", userId)

	ctx.Set("ep", ctx.Request.URL.String())

	messages := []json.RawMessage{}
	err = json.Unmarshal(body, &messages)
	utils.CheckErr(err)

	n := len(messages)
	ctx.Set("reqBody", &messages[n-2])
	sign := ""
	err = json.Unmarshal(messages[n-1], &sign)
	utils.CheckErr(err)

	var session *userdata.Session
	defer func() { session.Close() }()
	// the session will always be closed this way
	// this session will be passed downstream using ctx, any panic in handling will lead to the whole request being ignored
	// finally, if it managed to reach the end then session.Finalize() is called
	// session.Finalize() will be called before generating the response:
	// - Responses should use a pointer to user model, so we can create the response object, but it will use user model after finalize

	if userIdErr == nil {
		session = userdata.GetSession(ctx, int32(userId))
		if session == nil {
			log.Panic("session is nil, use a transfer to get a proper user id")
		}
		ctx.Set("sign_key", session.SessionKey())
		// signAuth := encrypt.HMAC_SHA1_Encrypt([]byte(ctx.Request.URL.String()+" "+string(messages[n-2])), session.AuthorizationKey())
		// signSession := encrypt.HMAC_SHA1_Encrypt([]byte(ctx.Request.URL.String()+" "+string(messages[n-2])), session.SessionKey())
		// log.Println("auth: ", signAuth, "\nactual: ", string(messages[n-1]))
		// log.Println("session: ", signSession, "\nactual: ", string(messages[n-1]))
		commandId, _ := strconv.Atoi(ctx.Query("id"))
		if strings.HasPrefix(ctx.Request.URL.String(), "/login/login?") {
			signAuth := encrypt.HMAC_SHA1_Encrypt([]byte(ctx.Request.URL.String()+" "+string(messages[n-2])),
				session.AuthorizationKey())
			if sign != signAuth { // incorrect auth key, reject
				log.Panic("wrong authentication key, sign-in again using password")
			}
			session.AuthenticationData.CommandId = int32(commandId)
		} else {
			signSession := encrypt.HMAC_SHA1_Encrypt([]byte(ctx.Request.URL.String()+" "+string(messages[n-2])),
				session.SessionKey())
			if sign != signSession { // incorrect auth key, reject
				log.Panic("wrong session key")
			}
			if session.AuthenticationData.CommandId+1 != int32(commandId) {
				log.Panic("wrong command id")
			} else {
				session.AuthenticationData.CommandId++
			}
		}
	} else { // no user id, use the start up key
		signStartUp := encrypt.HMAC_SHA1_Encrypt([]byte(ctx.Request.URL.String()+" "+string(messages[n-2])),
			locale.Locales[lang].StartupKey)
		if sign != signStartUp { // incorrect start up key, reject
			log.Println("startup: ", signStartUp, "\nactual: ", sign)
			log.Panic("wrong startup key, get the correct app version")
		}
	}
	ctx.Set("session", session)
	ctx.Next()
}

func init() {
	router.AddInitialHandler("/", initial)
}

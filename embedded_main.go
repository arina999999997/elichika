//go:build embedded

package main

import (
	"elichika/config"
	"elichika/embedded"
	_ "elichika/handler"
	"elichika/locale"
	"elichika/log"
	"elichika/router"
	_ "elichika/subsystem"
	"elichika/userdata"
	_ "elichika/webui"

	"github.com/gin-gonic/gin"
)

func init() {
	log.Println("Entered main init")
	log.Println("Start loading userdata")
	userdata.Init()
	gin.SetMode(gin.ReleaseMode)

	r := gin.Default()
	router.Router(r)
	log.Println("server address: ", *config.Conf.ServerAddress)
	log.Println("WebUI address: ", *config.Conf.ServerAddress+"/webui/...")
	go func() {
		r.Run(*config.Conf.ServerAddress)
	}()
	log.Println("Exit main init, server should be live")
	embedded.SendLoadedSignal()
	log.ElichikaReady = true
	if preload := locale.PreloadLocale(); preload != "" {
		go locale.EnsureLoaded(preload)
	}
}

func main() {}

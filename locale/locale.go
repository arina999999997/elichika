package locale

import (
	"elichika/assetdata"
	"elichika/config"
	"elichika/db"
	"elichika/dictionary"
	"elichika/gamedata"
	"elichika/log"
	"elichika/serverdata"
	"elichika/utils"

	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"xorm.io/xorm"
)

// create one engine for each potential file being read
// each locale is free to create and store its own session
var (
	enginesMu            sync.Mutex
	engines              = map[string]*xorm.Engine{}
	assetLoadMu          sync.Mutex
	gamedataMu           sync.Mutex
	rememberLocaleMu     sync.Mutex
	lastRememberedLocale string
)

func GetEngine(path string) *xorm.Engine {
	enginesMu.Lock()
	defer enginesMu.Unlock()
	engine, exist := engines[path]
	if exist {
		return engine
	}
	engine, err := xorm.NewEngine("sqlite", path)
	utils.CheckErr(err)
	engines[path] = engine
	return engine
}

type Locale struct {
	Path          string
	Language      string
	StartupKey    []byte
	MasterVersion string
	Gamedata      *gamedata.Gamedata
	Dictionary    *dictionary.Dictionary

	loadMu sync.Mutex
	loaded bool
}

func (locale *Locale) LoadGamedata(syncChannel chan struct{}) {
	locale.Dictionary = new(dictionary.Dictionary)
	locale.Dictionary.Init(locale.Path, locale.Language)
	locale.Gamedata = new(gamedata.Gamedata)
	masterdataDb, err := db.NewDatabase(locale.Path + "masterdata.db")
	utils.CheckErr(err)
	locale.Gamedata.Init(locale.Language, masterdataDb, serverdata.Database, locale.Dictionary, syncChannel)
}

func (locale *Locale) LoadAsset() {
	assetLoadMu.Lock()
	defer assetLoadMu.Unlock()
	AssetdataEngine := GetEngine(fmt.Sprintf("%s/asset_a_%s.db", locale.Path, locale.Language))
	AssetdataEngine.SetMaxOpenConns(50)
	AssetdataEngine.SetMaxIdleConns(10)
	assetdata.Init(locale.Language, AssetdataEngine)

	AssetdataEngine = GetEngine(fmt.Sprintf("%s/asset_i_%s.db", locale.Path, locale.Language))
	AssetdataEngine.SetMaxOpenConns(50)
	AssetdataEngine.SetMaxIdleConns(10)
	assetdata.Init(locale.Language, AssetdataEngine)
}

func (locale *Locale) EnsureLoaded() {
	locale.loadMu.Lock()
	defer locale.loadMu.Unlock()
	if locale.loaded {
		return
	}
	start := time.Now()
	log.Println("Lazy-loading locale: ", locale.Language)
	syncChannel := make(chan struct{}, 1)
	go locale.LoadGamedata(syncChannel)
	locale.LoadAsset()
	<-syncChannel
	gamedataMu.Lock()
	gamedata.GamedataByLocale[locale.Language] = locale.Gamedata
	if gamedata.Instance == nil {
		gamedata.Instance = locale.Gamedata
	}
	gamedataMu.Unlock()
	locale.loaded = true
	log.Println("Finished lazy-loading locale ", locale.Language, " in: ", time.Since(start))
}

func EnsureLoaded(language string) *Locale {
	loc, ok := Locales[language]
	if !ok {
		log.Panic("unsupported locale: " + language)
	}
	loc.EnsureLoaded()
	return loc
}

func lastLocalePath() string {
	return config.RootPath + "last_locale.txt"
}

func PreloadLocale() string {
	if data, err := os.ReadFile(lastLocalePath()); err == nil {
		saved := strings.TrimSpace(string(data))
		if _, ok := Locales[saved]; ok {
			rememberLocaleMu.Lock()
			lastRememberedLocale = saved
			rememberLocaleMu.Unlock()
			return saved
		}
	}
	return config.DefaultPreloadLocale
}

func RememberLocale(language string) {
	if _, ok := Locales[language]; !ok {
		return
	}
	rememberLocaleMu.Lock()
	if lastRememberedLocale == language {
		rememberLocaleMu.Unlock()
		return
	}
	lastRememberedLocale = language
	rememberLocaleMu.Unlock()
	_ = os.WriteFile(lastLocalePath(), []byte(language+"\n"), 0644)
}

var (
	Locales map[string](*Locale)
)

func addLocale(path, language, masterVersion, startUpKey string) {
	locale := Locale{
		Path:          path,
		Language:      language,
		MasterVersion: masterVersion,
		StartupKey:    []byte(startUpKey),
	}
	Locales[language] = &locale
}

func init() {
	gamedata.GenerateLoadOrder()
	Locales = make(map[string](*Locale))
	addLocale(config.JpMasterdataPath, "ja", config.MasterVersionJp, config.JpStartupKey)
	addLocale(config.GlMasterdataPath, "en", config.MasterVersionGl, config.GlStartupKey)
	addLocale(config.GlMasterdataPath, "zh", config.MasterVersionGl, config.GlStartupKey)
	addLocale(config.GlMasterdataPath, "ko", config.MasterVersionGl, config.GlStartupKey)
	log.Println("Registered locales for lazy loading (ja, en, zh, ko)")
}

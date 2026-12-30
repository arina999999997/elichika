//go:build !dev

package assetdata

import (
	"elichika/log"

	"fmt"
)

type DownloadData struct {
	Locale       string
	File         string
	IsEntireFile bool // if this is set, the following fields are 0
	Start        int
	Size         int
}

func GetDownloadData(packname string) DownloadData {
	mu.RLock()
	defer mu.RUnlock()
	_, exist := Metapack[packname]
	if exist {
		return DownloadData{
			Locale:       NameToLocale[packname],
			File:         packname,
			IsEntireFile: true,
		}
	}
	pack, exist := Pack[packname]
	if !exist {
		log.Panic(fmt.Sprint("package doesn't exist: ", packname))
	}
	if pack.Metapack == nil {
		return DownloadData{
			Locale:       NameToLocale[packname],
			File:         packname,
			IsEntireFile: true,
		}
	} else {
		return DownloadData{
			Locale:       NameToLocale[pack.Metapack.MetapackName],
			File:         pack.Metapack.MetapackName,
			IsEntireFile: false,
			Start:        pack.MetapackOffset,
			Size:         pack.FileSize,
		}
	}
}

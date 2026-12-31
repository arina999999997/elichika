package assetdata

import (
	"elichika/log"
	"elichika/utils"

	"database/sql"
	"fmt"

	"xorm.io/xorm"
)

type PackType struct {
	PackageKey     string        `xorm:"'package_key'"`
	PackName       string        `xorm:"'pack_name'"`
	FileSize       int           `xorm:"'file_size'"`
	MetapackName   *string       `xorm:"'metapack_name'"`
	Metapack       *MetapackType `xorm:"-"`
	MetapackOffset int           `xorm:"'metapack_offset'"`
	Category       int           `xorm:"'category'"`
}

func loadPack(locale string, session *xorm.Session) {
	log.Println("Loading Pack")
	rows, err := session.Engine().DB().DB.Query(
		"SELECT pack_name, file_size, metapack_name, metapack_offset FROM m_asset_package_mapping",
	)
	utils.CheckErr(err)
	defer rows.Close()

	cnt := 0
	var packName string
	var fileSize int
	var metapackName sql.NullString
	var metapackOffset int
	for rows.Next() {
		err = rows.Scan(&packName, &fileSize, &metapackName, &metapackOffset)
		utils.CheckErr(err)

		if _, exist := Metapack[packName]; exist {
			log.Panic(fmt.Sprint("same name used for both a pack and a metapack: ", packName,
				"\nLocale: ", locale, ", previous locale: ", NameToLocale[packName]))
		}
		if previous, exist := Pack[packName]; exist {
			if previous.FileSize != fileSize {
				// TODO(assert): This doesn't necessarily imply all packs are the same, some test is necessary
				log.Panic(fmt.Sprint("pack name reused: ", *previous, packName, fileSize))
			}
			continue
		}
		pack := &PackType{
			PackName:       packName,
			FileSize:       fileSize,
			MetapackOffset: metapackOffset,
		}
		if metapackName.Valid {
			pack.Metapack = Metapack[metapackName.String]
		}
		Pack[packName] = pack
		NameToLocale[packName] = locale
		cnt++
	}
	utils.CheckErr(rows.Err())
	log.Printf("Loaded %d new pack\n", cnt)
}

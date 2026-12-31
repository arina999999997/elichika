package clientdb

import (
	"elichika/config"
	"elichika/log"
	"elichika/utils"

	"crypto/md5"
	"crypto/sha1"
	"encoding/hex"
	"io"
	"os"

	hwdecrypt "github.com/arina999999997/gohwdecrypt"
)

var (
	keySpec = hwdecrypt.HwdKeyset{
		Key1: 0x49e66da3,
		Key2: 0x59e1e89a,
		Key3: 0x24ebb207,
	}
)

func versionString(shaInHex string) string {
	// take the top xor with the bottom
	bytes, _ := hex.DecodeString(shaInHex)
	length := len(bytes) / 2
	return hex.EncodeToString(utils.Xor(bytes[:length], bytes[length:]))
}

func fileSha1(fileName string) []byte {
	h := sha1.New()
	f, err := os.Open(fileName)
	if err == nil {
		defer f.Close()
		_, _ = io.Copy(h, f)
	}
	return h.Sum(nil)
}

func fileSha1AndSize(fileName string) ([]byte, int) {
	h := sha1.New()
	var n int64
	f, err := os.Open(fileName)
	if err == nil {
		defer f.Close()
		n, _ = io.Copy(h, f)
	}
	return h.Sum(nil), int(n)
}

func updateClientDb(baseDir string, masterdataRefs []string) {
	versionBytes := []byte{}
	oldVersion := ""
	newFileVersion := map[string]string{}
	mMap := map[string]*manifest{}
	shaCache := map[string]string{}
	cachedSha1Hex := func(path string) string {
		if h, ok := shaCache[path]; ok {
			return h
		}
		h := hex.EncodeToString(fileSha1(path))
		shaCache[path] = h
		return h
	}
	for _, refPath := range masterdataRefs {
		log.Println(baseDir + refPath)
		f, err := os.Open(baseDir + refPath)
		utils.CheckErr(err)
		mMap[refPath] = newManifest(f)
		f.Close()
		if oldVersion == "" {
			oldVersion = mMap[refPath].Version
		} else if oldVersion != mMap[refPath].Version {
			log.Panic("manifest files must come from the same version")
		}
		for _, file := range mMap[refPath].Files {
			actualFileVersion := cachedSha1Hex(baseDir + file.Name)
			if actualFileVersion != file.SHA {
				newFileVersion[file.Name] = actualFileVersion
			}
			versionBytes = append(versionBytes, []byte(actualFileVersion)...)
		}
	}
	version := md5.Sum(versionBytes) // use md5 because it generate a 16 bytes string, which we can fold into 16 hex char
	newVersion := versionString(hex.EncodeToString(version[:]))
	os.MkdirAll(config.StaticDataPath+newVersion+"/", 0755)
	if newVersion == oldVersion {
		// check for integrity  of the data
		log.Println("Performing integrity check for version: ", oldVersion)
		updated := false
		for _, m := range mMap {
			for i := range m.Files {
				inputFile := baseDir + m.Files[i].Name
				existingFile := config.StaticDataPath + oldVersion + "/" + m.Files[i].Name
				if cachedSha1Hex(existingFile) != m.Files[i].EncryptedSHA {
					log.Println("Integrity error detected for file: ", m.Files[i].Name, ", rekeying")
					// remove the file first, if it exists
					if fileExist(existingFile) {
						err := os.Remove(existingFile)
						utils.CheckErr(err)
					}
					rekey(inputFile, existingFile, &m.Files[i], keySpec)
					delete(shaCache, existingFile)
					updated = true
				}
			}
		}
		if updated { // update all the manifest
			for refPath, m := range mMap {
				serialized := m.serialize()
				err := os.WriteFile(config.StaticDataPath+oldVersion+"/"+refPath, serialized, 0777)
				utils.CheckErr(err)
				err = os.WriteFile(baseDir+refPath, serialized, 0777)
				utils.CheckErr(err)
			}
		}
	} else {
		log.Println("Difference detected, new version: ", newVersion)
		for refPath, m := range mMap {
			m.Version = newVersion
			for i := range m.Files {
				ver, exists := newFileVersion[m.Files[i].Name]
				inputFile := baseDir + m.Files[i].Name
				outputFile := config.StaticDataPath + newVersion + "/" + m.Files[i].Name
				if !exists {
					// no need to change this file, but we have to copy it over from the existing version
					err := copy(config.StaticDataPath+oldVersion+"/"+m.Files[i].Name, outputFile)
					// if there is an error then something is wrong, here we assume the old version doesn't already exists, so we just key this file anyway
					if err == nil {
						continue
					}
					ver = m.Files[i].SHA
				}
				log.Println("Rekeying file: ", m.Files[i].Name)
				m.Files[i].SHA = ver
				rekey(inputFile, outputFile, &m.Files[i], keySpec)
			}
			serialized := m.serialize()
			err := os.WriteFile(config.StaticDataPath+newVersion+"/"+refPath, serialized, 0777)
			utils.CheckErr(err)
			err = os.WriteFile(baseDir+refPath, serialized, 0777)
			utils.CheckErr(err)
		}
	}
}

func init() {
	databaseInit()

	if config.EnableGlClientDb {
		masterdataRefGls := []string{}
		for _, p := range config.Platforms {
			for _, l := range config.GlLanguages {
				masterdataRefGls = append(masterdataRefGls, "masterdata_"+p+"_"+l)
			}
		}
		updateClientDb(config.GlMasterdataPath, masterdataRefGls)
		config.MasterVersionGl = readMasterdataManinest(config.GlMasterdataPath + "masterdata_a_en")
		log.Println("gl master version:", config.MasterVersionGl)
	}
	if config.EnableJpClientDb {
		masterdataRefJps := []string{}
		for _, p := range config.Platforms {
			for _, l := range config.JpLanguages {
				masterdataRefJps = append(masterdataRefJps, "masterdata_"+p+"_"+l)
			}
		}
		updateClientDb(config.JpMasterdataPath, masterdataRefJps)
		config.MasterVersionJp = readMasterdataManinest(config.JpMasterdataPath + "masterdata_a_ja")
		log.Println("jp master version:", config.MasterVersionJp)
	}
}

func readMasterdataManinest(path string) string {
	file, err := os.Open(path)
	utils.CheckErr(err)
	defer file.Close()
	buff := make([]byte, 1024)
	count, err := file.Read(buff)
	utils.CheckErr(err)
	if count < 21 {
		log.Panic("file too short")
	}
	length := int(buff[20])
	version := string(buff[21 : 21+length])
	return version
}

func copy(in, out string) error {
	file, err := os.ReadFile(in)
	if err != nil {
		return err
	}
	err = os.WriteFile(out, file, 0777)
	utils.CheckErr(err)
	return nil
}

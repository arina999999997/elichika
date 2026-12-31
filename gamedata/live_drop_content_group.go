package gamedata

import (
	"elichika/client"
	"elichika/generic/drop"
	"elichika/log"
	"elichika/utils"

	"xorm.io/xorm"
)

func loadLiveDropContentGroup(gamedata *Gamedata) {
	log.Println("Loading LiveDropContentGroup")
	gamedata.LiveDropContentGroup = make(map[int32]*drop.WeightedDropList[client.Content])

	var err error
	gamedata.MasterdataDb.Do(func(session *xorm.Session) {
		rows, qErr := session.Engine().DB().DB.Query(
			"SELECT drop_content_group_id, content_type, content_id, amount FROM m_live_drop_content",
		)
		if qErr != nil {
			err = qErr
			return
		}
		defer rows.Close()

		var groupId, contentType, contentId, amount int32
		for rows.Next() {
			if sErr := rows.Scan(&groupId, &contentType, &contentId, &amount); sErr != nil {
				err = sErr
				return
			}
			list, exist := gamedata.LiveDropContentGroup[groupId]
			if !exist {
				list = new(drop.WeightedDropList[client.Content])
				gamedata.LiveDropContentGroup[groupId] = list
			}
			list.AddItem(client.Content{
				ContentType:   contentType,
				ContentId:     contentId,
				ContentAmount: amount,
			}, gamedata.ContentRarity.GetWeight(contentType, contentId, amount))
		}
		err = rows.Err()
	})
	utils.CheckErr(err)
}

func init() {
	addLoadFunc(loadLiveDropContentGroup)
	addPrequisite(loadLiveDropContentGroup, loadContentRarity)
}

package gamedata

import (
	"elichika/client"
	"elichika/log"
	"elichika/utils"

	"xorm.io/xorm"
)

type TrainingTreeCellItemSet struct {
	// from m_training_tree_cell_item_set
	Id        int32            `xorm:"pk 'id'"`
	Resources []client.Content `xorm:"-"`
}

func loadTrainingTreeCellItemSet(gamedata *Gamedata) {
	log.Println("Loading TrainingCellItemSet")
	gamedata.TrainingTreeCellItemSet = make(map[int32]*TrainingTreeCellItemSet)

	type itemSetRow struct {
		Id       int32          `xorm:"'id'"`
		Resource client.Content `xorm:"extends"`
	}
	var allRows []itemSetRow
	var err error
	gamedata.MasterdataDb.Do(func(session *xorm.Session) {
		err = session.Table("m_training_tree_cell_item_set").OrderBy("id, content_type, content_id").Find(&allRows)
	})
	utils.CheckErr(err)
	for _, r := range allRows {
		set, ok := gamedata.TrainingTreeCellItemSet[r.Id]
		if !ok {
			set = &TrainingTreeCellItemSet{Id: r.Id}
			gamedata.TrainingTreeCellItemSet[r.Id] = set
		}
		set.Resources = append(set.Resources, r.Resource)
	}
}

func init() {
	addLoadFunc(loadTrainingTreeCellItemSet)
}

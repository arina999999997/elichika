package gamedata

import (
	"elichika/client"
	"elichika/log"
	"elichika/utils"

	"xorm.io/xorm"
)

type TrainingTreeCardParam struct {
	TrainingContentType int32 `xorm:"'training_content_type'"`
	Value               int32 `xorm:"'value'"`
}

type TrainingTreeCardStorySide struct {
	TrainingContentType int32 `xorm:"'training_content_type'"`
	TrainingContentNo   int32 `xorm:"'training_content_no'"` // assume to be always 1
	StorySideMId        int32 `xorm:"'story_side_m_id'"`
}

type TrainingTreeProgressReward struct {
	ActivateNum int            `xorm:"'activate_num'"`
	Reward      client.Content `xorm:"extends"`
}

type TrainingTree struct {
	// from m_training_tree
	Id                       int32                `xorm:"pk 'id'"`
	TrainingTreeMappingMId   *int32               `xorm:"'training_tree_mapping_m_id'"`
	TrainingTreeMapping      *TrainingTreeMapping `xorm:"-"`
	TrainingTreeCardParamMId int32                `xorm:"'training_tree_card_param_m_id'"`
	// from m_training_tree_card_param
	TrainingTreeCardParams []TrainingTreeCardParam `xorm:"-"` // 1 indexed
	// TrainingTreeCardPassiveSkillIncreaseMId int `xorm:"'training_tree_card_passive_skill_increase_m_id;"`
	// from m_training_tree_card_passive_skill_increase
	// basically only differ between level 5 max skill and level 7 max skill, not implemented here
	// TrainingTreeCardPassiveSkillIncrease

	// from m_training_tree_card_story_side
	TrainingTreeCardStorySides map[int32]int32 `xorm:"-"` // map from training_content_type to storySideMId
	// from m_training_tree_card_suit
	SuitMIds []int32 `xorm:"-"` // 1 indexed
	// from m_training_tree_card_voice
	NaviActionIds []int32 `xorm:"-"` // 1 indexed

	// from m_training_tree_progress_reward
	TrainingTreeProgressRewards []TrainingTreeProgressReward `xorm:"-"`
}

func (tree *TrainingTree) populate(gamedata *Gamedata) {
	tree.TrainingTreeMapping = gamedata.TrainingTreeMapping[*tree.TrainingTreeMappingMId]
	tree.TrainingTreeMappingMId = &tree.TrainingTreeMapping.Id
	tree.TrainingTreeCardParams = append([]TrainingTreeCardParam{{}}, tree.TrainingTreeCardParams...)
	if tree.TrainingTreeCardStorySides == nil {
		tree.TrainingTreeCardStorySides = make(map[int32]int32)
	}
	tree.SuitMIds = append([]int32{0}, tree.SuitMIds...)
	tree.NaviActionIds = append([]int32{0}, tree.NaviActionIds...)
}

func loadTrainingTree(gamedata *Gamedata) {
	log.Println("Loading TrainingTree")
	gamedata.TrainingTree = make(map[int32]*TrainingTree)
	var err error
	gamedata.MasterdataDb.Do(func(session *xorm.Session) {
		err = session.Table("m_training_tree").Find(&gamedata.TrainingTree)
	})
	utils.CheckErr(err)

	type paramRow struct {
		Id    int32                 `xorm:"'id'"`
		Param TrainingTreeCardParam `xorm:"extends"`
	}
	var allParams []paramRow
	gamedata.MasterdataDb.Do(func(session *xorm.Session) {
		err = session.Table("m_training_tree_card_param").OrderBy("id, training_content_no").Find(&allParams)
	})
	utils.CheckErr(err)
	paramsById := make(map[int32][]TrainingTreeCardParam)
	for _, r := range allParams {
		paramsById[r.Id] = append(paramsById[r.Id], r.Param)
	}

	type storyRow struct {
		CardMId int32                     `xorm:"'card_m_id'"`
		Story   TrainingTreeCardStorySide `xorm:"extends"`
	}
	var allStories []storyRow
	gamedata.MasterdataDb.Do(func(session *xorm.Session) {
		err = session.Table("m_training_tree_card_story_side").Find(&allStories)
	})
	utils.CheckErr(err)
	for _, r := range allStories {
		if tree, ok := gamedata.TrainingTree[r.CardMId]; ok {
			if tree.TrainingTreeCardStorySides == nil {
				tree.TrainingTreeCardStorySides = make(map[int32]int32)
			}
			tree.TrainingTreeCardStorySides[r.Story.TrainingContentType] = r.Story.StorySideMId
		}
	}

	type suitRow struct {
		CardMId int32 `xorm:"'card_m_id'"`
		SuitMId int32 `xorm:"'suit_m_id'"`
	}
	var allSuits []suitRow
	gamedata.MasterdataDb.Do(func(session *xorm.Session) {
		err = session.Table("m_training_tree_card_suit").OrderBy("card_m_id, training_content_no").Cols("card_m_id", "suit_m_id").Find(&allSuits)
	})
	utils.CheckErr(err)
	for _, r := range allSuits {
		if tree, ok := gamedata.TrainingTree[r.CardMId]; ok {
			tree.SuitMIds = append(tree.SuitMIds, r.SuitMId)
		}
	}

	type voiceRow struct {
		CardMId      int32 `xorm:"'card_m_id'"`
		NaviActionId int32 `xorm:"'navi_action_id'"`
	}
	var allVoices []voiceRow
	gamedata.MasterdataDb.Do(func(session *xorm.Session) {
		err = session.Table("m_training_tree_card_voice").OrderBy("card_m_id, training_content_no").Cols("card_m_id", "navi_action_id").Find(&allVoices)
	})
	utils.CheckErr(err)
	for _, r := range allVoices {
		if tree, ok := gamedata.TrainingTree[r.CardMId]; ok {
			tree.NaviActionIds = append(tree.NaviActionIds, r.NaviActionId)
		}
	}

	type rewardRow struct {
		CardMasterId int32                      `xorm:"'card_master_id'"`
		Reward       TrainingTreeProgressReward `xorm:"extends"`
	}
	var allRewards []rewardRow
	gamedata.MasterdataDb.Do(func(session *xorm.Session) {
		err = session.Table("m_training_tree_progress_reward").OrderBy("card_master_id, activate_num").Find(&allRewards)
	})
	utils.CheckErr(err)
	for _, r := range allRewards {
		if tree, ok := gamedata.TrainingTree[r.CardMasterId]; ok {
			tree.TrainingTreeProgressRewards = append(tree.TrainingTreeProgressRewards, r.Reward)
		}
	}

	for _, tree := range gamedata.TrainingTree {
		if params, ok := paramsById[tree.TrainingTreeCardParamMId]; ok {
			tree.TrainingTreeCardParams = params
		}
		tree.populate(gamedata)
	}
}

func init() {
	addLoadFunc(loadTrainingTree)
	addPrequisite(loadTrainingTree, loadTrainingTreeMapping)
}

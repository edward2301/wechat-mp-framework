// Package user 微信用户管理服务
// 本文件提供每日统计更新的共享函数，由 UserService 和 MQService 复用
package user

import (
	"github.com/beego/beego/v2/client/orm"

	"wechat-beego-framework/models"
	"wechat-beego-framework/pkg/log"
	"wechat-beego-framework/services/database"
)

// UpsertDailyStat 更新每日用户统计（插入或更新计数）
// 由 UserService.upsertDailyStat 和 MQService 共享调用，避免代码重复
func UpsertDailyStat(date string, newCount, unsubCount int64) {
	o := database.GetORM()
	if o == nil {
		return
	}

	var stat models.WechatUserStatDaily
	err := o.QueryTable(new(models.WechatUserStatDaily)).Filter("date", date).One(&stat)
	if err == orm.ErrNoRows {
		// 新增
		stat = models.WechatUserStatDaily{
			Date:       date,
			NewCount:   newCount,
			UnsubCount: unsubCount,
		}
		if _, insertErr := o.Insert(&stat); insertErr != nil {
			log.Warn("[STAT] UpsertDailyStat: failed to insert | date=%s error=%v", date, insertErr)
		}
	} else if err == nil {
		// 更新
		updateParams := orm.Params{}
		if newCount > 0 {
			updateParams["new_count"] = orm.ColValue(orm.ColAdd, newCount)
		}
		if unsubCount > 0 {
			updateParams["unsub_count"] = orm.ColValue(orm.ColAdd, unsubCount)
		}
		if len(updateParams) > 0 {
			updateParams["id"] = stat.ID
			if _, updateErr := o.QueryTable(new(models.WechatUserStatDaily)).Filter("id", stat.ID).Update(updateParams); updateErr != nil {
				log.Warn("[STAT] UpsertDailyStat: failed to update | date=%s error=%v", date, updateErr)
			}
		}
	}
}

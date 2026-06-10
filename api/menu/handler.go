// handler.go - 菜单管理控制器
package menu

import (
	"fmt"
	"strings"
	"time"

	"wechat-beego-framework/api/common"
	"wechat-beego-framework/internal/wechat"
	"wechat-beego-framework/internal/wechat/menu"
	"wechat-beego-framework/models"
)

// Handler 菜单管理控制器
type Handler struct {
	common.BaseHandler
}

const (
	MaxFirstLevelMenus    = 3
	MaxSecondLevelMenus   = 5
	MaxFirstLevelNameLen  = 4
	MaxSecondLevelNameLen = 8
)

// NewHandler 创建菜单管理处理器
func NewHandler() *Handler {
	return &Handler{}
}

// GetMenuTree 获取菜单树结构
func (h *Handler) GetMenuTree() {
	svc := menu.GetMenuService()
	tree, err := svc.GetMenuTree()
	if err != nil {
		h.Fail(500, "获取菜单树失败: "+err.Error())
		return
	}

	h.Success(tree)
}

// GetMenuList 获取菜单列表
func (h *Handler) GetMenuList() {
	svc := menu.GetMenuService()
	menus, err := svc.GetMenuList()
	if err != nil {
		h.Fail(500, "获取菜单列表失败: "+err.Error())
		return
	}

	h.Success(menus)
}

// CreateMenu 创建菜单
func (h *Handler) CreateMenu() {
	var req CreateMenuRequest

	if err := h.ParseJSON(&req); err != nil {
		h.Fail(400, "请求参数错误: "+err.Error())
		return
	}

	accountTypeMgr := wechat.GetAccountTypeManager()
	if !accountTypeMgr.FilterMenuTypes(req.MenuType) {
		h.Fail(400, "当前账号类型不支持此菜单类型，仅服务号支持高级菜单类型")
		return
	}

	svc := menu.GetMenuService()

	if req.ParentID > 0 {
		if err := h.validateSubMenuCreation(svc, req); err != nil {
			h.Fail(400, err.Error())
			return
		}
	}

	if req.ParentID == 0 {
		if err := h.validateFirstLevelCreation(svc, req); err != nil {
			h.Fail(400, err.Error())
			return
		}
	}

	// 自动分配排序号：如果未指定，设为同级最大 + 1
	if req.SortOrder <= 0 {
		maxOrder := h.getMaxSortOrder(svc, req.ParentID)
		req.SortOrder = maxOrder + 1
	} else {
		// 校验同级排序号不重复
		if err := h.checkSortOrderDuplicate(svc, req.ParentID, req.SortOrder, 0); err != nil {
			h.Fail(400, err.Error())
			return
		}
	}

	if req.Status == 0 {
		req.Status = 1
	}

	menuData := &models.WechatMenu{
		MenuName:  req.MenuName,
		MenuType:  req.MenuType,
		MenuKey:   req.MenuKey,
		MenuURL:   req.MenuURL,
		AppID:     req.AppID,
		PagePath:  req.PagePath,
		MediaID:   req.MediaID,
		ParentID:  req.ParentID,
		SortOrder: req.SortOrder,
		Status:    req.Status,
	}

	id, err := svc.CreateLocalMenu(menuData)
	if err != nil {
		h.Fail(500, "创建菜单失败: "+err.Error())
		return
	}

	// 自动发布到微信
	if _, pubErr := svc.PublishMenu(nil); pubErr != nil {
		h.Success(CreateMenuResponse{ID: id, Warn: "菜单已创建但发布到微信失败"})
		return
	}

	h.Success(CreateMenuResponse{ID: id})
}

// GetMenu 获取单个菜单
func (h *Handler) GetMenu() {
	id, _ := h.GetInt(":id")

	svc := menu.GetMenuService()
	menuData, err := svc.GetMenuByID(int64(id))
	if err != nil {
		h.Fail(404, "菜单不存在")
		return
	}

	h.Success(menuData)
}

// UpdateMenu 更新菜单
func (h *Handler) UpdateMenu() {
	id, _ := h.GetInt(":id")

	var req UpdateMenuRequest

	if err := h.ParseJSON(&req); err != nil {
		h.Fail(400, "请求参数错误: "+err.Error())
		return
	}

	svc := menu.GetMenuService()
	existing, err := svc.GetMenuByID(int64(id))
	if err != nil {
		h.Fail(404, "菜单不存在")
		return
	}

	if existing.ParentID == 0 && req.MenuType != "" && !req.ClearType {
		subCount, _ := svc.GetSubMenuCount(int64(id))
		if subCount > 0 {
			h.Fail(400, fmt.Sprintf("菜单已有%d个子菜单，无法设置具体类型", subCount))
			return
		}
	}

	if req.MenuName != "" {
		existing.MenuName = req.MenuName
	}
	if req.ClearType {
		existing.MenuType = ""
		existing.MenuKey = ""
		existing.MenuURL = ""
		existing.AppID = ""
		existing.PagePath = ""
		existing.MediaID = ""
	} else {
		if req.MenuType != "" {
			existing.MenuType = req.MenuType
		}
		if req.MenuKey != "" {
			existing.MenuKey = strings.TrimSpace(req.MenuKey)
		}
		if req.MenuURL != "" {
			existing.MenuURL = strings.TrimSpace(req.MenuURL)
		}
		if req.AppID != "" {
			existing.AppID = strings.TrimSpace(req.AppID)
		}
		if req.PagePath != "" {
			existing.PagePath = strings.TrimSpace(req.PagePath)
		}
		if req.MediaID != "" {
			existing.MediaID = strings.TrimSpace(req.MediaID)
		}
	}
	if req.SortOrder >= 0 {
		// 校验同级排序号不重复（排除自身）
		if err := h.checkSortOrderDuplicate(svc, existing.ParentID, req.SortOrder, int64(id)); err != nil {
			h.Fail(400, err.Error())
			return
		}
		existing.SortOrder = req.SortOrder
	}
	existing.Status = req.Status
	existing.UpdatedAt = time.Now()

	if err := svc.UpdateMenu(existing); err != nil {
		h.Fail(500, "更新菜单失败: "+err.Error())
		return
	}

	// 自动发布到微信
	if _, pubErr := svc.PublishMenu(nil); pubErr != nil {
		h.SuccessMsg("菜单已更新但发布到微信失败")
		return
	}

	h.Success(existing)
}

// DeleteMenu 删除菜单
func (h *Handler) DeleteMenu() {
	id, _ := h.GetInt(":id")

	svc := menu.GetMenuService()

	if err := svc.DeleteMenu(int64(id)); err != nil {
		h.Fail(400, err.Error())
		return
	}

	// 自动同步到微信（发布剩余菜单或清空）
	if _, pubErr := svc.PublishMenu(nil); pubErr != nil {
		h.SuccessMsg("菜单已删除")
		return
	}

	h.SuccessMsg("菜单已删除")
}

// DeleteAllMenus 删除所有菜单
func (h *Handler) DeleteAllMenus() {
	svc := menu.GetMenuService()

	if err := svc.DeleteAllMenus(); err != nil {
		h.Fail(500, "清空菜单失败: "+err.Error())
		return
	}

	// 自动同步清空微信菜单
	if _, pubErr := svc.PublishMenu(nil); pubErr != nil {
		h.SuccessMsg("本地菜单已清空但发布到微信失败")
		return
	}

	h.SuccessMsg("所有菜单已清空")
}

// PublishMenu 发布菜单
func (h *Handler) PublishMenu() {
	var req PublishMenuRequest
	// 空 body 是合法的（表示发布全部），仅在有 body 内容时校验 JSON
	if len(h.Ctx.Input.RequestBody) > 0 {
		if err := h.ParseJSON(&req); err != nil {
			h.Fail(400, "请求参数错误: "+err.Error())
			return
		}
	}

	svc := menu.GetMenuService()
	success, err := svc.PublishMenu(req.MenuIDs)
	if h.HandleError(err, "发布菜单") {
		return
	}

	if success {
		h.SuccessMsg("菜单发布成功")
	} else {
		h.Fail(500, "菜单发布失败")
	}
}

// UpdateMenuType 修改菜单类型
func (h *Handler) UpdateMenuType() {
	id, _ := h.GetInt(":id")

	var req UpdateMenuTypeRequest

	if err := h.ParseJSON(&req); err != nil {
		h.Fail(400, "请求参数错误: "+err.Error())
		return
	}

	svc := menu.GetMenuService()
	accountTypeMgr := wechat.GetAccountTypeManager()

	existing, err := svc.GetMenuByID(int64(id))
	if err != nil {
		h.Fail(404, "菜单不存在")
		return
	}

	if existing.ParentID != 0 {
		h.Fail(400, "二级菜单不允许修改类型")
		return
	}

	if existing.MenuType == "" && req.MenuType == "" {
		h.Success(UpdateMenuTypeResponse{
			Message:  "菜单类型已经是空，无需修改",
			MenuID:   id,
			MenuType: "",
		})
		return
	}

	if existing.MenuType == req.MenuType {
		h.Success(UpdateMenuTypeResponse{
			Message:  "菜单类型未变化",
			MenuID:   id,
			MenuType: existing.MenuType,
		})
		return
	}

	if req.MenuType != "" {
		if !accountTypeMgr.FilterMenuTypes(req.MenuType) {
			h.Fail(400, fmt.Sprintf("不支持的菜单类型: %s", req.MenuType))
			return
		}
	}

	if req.MenuType != "" {
		subCount, _ := svc.GetSubMenuCount(int64(id))
		if subCount > 0 {
			h.Fail(400, fmt.Sprintf("菜单已有%d个子菜单，无法设置具体类型", subCount))
			return
		}
	}

	oldMenuType := existing.MenuType

	if req.MenuType == "" {
		existing.MenuType = ""
		existing.MenuKey = ""
		existing.MenuURL = ""
		existing.AppID = ""
		existing.PagePath = ""
		existing.MediaID = ""
	} else {
		existing.MenuType = req.MenuType
		existing.MenuKey = ""
		existing.MenuURL = ""
		existing.AppID = ""
		existing.PagePath = ""
		existing.MediaID = ""
	}

	existing.UpdatedAt = time.Now()

	if err := svc.UpdateMenu(existing); err != nil {
		h.Fail(500, "更新菜单类型失败: "+err.Error())
		return
	}

	// 自动发布到微信
	if _, pubErr := svc.PublishMenu(nil); pubErr != nil {
		h.Success(UpdateMenuTypeSuccessResponse{
			Message:     "菜单类型已修改但发布到微信失败",
			MenuID:      id,
			MenuName:    existing.MenuName,
			OldMenuType: oldMenuType,
			NewMenuType: req.MenuType,
		})
		return
	}

	h.Success(UpdateMenuTypeSuccessResponse{
		Message:     "菜单类型修改成功",
		MenuID:      id,
		MenuName:    existing.MenuName,
		OldMenuType: oldMenuType,
		NewMenuType: req.MenuType,
	})
}

// GetWechatMenu 获取微信服务器菜单
func (h *Handler) GetWechatMenu() {
	svc := menu.GetMenuService()
	menuData, err := svc.GetWechatMenu()
	if h.HandleError(err, "获取微信菜单") {
		return
	}

	h.Success(menuData)
}

// GetMenuTypes 获取菜单类型
func (h *Handler) GetMenuTypes() {
	accountTypeMgr := wechat.GetAccountTypeManager()
	isAdvanced := accountTypeMgr.IsAdvancedMenuEnabled()
	accountType := accountTypeMgr.GetAccountType()

	var types []map[string]string
	if isAdvanced {
		types = []map[string]string{
			{"type": "click", "name": "点击事件", "key": "menu_key"},
			{"type": "view", "name": "跳转网页", "key": "menu_url"},
			{"type": "miniprogram", "name": "小程序", "key": "menu_url,appid,pagepath"},
			{"type": "media_id", "name": "素材", "key": "media_id"},
			{"type": "view_limited", "name": "图文消息", "key": "media_id"},
			{"type": "scancode_push", "name": "扫码推事件", "key": "menu_key"},
			{"type": "scancode_waitmsg", "name": "扫码推事件且弹出消息", "key": "menu_key"},
			{"type": "pic_sysphoto", "name": "弹出系统拍照", "key": "menu_key"},
			{"type": "pic_photo_or_album", "name": "弹出拍照或相册", "key": "menu_key"},
			{"type": "pic_weixin", "name": "微信相册", "key": "menu_key"},
			{"type": "location_select", "name": "地理位置选择", "key": "menu_key"},
		}
	} else {
		types = []map[string]string{
			{"type": "click", "name": "点击事件", "key": "menu_key"},
			{"type": "view", "name": "跳转网页", "key": "menu_url"},
		}
	}

	h.Success(MenuTypesResponse{
		AccountType: string(accountType),
		IsAdvanced:  isAdvanced,
		MenuTypes:   types,
	})
}

// BatchCreateMenu 批量创建菜单
func (h *Handler) BatchCreateMenu() {
	var req BatchCreateMenuRequest

	if err := h.ParseJSON(&req); err != nil {
		h.Fail(400, "请求参数错误: "+err.Error())
		return
	}

	if len(req.Buttons) == 0 {
		h.Fail(400, "菜单列表不能为空")
		return
	}

	svc := menu.GetMenuService()
	accountTypeMgr := wechat.GetAccountTypeManager()

	firstLevelButtons, secondLevelByParent := h.classifyMenuButtons(req.Buttons)

	if err := h.validateFirstLevelCount(len(firstLevelButtons), svc); err != nil {
		h.Fail(400, err.Error())
		return
	}

	if err := h.validateSecondLevelMenus(svc, firstLevelButtons, secondLevelByParent, accountTypeMgr); err != nil {
		h.Fail(400, err.Error())
		return
	}

	ids, err := h.executeBatchCreate(svc, firstLevelButtons, secondLevelByParent)
	if err != nil {
		h.Fail(500, err.Error())
		return
	}

	// 自动发布到微信
	if _, pubErr := svc.PublishMenu(nil); pubErr != nil {
		h.Success(BatchCreateMenuResponse{IDs: ids, Warn: "菜单已创建但发布到微信失败"})
		return
	}

	h.Success(BatchCreateMenuResponse{IDs: ids})
}

func (h *Handler) classifyMenuButtons(buttons []BatchMenuButton) ([]struct {
	index int
	btn   *BatchMenuButton
}, map[int64][]struct {
	index int
	btn   *BatchMenuButton
}) {
	var firstLevelButtons []struct {
		index int
		btn   *BatchMenuButton
	}
	secondLevelByParent := make(map[int64][]struct {
		index int
		btn   *BatchMenuButton
	})

	for i := range buttons {
		btn := &buttons[i]
		if btn.ParentID == 0 {
			firstLevelButtons = append(firstLevelButtons, struct {
				index int
				btn   *BatchMenuButton
			}{index: i, btn: btn})
		} else {
			secondLevelByParent[btn.ParentID] = append(secondLevelByParent[btn.ParentID], struct {
				index int
				btn   *BatchMenuButton
			}{index: i, btn: btn})
		}
	}

	return firstLevelButtons, secondLevelByParent
}

func (h *Handler) validateFirstLevelCount(newCount int, svc *menu.MenuService) error {
	if newCount > MaxFirstLevelMenus {
		return fmt.Errorf("一级菜单数量超出限制：本次提交%d个，微信限制最多%d个", newCount, MaxFirstLevelMenus)
	}

	existingFirstCount, _ := svc.GetFirstLevelMenuCount()
	totalFirstCount := newCount + existingFirstCount
	if totalFirstCount > MaxFirstLevelMenus {
		return fmt.Errorf("一级菜单数量将超出限制：本次新增%d个 + 已有%d个 = %d个",
			newCount, existingFirstCount, totalFirstCount)
	}
	return nil
}

func (h *Handler) validateSecondLevelMenus(svc *menu.MenuService,
	firstLevelButtons []struct {
		index int
		btn   *BatchMenuButton
	}, secondLevelByParent map[int64][]struct {
		index int
		btn   *BatchMenuButton
	}, accountTypeMgr *wechat.AccountTypeManager) error {

	for parentID, subMenus := range secondLevelByParent {
		existingSubCount, _ := svc.GetSubMenuCount(parentID)
		newSubCount := len(subMenus)
		if existingSubCount+newSubCount > MaxSecondLevelMenus {
			return fmt.Errorf("子菜单数量将超出限制：本次新增%d个 + 已有%d个 = %d个",
				newSubCount, existingSubCount, existingSubCount+newSubCount)
		}
	}

	for i, fl := range firstLevelButtons {
		btn := fl.btn

		nameLen := len([]rune(btn.MenuName))
		if nameLen > MaxFirstLevelNameLen {
			return fmt.Errorf("第%d个一级菜单名称过长：%s（%d字符），限制%d个汉字",
				fl.index+1, btn.MenuName, nameLen, MaxFirstLevelNameLen)
		}
		if nameLen == 0 {
			return fmt.Errorf("第%d个一级菜单名称不能为空", fl.index+1)
		}

		if !accountTypeMgr.FilterMenuTypes(btn.MenuType) {
			return fmt.Errorf("第%d个一级菜单的菜单类型不支持", fl.index+1)
		}

		for j := i + 1; j < len(firstLevelButtons); j++ {
			if btn.MenuName == firstLevelButtons[j].btn.MenuName {
				return fmt.Errorf("一级菜单名称重复: %s (第%d个与第%d个)", btn.MenuName, i+1, j+1)
			}
		}
	}

	for _, subMenus := range secondLevelByParent {
		for _, sl := range subMenus {
			btn := sl.btn

			nameLen := len([]rune(btn.MenuName))
			if nameLen > MaxSecondLevelNameLen {
				return fmt.Errorf("子菜单名称过长：%s（%d字符），限制%d个汉字",
					btn.MenuName, nameLen, MaxSecondLevelNameLen)
			}
			if nameLen == 0 {
				return fmt.Errorf("子菜单名称不能为空")
			}

			if !accountTypeMgr.FilterMenuTypes(btn.MenuType) {
				return fmt.Errorf("第%d个子菜单的菜单类型不支持", sl.index+1)
			}

			if btn.MenuType == "view" && btn.MenuURL == "" {
				return fmt.Errorf("第%d个子菜单类型为view，但未提供menu_url", sl.index+1)
			}
		}
	}

	return nil
}

func (h *Handler) executeBatchCreate(svc *menu.MenuService,
	firstLevelButtons []struct {
		index int
		btn   *BatchMenuButton
	}, secondLevelByParent map[int64][]struct {
		index int
		btn   *BatchMenuButton
	}) ([]int64, error) {

	var ids []int64
	createdFirstLevelIDs := make(map[int]int64)

	for _, fl := range firstLevelButtons {
		btn := fl.btn

		sortOrder := btn.SortOrder
		if sortOrder == 0 {
			sortOrder = fl.index + 1
		}
		status := btn.Status
		if status == 0 {
			status = 1
		}

		menuData := &models.WechatMenu{
			MenuName:  btn.MenuName,
			MenuType:  btn.MenuType,
			MenuKey:   btn.MenuKey,
			MenuURL:   btn.MenuURL,
			AppID:     btn.AppID,
			PagePath:  btn.PagePath,
			ParentID:  0,
			SortOrder: sortOrder,
			Status:    status,
		}

		id, err := svc.CreateLocalMenu(menuData)
		if err != nil {
			return nil, fmt.Errorf("创建一级菜单「%s」失败: %s", btn.MenuName, err.Error())
		}

		ids = append(ids, id)
		createdFirstLevelIDs[fl.index] = id
	}

	for parentID, subMenus := range secondLevelByParent {
		var actualParentID int64

		if parentID >= 1000000 {
			batchIdx := int(parentID) - 1000000
			actualParentID = createdFirstLevelIDs[batchIdx]
		} else {
			actualParentID = parentID
		}

		for _, sl := range subMenus {
			btn := sl.btn

			sortOrder := btn.SortOrder
			if sortOrder == 0 {
				sortOrder = 1
			}
			status := btn.Status
			if status == 0 {
				status = 1
			}

			menuData := &models.WechatMenu{
				MenuName:  btn.MenuName,
				MenuType:  btn.MenuType,
				MenuKey:   btn.MenuKey,
				MenuURL:   btn.MenuURL,
				AppID:     btn.AppID,
				PagePath:  btn.PagePath,
				ParentID:  actualParentID,
				SortOrder: sortOrder,
				Status:    status,
			}

			id, err := svc.CreateLocalMenu(menuData)
			if err != nil {
				return nil, fmt.Errorf("创建子菜单「%s」失败: %s", btn.MenuName, err.Error())
			}

			ids = append(ids, id)
		}
	}

	return ids, nil
}

// buildPersonalizedMenuButtons 将 DTO 按钮转换为服务层按钮
// 支持递归构建子菜单
func buildPersonalizedMenuButtons(buttons []PersonalizedMenuButton) []menu.MenuButtonItem {
	result := make([]menu.MenuButtonItem, 0, len(buttons))
	for _, b := range buttons {
		item := menu.MenuButtonItem{
			Name:     b.Name,
			Type:     b.Type,
			Key:      b.Key,
			URL:      b.URL,
			AppID:    b.AppID,
			PagePath: b.PagePath,
			MediaID:  b.MediaID,
		}
		if len(b.SubButton) > 0 {
			sub := buildPersonalizedMenuButtons(b.SubButton)
			item.SubButton = &sub
		}
		result = append(result, item)
	}
	return result
}

func (h *Handler) validateSubMenuCreation(svc *menu.MenuService, req CreateMenuRequest) error {
	// 1. 名称长度校验
	nameLen := len([]rune(req.MenuName))
	if nameLen > MaxSecondLevelNameLen {
		return fmt.Errorf("子菜单名称过长：%s（%d字符），限制%d个汉字",
			req.MenuName, nameLen, MaxSecondLevelNameLen)
	}
	if nameLen == 0 {
		return fmt.Errorf("菜单名称不能为空")
	}

	// 2. 父菜单校验
	parentMenu, err := svc.GetMenuByID(req.ParentID)
	if err != nil {
		return fmt.Errorf("父菜单不存在")
	}

	if parentMenu.ParentID != 0 {
		return fmt.Errorf("不能给二级菜单添加子菜单，最多支持二级菜单")
	}

	if parentMenu.MenuType != "" {
		return fmt.Errorf("菜单「%s」已设置为类型「%s」，无法添加子菜单", parentMenu.MenuName, parentMenu.MenuType)
	}

	subCount, err := svc.GetSubMenuCount(req.ParentID)
	if err == nil && subCount >= 5 {
		return fmt.Errorf("该一级菜单已有5个子菜单，达到上限")
	}

	return nil
}

func (h *Handler) validateFirstLevelCreation(svc *menu.MenuService, req CreateMenuRequest) error {
	// 1. 名称长度校验
	nameLen := len([]rune(req.MenuName))
	if nameLen > MaxFirstLevelNameLen {
		return fmt.Errorf("一级菜单名称过长：%s（%d字符），限制%d个汉字",
			req.MenuName, nameLen, MaxFirstLevelNameLen)
	}
	if nameLen == 0 {
		return fmt.Errorf("菜单名称不能为空")
	}

	// 2. 重名校验（包含禁用菜单，防止启用后重名）
	existingMenus, err := svc.GetMenuList()
	if err == nil {
		for _, m := range existingMenus {
			if m.MenuName == req.MenuName && m.ParentID == 0 {
				return fmt.Errorf("一级菜单「%s」已存在 (id=%d)", req.MenuName, m.ID)
			}
		}
	}

	// 3. 数量上限校验：使用 GetFirstLevelMenuCount 统计所有菜单（含禁用），
	//    因为禁用的菜单仍占用微信一级菜单 3 个的位置上限
	firstLevelCount, _ := svc.GetFirstLevelMenuCount()
	if firstLevelCount >= 3 {
		return fmt.Errorf("一级菜单已达上限（3个）")
	}

	return nil
}

// ============================================================
// 个性化菜单 Handler
// ============================================================

// CreatePersonalizedMenu 创建个性化菜单
// POST /wechat/menu/personalized
func (h *Handler) CreatePersonalizedMenu() {
	var req CreatePersonalizedMenuRequest
	if err := h.ParseJSON(&req); err != nil {
		h.Fail(400, "请求参数错误: "+err.Error())
		return
	}

	if len(req.Buttons) == 0 {
		h.Fail(400, "菜单按钮不能为空")
		return
	}

	if req.TagID == "" && req.Sex == "" && req.Country == "" && req.Province == "" && req.City == "" && req.Platform == "" && req.Language == "" {
		h.Fail(400, "至少需要设置一个匹配条件（如 tag_id）")
		return
	}

	if len(req.Buttons) > 3 {
		h.Fail(400, "一级菜单数量超出限制，最多3个")
		return
	}

	svc := menu.GetMenuService()
	matchRule := &menu.MatchRule{
		TagID:              req.TagID,
		Sex:                req.Sex,
		Country:            req.Country,
		Province:           req.Province,
		City:               req.City,
		ClientPlatformType: req.Platform,
		Language:           req.Language,
	}

	buttons := buildPersonalizedMenuButtons(req.Buttons)
	menuid, err := svc.CreatePersonalizedMenu(buttons, matchRule)
	if h.HandleError(err, "创建个性化菜单") {
		return
	}

	h.Success(CreatePersonalizedMenuResponse{MenuID: menuid})
}

// TryMatchPersonalizedMenu 尝试匹配用户的个性化菜单
// POST /wechat/menu/personalized/match
func (h *Handler) TryMatchPersonalizedMenu() {
	var req TryMatchPersonalizedMenuRequest
	if err := h.ParseJSON(&req); err != nil {
		h.Fail(400, "请求参数错误: "+err.Error())
		return
	}

	svc := menu.GetMenuService()
	menuData, err := svc.TryMatchPersonalizedMenu(req.OpenID)
	if h.HandleError(err, "匹配个性化菜单") {
		return
	}

	h.Success(menuData)
}

// DeletePersonalizedMenu 删除个性化菜单
// DELETE /wechat/menu/personalized/:id
func (h *Handler) DeletePersonalizedMenu() {
	menuid, _ := h.GetInt64(":id")

	svc := menu.GetMenuService()
	if h.HandleError(svc.DeletePersonalizedMenu(menuid), "删除个性化菜单") {
		return
	}

	h.SuccessMsg("个性化菜单已删除")
}

// checkSortOrderDuplicate 检查同级菜单中排序号是否重复
// excludeID 为排除的菜单 ID（更新时排除自身），0 表示不排除
func (h *Handler) checkSortOrderDuplicate(svc *menu.MenuService, parentID int64, sortOrder int, excludeID int64) error {
	allMenus, err := svc.GetMenuList()
	if err != nil {
		return nil // 读取失败时不阻塞，由后续流程报错
	}
	for _, m := range allMenus {
		if m.ParentID == parentID && m.SortOrder == sortOrder && m.ID != excludeID {
			return fmt.Errorf("同级菜单中排序号 %d 已被「%s」使用，请更换其他值", sortOrder, m.MenuName)
		}
	}
	return nil
}

// getMaxSortOrder 获取同级菜单中的最大排序号
func (h *Handler) getMaxSortOrder(svc *menu.MenuService, parentID int64) int {
	allMenus, err := svc.GetMenuList()
	if err != nil {
		return 0
	}
	maxOrder := 0
	for _, m := range allMenus {
		if m.ParentID == parentID && m.SortOrder > maxOrder {
			maxOrder = m.SortOrder
		}
	}
	return maxOrder
}

// Package store 微信门店小程序服务
package store

import (
	"encoding/json"
	"fmt"

	"wechat-beego-framework/services/wechat_core"
)

type StoreService struct{}

var storeService *StoreService

func GetStoreService() *StoreService {
	if storeService == nil {
		storeService = &StoreService{}
	}
	return storeService
}

// GetMerchantCategory 拉取门店小程序类目
// https://developers.weixin.qq.com/doc/offiaccount/Store/Store_mini_program.html
func (s *StoreService) GetMerchantCategory() (map[string]any, error) {
	return s.getStore("https://api.weixin.qq.com/wxa/get_merchant_category")
}

// ApplyMerchant 创建门店小程序
func (s *StoreService) ApplyMerchant(params map[string]any) (map[string]any, error) {
	return s.postStore("https://api.weixin.qq.com/wxa/apply_merchant", params)
}

// GetMerchantAuditInfo 获取门店小程序审核结果
func (s *StoreService) GetMerchantAuditInfo() (map[string]any, error) {
	return s.getStore("https://api.weixin.qq.com/wxa/get_merchant_audit_info")
}

// ModifyMerchant 修改门店小程序信息
func (s *StoreService) ModifyMerchant(params map[string]any) (map[string]any, error) {
	return s.postStore("https://api.weixin.qq.com/wxa/modify_merchant", params)
}

// GetDistrict 获取省市区信息
func (s *StoreService) GetDistrict() (map[string]any, error) {
	return s.getStore("https://api.weixin.qq.com/wxa/get_district")
}

// SearchMapPOI 搜索门店地图信息
func (s *StoreService) SearchMapPOI(params map[string]any) (map[string]any, error) {
	return s.postStore("https://api.weixin.qq.com/wxa/search_map_poi", params)
}

// AddStore 新增门店
func (s *StoreService) AddStore(params map[string]any) (map[string]any, error) {
	return s.postStore("https://api.weixin.qq.com/wxa/add_store", params)
}

// GetStoreInfo 获取门店详情
func (s *StoreService) GetStoreInfo(poiID string) (map[string]any, error) {
	body := map[string]string{"poi_id": poiID}
	jsonData, _ := json.Marshal(body)
	return s.postStoreRaw("https://api.weixin.qq.com/wxa/get_store_info", jsonData)
}

// GetStoreList 获取门店列表
func (s *StoreService) GetStoreList(offset, limit int) (map[string]any, error) {
	body := map[string]int{"offset": offset, "limit": limit}
	jsonData, _ := json.Marshal(body)
	return s.postStoreRaw("https://api.weixin.qq.com/wxa/get_store_list", jsonData)
}

// DelStore 删除门店
func (s *StoreService) DelStore(poiID string) (map[string]any, error) {
	body := map[string]string{"poi_id": poiID}
	jsonData, _ := json.Marshal(body)
	return s.postStoreRaw("https://api.weixin.qq.com/wxa/del_store", jsonData)
}

// UpdateStore 更新门店信息
func (s *StoreService) UpdateStore(params map[string]any) (map[string]any, error) {
	return s.postStore("https://api.weixin.qq.com/wxa/update_store", params)
}

// CreateMapPOI 在地图中创建门店
func (s *StoreService) CreateMapPOI(params map[string]any) (map[string]any, error) {
	return s.postStore("https://api.weixin.qq.com/wxa/create_map_poi", params)
}

func (s *StoreService) getStore(url string) (map[string]any, error) {
	client := wechat_core.GetWechatAPIClient()
	resp, err := client.WechatHTTPGet(url)
	if err != nil {
		return nil, fmt.Errorf("门店接口请求失败: %w", err)
	}
	var result map[string]any
	json.Unmarshal(resp, &result)
	return result, nil
}

func (s *StoreService) postStore(url string, params map[string]any) (map[string]any, error) {
	client := wechat_core.GetWechatAPIClient()
	jsonData, _ := json.Marshal(params)
	resp, err := client.WechatHTTPPost(url, jsonData)
	if err != nil {
		return nil, fmt.Errorf("门店接口请求失败: %w", err)
	}
	var result map[string]any
	json.Unmarshal(resp, &result)
	return result, nil
}

func (s *StoreService) postStoreRaw(url string, jsonData []byte) (map[string]any, error) {
	client := wechat_core.GetWechatAPIClient()
	resp, err := client.WechatHTTPPost(url, jsonData)
	if err != nil {
		return nil, fmt.Errorf("门店接口请求失败: %w", err)
	}
	var result map[string]any
	json.Unmarshal(resp, &result)
	return result, nil
}

package image

// AICropRequest AI 裁剪请求
type AICropRequest struct {
	ImgURL string   `json:"img_url" valid:"Required"`
	Ratios []string `json:"ratios"`
}

// QRCodeRequest 图像二维码识别请求
type QRCodeRequest struct {
	ImgURL string `json:"img_url" valid:"Required"` // 待识别图片 URL
}

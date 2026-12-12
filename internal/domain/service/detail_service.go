package service

import "strings"

type DetailService struct{}

func NewDetailService() *DetailService {
	return &DetailService{}
}

func detectExchange(code string) string {
	if len(code) < 1 {
		return "SH"
	}
	// 带后缀格式：600519.SH
	if len(code) >= 3 {
		suffix := code[len(code)-3:]
		if suffix == ".SH" || suffix == ".SZ" || suffix == ".BJ" {
			return suffix[1:]
		}
	}
	// 纯数字格式
	first := code[0]
	switch {
	case first == '6':
		return "SH"
	case first == '0' || first == '3':
		return "SZ"
	case first == '8' || first == '4':
		return "BJ"
	default:
		return "SH"
	}
}

func cleanCode(code string) string {
	if len(code) >= 3 {
		suffix := code[len(code)-3:]
		if suffix == ".SH" || suffix == ".SZ" || suffix == ".BJ" {
			return code[:len(code)-3]
		}
	}
	return code
}

func (s *DetailService) GetIframeURL(stockCode, platform string) string {
	c := cleanCode(stockCode)
	ex := detectExchange(stockCode)

	urls := map[string]string{
		"tonghuashun": "https://stockpage.10jqka.com.cn/" + c + "/",
		"eastmoney":   "https://quote.eastmoney.com/" + strings.ToLower(ex) + c + ".html",
		"xueqiu":      "https://xueqiu.com/S/" + ex + c,
	}
	if url, ok := urls[platform]; ok {
		return url
	}
	return urls["tonghuashun"]
}

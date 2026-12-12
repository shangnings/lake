package service

// deriveFullCode 根据股票代码推算完整的交易所后缀代码
func deriveFullCode(code string) string {
	if len(code) >= 3 {
		suffix := code[len(code)-3:]
		if suffix == ".SH" || suffix == ".SZ" || suffix == ".BJ" {
			return code
		}
	}
	if len(code) == 0 {
		return ""
	}
	first := code[0]
	switch {
	case first == '6':
		return code + ".SH"
	case first == '0' || first == '3':
		return code + ".SZ"
	case first == '8' || first == '4':
		return code + ".BJ"
	default:
		return code + ".SH"
	}
}

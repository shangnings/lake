package strategy

// DefaultFormula 返回策略对应的同花顺条件选股参考公式。
// 公式用于展示、复制和人工复核，Lake 的实际选股仍由 Go 策略执行。
func DefaultFormula(code string) string {
	switch code {
	case "momentum":
		return momentumFormula
	case "breakout":
		return breakoutFormula
	case "reversal":
		return reversalFormula
	case "shadow_line":
		return shadowLineFormula
	case "golden_needle":
		return goldenNeedleFormula
	case "macd_divergence":
		return macdDivergenceFormula
	case "simple_volume_spike":
		return volumeSpikeFormula
	default:
		return ""
	}
}

const momentumFormula = `{趋势策略：至少连续3日收盘上涨，20日线向上且当日量能高于5日均量}
MA20:=MA(C,20);
XG: COUNT(C>REF(C,1),3)=3
    AND MA20>REF(MA20,5)
    AND V>MA(V,5);
`

const breakoutFormula = `{突破策略：收盘突破20日线2%以上，突破前连续3日位于20日线下，当日放量}
MA20:=MA(C,20);
XG: C>MA20*1.02
    AND REF(C,1)<REF(MA20,1)
    AND REF(C,2)<REF(MA20,2)
    AND REF(C,3)<REF(MA20,3)
    AND V>1.2*MA(V,5);
`

const reversalFormula = `{反转策略：14日RSI低于30，连续3日下跌后当日收阳}
LC:=REF(C,1);
RSI14:=IF(SMA(ABS(C-LC),14,1)>0,
          SMA(MAX(C-LC,0),14,1)/SMA(ABS(C-LC),14,1)*100,
          50);
XG: RSI14<30
    AND COUNT(C<REF(C,1),3)=3
    AND C>O;
`

const shadowLineFormula = `{长下影线：当前K线下影线占比>=50%，上影线<=30%，实体<=50%}
RANGE:=H-L;
XG: H>L
    AND (MIN(O,C)-L)/RANGE>=0.5
    AND (H-MAX(O,C))/RANGE<=0.3
    AND ABS(C-O)/RANGE<=0.5;
`

const goldenNeedleFormula = `{金针探底：下影线至少为实体0.8倍，实体<=K线20%，创9日新低且放量}
BODY:=ABS(C-O);
RANGE:=H-L;
SHADOW_RATIO:=IF(BODY>0,(MIN(O,C)-L)/BODY,0);
XG: BODY>0 AND RANGE>0
    AND SHADOW_RATIO>=0.8
    AND BODY/RANGE<=0.2
    AND L<=LLV(REF(L,1),9)
    AND V>=1.5*MA(REF(V,1),5);
`

const macdDivergenceFormula = `{MACD底背离：价格低于10日前低点，DIF高于10日前且仍为负值}
DIF:=EMA(C,12)-EMA(C,26);
DEA:=EMA(DIF,9);
XG: ABS(REF(DIF,10))>0
    AND L<REF(L,10)
    AND DIF>REF(DIF,10)
    AND DIF<0
    AND (DIF-REF(DIF,10))/ABS(REF(DIF,10))>=0.01;
`

const volumeSpikeFormula = `{放量检测：当日成交量相对前一日放大，满足实体占比与量比阈值组合}
RANGE:=H-L;
BODY_RATIO:=IF(RANGE>0,ABS(C-O)/RANGE,0);
XG: REF(V,1)>0
    AND BODY_RATIO>0
    AND V/REF(V,1)>=BODY_RATIO*1.2;
`

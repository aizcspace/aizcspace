// Package market provides technical analysis indicators
package market

import (
	"math"
)

// Indicator calculates technical indicators from price data
type Indicator struct{}

// NewIndicator creates a new technical indicator calculator
func NewIndicator() *Indicator {
	return &Indicator{}
}

// CalculateRSI calculates Relative Strength Index
func (i *Indicator) CalculateRSI(prices []float64, period int) float64 {
	if len(prices) < period+1 {
		return 50.0 // Default neutral value
	}

	gains := 0.0
	losses := 0.0

	// Calculate initial average gain and loss
	for i := 1; i <= period; i++ {
		change := prices[len(prices)-i] - prices[len(prices)-i-1]
		if change > 0 {
			gains += change
		} else {
			losses += -change
		}
	}

	avgGain := gains / float64(period)
	avgLoss := losses / float64(period)

	// Calculate RSI
	if avgLoss == 0 {
		return 100.0
	}

	rs := avgGain / avgLoss
	rsi := 100.0 - (100.0 / (1.0 + rs))

	return rsi
}

// CalculateSMA calculates Simple Moving Average
func (i *Indicator) CalculateSMA(prices []float64, period int) float64 {
	if len(prices) < period {
		return prices[len(prices)-1]
	}

	sum := 0.0
	for j := 0; j < period; j++ {
		sum += prices[len(prices)-1-j]
	}

	return sum / float64(period)
}

// CalculateEMA calculates Exponential Moving Average
func (i *Indicator) CalculateEMA(prices []float64, period int) float64 {
	if len(prices) < period {
		return prices[len(prices)-1]
	}

	multiplier := 2.0 / (float64(period) + 1.0)
	ema := i.CalculateSMA(prices[:period], period)

	for j := period; j < len(prices); j++ {
		ema = (prices[j]-ema)*multiplier + ema
	}

	return ema
}

// CalculateMACD calculates MACD indicator
func (i *Indicator) CalculateMACD(prices []float64) (macd, signal, histogram float64) {
	if len(prices) < 26 {
		return 0, 0, 0
	}

	// Calculate EMAs
	ema12 := i.calculateEMAForSlice(prices, 12)
	ema26 := i.calculateEMAForSlice(prices, 26)

	// MACD line
	macd = ema12 - ema26

	// Signal line (9-period EMA of MACD)
	macdLine := make([]float64, len(prices)-26+1)
	for idx := 26 - 1; idx < len(prices); idx++ {
		slice := prices[:idx+1]
		ema12Val := i.calculateEMAForSlice(slice, 12)
		ema26Val := i.calculateEMAForSlice(slice, 26)
		macdLine[idx-26+1] = ema12Val - ema26Val
	}
	signal = i.calculateEMAForSlice(macdLine, 9)

	// Histogram
	histogram = macd - signal

	return macd, signal, histogram
}

// calculateEMAForSlice calculates EMA for a slice of prices
func (i *Indicator) calculateEMAForSlice(prices []float64, period int) float64 {
	if len(prices) < period {
		if len(prices) == 0 {
			return 0
		}
		return prices[len(prices)-1]
	}

	multiplier := 2.0 / (float64(period) + 1.0)
	ema := i.CalculateSMA(prices[:period], period)

	for j := period; j < len(prices); j++ {
		ema = (prices[j]-ema)*multiplier + ema
	}

	return ema
}

// CalculateBollingerBands calculates Bollinger Bands
func (i *Indicator) CalculateBollingerBands(prices []float64, period int, multiplier float64) (upper, middle, lower float64) {
	if len(prices) < period {
		if len(prices) == 0 {
			return 0, 0, 0
		}
		return prices[len(prices)-1], prices[len(prices)-1], prices[len(prices)-1]
	}

	// Middle band (SMA)
	middle = i.CalculateSMA(prices, period)

	// Calculate standard deviation
	sum := 0.0
	for j := 0; j < period; j++ {
		diff := prices[len(prices)-1-j] - middle
		sum += diff * diff
	}
	stdDev := math.Sqrt(sum / float64(period))

	// Upper and lower bands
	upper = middle + (stdDev * multiplier)
	lower = middle - (stdDev * multiplier)

	return upper, middle, lower
}

// CalculateATR calculates Average True Range
func (i *Indicator) CalculateATR(klines []Kline, period int) float64 {
	if len(klines) < period+1 {
		return 0
	}

	trueRanges := make([]float64, period)
	for idx := 1; idx <= period; idx++ {
		current := klines[len(klines)-idx]
		previous := klines[len(klines)-idx-1]

		range1 := current.High - current.Low
		range2 := math.Abs(current.High - previous.Close)
		range3 := math.Abs(current.Low - previous.Close)

		trueRanges[period-idx] = math.Max(range1, math.Max(range2, range3))
	}

	// Calculate ATR
	sum := 0.0
	for _, tr := range trueRanges {
		sum += tr
	}

	return sum / float64(period)
}

// CalculateIndicators calculates all indicators from klines
func (i *Indicator) CalculateIndicators(klines []Kline) map[string]float64 {
	if len(klines) < 50 {
		return map[string]float64{
			"rsi":     50,
			"ema20":   0,
			"ema50":   0,
			"macd":    0,
			"bb_upper": 0,
			"bb_lower": 0,
			"atr":     0,
		}
	}

	// Extract close prices
	closes := make([]float64, len(klines))
	for idx, k := range klines {
		closes[idx] = k.Close
	}

	// Calculate indicators
	rsi := i.CalculateRSI(closes, 14)
	ema20 := i.CalculateEMA(closes, 20)
	ema50 := i.CalculateEMA(closes, 50)
	macd, _, _ := i.CalculateMACD(closes)
	bbUpper, _, bbLower := i.CalculateBollingerBands(closes, 20, 2.0)
	atr := i.CalculateATR(klines, 14)

	return map[string]float64{
		"rsi":      rsi,
		"ema20":    ema20,
		"ema50":    ema50,
		"macd":     macd,
		"bb_upper": bbUpper,
		"bb_lower": bbLower,
		"atr":      atr,
	}
}

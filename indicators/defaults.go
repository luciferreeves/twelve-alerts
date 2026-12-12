package indicators

import "time"

const (
	Minute      = "1min"
	FiveMinutes = "5min"
	Hour        = "1h"
	Day         = "1day"
)

var intervals = map[string]time.Duration{
	Minute:      time.Minute,
	FiveMinutes: 5 * time.Minute,
	Hour:        time.Hour,
	Day:         24 * time.Hour,
}

var outputs = map[string][]string{
	"aroon":                        {"aroon_down", "aroon_up"},
	"bbands":                       {"upper_band", "middle_band", "lower_band"},
	"heikinashicandles":            {"heikinopens", "heikinhighs", "heikinlows", "heikincloses"},
	"ht_phasor":                    {"in_phase", "quadrature"},
	"ht_sine":                      {"ht_sine", "ht_leadsine"},
	"ichimoku":                     {"tenkan_sen", "kijun_sen", "senkou_span_a", "senkou_span_b", "chikou_span"},
	"keltner":                      {"upper_line", "middle_line", "lower_line"},
	"kst":                          {"kst", "kst_signal"},
	"macd":                         {"macd", "macd_signal", "macd_hist"},
	"macd_slope":                   {"macd_slope", "macd_signal_slope", "macd_hist_slope"},
	"macdext":                      {"macd", "macd_signal", "macd_hist"},
	"mama":                         {"mama", "fama"},
	"maxindex":                     {"maxidx"},
	"minindex":                     {"minidx"},
	"minmax":                       {"min", "max"},
	"minmaxindex":                  {"minidx", "maxidx"},
	"pivot_points_hl":              {"pivot_point_h", "pivot_point_l"},
	"stoch":                        {"slow_k", "slow_d"},
	"stochf":                       {"fast_k", "fast_d"},
	"stochrsi":                     {"fast_k", "fast_d"},
	"supertrend_heikinashicandles": {"supertrend", "heikinopens", "heikinhighs", "heikinlows", "heikincloses"},
}

var defaults = map[string]map[string]string{
	"sma": {"time_period": "9"},
	"ema": {"time_period": "9"},
	"rsi": {"time_period": "14"},
	"roc": {"time_period": "9"},
	"macd": {
		"fast_period":   "12",
		"slow_period":   "26",
		"signal_period": "9",
	},
	"bbands": {
		"time_period": "20",
		"sd":          "2",
		"ma_type":     "SMA",
	},
}

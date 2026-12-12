package indicators

const (
	InvalidName       = "indicator.name must be a Twelve Data indicator"
	InvalidInterval   = "unsupported interval %q, use 1min, 5min, 1h or 1day"
	InvalidOutput     = "unknown output %q for %s, use %s"
	InvalidPeriod     = "%s must be a positive integer"
	InvalidSeries     = "series_type must be open, high, low or close on the stream"
	InvalidDeviation  = "sd must be a finite positive number"
	InvalidAverage    = "stream bbands ma_type must be SMA, EMA or WMA"
	InvalidParameter  = "%s must be a string, number or boolean"
	ReservedParameter = "the engine sets %s, remove it from the indicator"
	UnknownParameter  = "unsupported %s parameter %q on the stream"
	UnknownStream     = "unsupported stream indicator %q, use sma, ema, rsi, roc, macd or bbands"
)

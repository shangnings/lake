// Package strategy implements stock screening strategies that use real market data
// from the East Money API via the MarketDataService interface.
//
// Available strategies:
//   - MomentumStrategy: identifies stocks with consecutive upward gains
//   - BreakoutStrategy: identifies stocks breaking above moving averages
//   - ReversalStrategy: identifies oversold stocks with reversal signals
package strategy

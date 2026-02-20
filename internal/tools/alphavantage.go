package tools

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// AlphaVantageClient handles requests to Alpha Vantage API
type AlphaVantageClient struct {
	APIKey  string
	BaseURL string
}

// NewAlphaVantageClient creates a new client
func NewAlphaVantageClient(apiKey string) *AlphaVantageClient {
	return &AlphaVantageClient{
		APIKey:  apiKey,
		BaseURL: "https://www.alphavantage.co/query",
	}
}

// StockPriceResponse represents the global quote response
type StockPriceResponse struct {
	GlobalQuote struct {
		Symbol           string `json:"01. symbol"`
		Open             string `json:"02. open"`
		High             string `json:"03. high"`
		Low              string `json:"04. low"`
		Price            string `json:"05. price"`
		Volume           string `json:"06. volume"`
		LatestTradingDay string `json:"07. latest trading day"`
		PreviousClose    string `json:"08. previous close"`
		Change           string `json:"09. change"`
		ChangePercent    string `json:"10. change percent"`
	} `json:"Global Quote"`
}

// GetStockPrice retrieves the current stock price
func (c *AlphaVantageClient) GetStockPrice(symbol string) (*StockPriceResponse, error) {
	url := fmt.Sprintf("%s?function=GLOBAL_QUOTE&symbol=%s&apikey=%s", c.BaseURL, symbol, c.APIKey)

	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result StockPriceResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	if result.GlobalQuote.Symbol == "" {
		return nil, fmt.Errorf("no data found for symbol: %s", symbol)
	}

	return &result, nil
}

// TechnicalIndicatorResponse represents a generic technical indicator response
type TechnicalIndicatorResponse struct {
	MetaData struct {
		Symbol    string `json:"1: Symbol"`
		Indicator string `json:"2: Indicator"`
	} `json:"Meta Data"`
	TechnicalAnalysis map[string]map[string]string `json:"Technical Analysis: SMA,TECHNICAL_ANALYSIS_DATA"` // This is dynamic based on indicator
}

// GetSMA retrieves the Simple Moving Average
func (c *AlphaVantageClient) GetSMA(symbol string, interval string, timePeriod int) (map[string]interface{}, error) {
	url := fmt.Sprintf("%s?function=SMA&symbol=%s&interval=%s&time_period=%d&series_type=close&apikey=%s",
		c.BaseURL, symbol, interval, timePeriod, c.APIKey)

	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return result, nil
}

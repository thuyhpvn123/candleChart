package main

import (
	"bufio"
	"context"
	"crypto/ecdsa"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math/big"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

// Constants for custom chain
const (
	privateKeyHex    = "61cffafd93c74678852bbc7bf67ef35074ce175069d34a3fc142c96506e0a8c6"
	rpcURL          = "https://rpc-proxy-sequoia.iqnb.com:8446"
	contractAddr    = "0x6e5C2dC956C3c10128453dfAd7c5954621A63f41"
	abiFactoryPath  = "../abi/marketCapAbi.json"
	tokenPairsFile  = "token_pairs.txt"
	chainID         = 1  // Thay đổi nếu cần chain ID khác
)

// CoinGecko API structures
type CoinGeckoResponse struct {
	ID                string      `json:"id"`
	Symbol            string      `json:"symbol"`
	Name              string      `json:"name"`
	CurrentPrice      float64     `json:"current_price"`
	MarketCap         float64     `json:"market_cap"`
	TotalVolume       float64     `json:"total_volume"`
	CirculatingSupply float64     `json:"circulating_supply"`
	TotalSupply       float64     `json:"total_supply"`
	LastUpdated       string      `json:"last_updated"`
	PriceChange24h    float64     `json:"price_change_24h"`
	MarketCapRank     int         `json:"market_cap_rank"`
}

type HistoricalDataPoint struct {
	Timestamp   int64   `json:"timestamp"`
	Price       float64 `json:"price"`
	MarketCap   float64 `json:"market_cap"`
	TotalVolume float64 `json:"total_volume"`
}

type HistoricalResponse struct {
	Prices       [][]float64 `json:"prices"`
	MarketCaps   [][]float64 `json:"market_caps"`
	TotalVolumes [][]float64 `json:"total_volumes"`
}

// Contract structures
type MarketData struct {
	Timestamp         *big.Int
	MarketCap        *big.Int
	Price            *big.Int
	Volume24h        *big.Int
	CirculatingSupply *big.Int
	TotalSupply      *big.Int
}

// Service configuration
type Config struct {
	EthereumRPC     string
	PrivateKey      string
	FactoryAddress  string
	CoinGeckoAPIKey string
	Port            string
	ChainID         int64
}

type MarketCapService struct {
	client       *http.Client
	apiKey       string
	ethClient    *ethclient.Client
	factoryAddr  common.Address
	privateKey   *ecdsa.PrivateKey
	fromAddress  common.Address
	factoryABI   abi.ABI
	config       Config
}

// CoinGecko symbol to ID mapping
var symbolToID = map[string]string{
	"BTC":  "bitcoin",
	"ETH":  "ethereum",
	"BNB":  "binancecoin",
	"ADA":  "cardano",
	"USDT": "tether",
	"USDC": "usd-coin",
	"XRP":  "ripple",
	"SOL":  "solana",
	"DOT":  "polkadot",
	"MATIC": "polygon",
	"DOGE": "dogecoin",
	"SHIB": "shiba-inu",
	"AVAX": "avalanche-2",
	"LINK": "chainlink",
	"UNI":  "uniswap",
	"LTC":  "litecoin",
	"BCH":  "bitcoin-cash",
	"ATOM": "cosmos",
	"FTT":  "ftx-token",
	"NEAR": "near",
	"TRX":  "tron",
	"ALGO": "algorand",
	"VET":  "vechain",
	"ICP":  "internet-computer",
	"FIL":  "filecoin",
	// Thêm các token khác nếu cần
}

func NewMarketCapService(config Config) (*MarketCapService, error) {
	// Initialize Ethereum client
	ethClient, err := ethclient.Dial(config.EthereumRPC)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to Ethereum: %v", err)
	}

	// Parse private key
	privateKey, err := crypto.HexToECDSA(config.PrivateKey)
	if err != nil {
		return nil, fmt.Errorf("failed to parse private key: %v", err)
	}

	// Get address from private key
	fromAddress := crypto.PubkeyToAddress(privateKey.PublicKey)
	log.Printf("Using address: %s", fromAddress.Hex())

	// Load factory ABI
	abiBytes, err := os.ReadFile(abiFactoryPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read ABI file: %v", err)
	}

	factoryABI, err := abi.JSON(strings.NewReader(string(abiBytes)))
	if err != nil {
		return nil, fmt.Errorf("failed to parse factory ABI: %v", err)
	}

	return &MarketCapService{
		client:      &http.Client{Timeout: 30 * time.Second},
		apiKey:      config.CoinGeckoAPIKey,
		ethClient:   ethClient,
		factoryAddr: common.HexToAddress(config.FactoryAddress),
		privateKey:  privateKey,
		fromAddress: fromAddress,
		factoryABI:  factoryABI,
		config:      config,
	}, nil
}

// Read token pairs from file
func (s *MarketCapService) ReadTokenPairs() ([]string, error) {
	file, err := os.Open(tokenPairsFile)
	if err != nil {
		return nil, fmt.Errorf("failed to open token pairs file: %v", err)
	}
	defer file.Close()

	var tokens []string
	scanner := bufio.NewScanner(file)
	
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		
		// Extract token before "/"
		parts := strings.Split(line, "/")
		if len(parts) >= 1 {
			token := strings.TrimSpace(parts[0])
			if token != "" {
				tokens = append(tokens, token)
			}
		}
	}
	
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading file: %v", err)
	}
	
	// Remove duplicates
	uniqueTokens := make([]string, 0)
	seen := make(map[string]bool)
	
	for _, token := range tokens {
		if !seen[token] {
			uniqueTokens = append(uniqueTokens, token)
			seen[token] = true
		}
	}
	
	log.Printf("Found %d unique tokens: %v", len(uniqueTokens), uniqueTokens)
	return uniqueTokens, nil
}

// Convert token symbol to CoinGecko ID
func (s *MarketCapService) symbolToCoinGeckoID(symbol string) string {
	if id, exists := symbolToID[strings.ToUpper(symbol)]; exists {
		return id
	}
	// Fallback to lowercase symbol
	return strings.ToLower(symbol)
}

// Fetch current market data from CoinGecko
func (s *MarketCapService) FetchCurrentData(coinID string) (*CoinGeckoResponse, error) {
	url := fmt.Sprintf("https://api.coingecko.com/api/v3/coins/markets?vs_currency=usd&ids=%s", coinID)
	
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	if s.apiKey != "" {
		req.Header.Set("X-CG-Pro-API-Key", s.apiKey)
	}

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("CoinGecko API error: %d, response: %s", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var coins []CoinGeckoResponse
	if err := json.Unmarshal(body, &coins); err != nil {
		return nil, err
	}

	if len(coins) == 0 {
		return nil, fmt.Errorf("no data found for coin: %s", coinID)
	}

	return &coins[0], nil
}

// Convert float64 to big.Int with 18 decimals
func floatToBigInt(f float64) *big.Int {
	// Handle edge cases
	if f < 0 {
		return big.NewInt(0)
	}
	
	// Convert to wei (18 decimals)
	wei := new(big.Float).Mul(big.NewFloat(f), big.NewFloat(1e18))
	result := new(big.Int)
	wei.Int(result)
	return result
}

// Update market data on blockchain
func (s *MarketCapService) UpdateMarketDataOnChain(tokens []string, marketData []CoinGeckoResponse) error {
	if len(tokens) != len(marketData) {
		return fmt.Errorf("tokens and market data length mismatch")
	}

	// Prepare batch data
	symbols := make([]string, len(tokens))
	timestamps := make([]*big.Int, len(tokens))
	marketCaps := make([]*big.Int, len(tokens))
	prices := make([]*big.Int, len(tokens))
	volumes24h := make([]*big.Int, len(tokens))
	circulatingSupplies := make([]*big.Int, len(tokens))
	totalSupplies := make([]*big.Int, len(tokens))

	now := big.NewInt(time.Now().Unix())

	for i, data := range marketData {
		symbols[i] = strings.ToUpper(tokens[i])
		timestamps[i] = now
		marketCaps[i] = floatToBigInt(data.MarketCap)
		prices[i] = floatToBigInt(data.CurrentPrice)
		volumes24h[i] = floatToBigInt(data.TotalVolume)
		circulatingSupplies[i] = floatToBigInt(data.CirculatingSupply)
		totalSupplies[i] = floatToBigInt(data.TotalSupply)
		
		log.Printf("Prepared data for %s: Price=%.2f, MarketCap=%.0f", 
			symbols[i], data.CurrentPrice, data.MarketCap)
	}

	// Get nonce
	nonce, err := s.ethClient.PendingNonceAt(context.Background(), s.fromAddress)
	if err != nil {
		return fmt.Errorf("failed to get nonce: %v", err)
	}

	// Get gas price
	gasPrice, err := s.ethClient.SuggestGasPrice(context.Background())
	if err != nil {
		return fmt.Errorf("failed to get gas price: %v", err)
	}

	// Create transaction options
	auth, err := bind.NewKeyedTransactorWithChainID(s.privateKey, big.NewInt(s.config.ChainID))
	if err != nil {
		return fmt.Errorf("failed to create transactor: %v", err)
	}
	
	auth.Nonce = big.NewInt(int64(nonce))
	auth.Value = big.NewInt(0)
	auth.GasLimit = uint64(2000000) // Increased gas limit for batch operations
	auth.GasPrice = gasPrice

	log.Printf("Sending transaction with nonce: %d, gas price: %s", nonce, gasPrice.String())

	// Create bound contract
	contract := bind.NewBoundContract(s.factoryAddr, s.factoryABI, s.ethClient, s.ethClient, s.ethClient)
	
	// Call batchUpdateMultipleTokens function
	tx, err := contract.Transact(auth, "batchUpdateMultipleTokens", 
		symbols, timestamps, marketCaps, prices, volumes24h, circulatingSupplies, totalSupplies)
	if err != nil {
		return fmt.Errorf("failed to send transaction: %v", err)
	}

	log.Printf("Transaction sent: %s", tx.Hash().Hex())
	
	// Wait for transaction confirmation
	receipt, err := bind.WaitMined(context.Background(), s.ethClient, tx)
	if err != nil {
		return fmt.Errorf("transaction failed: %v", err)
	}

	if receipt.Status == 0 {
		return fmt.Errorf("transaction reverted")
	}

	log.Printf("Transaction confirmed in block: %d, Gas used: %d", 
		receipt.BlockNumber.Uint64(), receipt.GasUsed)
	
	return nil
}

// Deploy tracker for a token if not exists
func (s *MarketCapService) DeployTrackerIfNotExists(symbol, name string) error {
	// Check if tracker already exists
	contract := bind.NewBoundContract(s.factoryAddr, s.factoryABI, s.ethClient, s.ethClient, s.ethClient)
	
	var result []interface{}
	err := contract.Call(&bind.CallOpts{}, &result, "getTrackerBySymbol", symbol)
	if err != nil {
		return fmt.Errorf("failed to check existing tracker: %v", err)
	}
	
	if len(result) > 0 {
		trackerAddr := result[0].(common.Address)
		if trackerAddr != (common.Address{}) {
			log.Printf("Tracker for %s already exists at: %s", symbol, trackerAddr.Hex())
			return nil
		}
	}

	// Deploy new tracker
	nonce, err := s.ethClient.PendingNonceAt(context.Background(), s.fromAddress)
	if err != nil {
		return err
	}

	gasPrice, err := s.ethClient.SuggestGasPrice(context.Background())
	if err != nil {
		return err
	}

	auth, err := bind.NewKeyedTransactorWithChainID(s.privateKey, big.NewInt(s.config.ChainID))
	if err != nil {
		return err
	}
	
	auth.Nonce = big.NewInt(int64(nonce))
	auth.Value = big.NewInt(0)
	auth.GasLimit = uint64(1000000)
	auth.GasPrice = gasPrice

	// Deploy tracker
	tx, err := contract.Transact(auth, "deployTracker", 
		symbol, name, common.Address{}, uint8(18), s.fromAddress)
	if err != nil {
		return fmt.Errorf("failed to deploy tracker: %v", err)
	}

	log.Printf("Deploying tracker for %s, tx: %s", symbol, tx.Hash().Hex())
	
	// Wait for confirmation
	receipt, err := bind.WaitMined(context.Background(), s.ethClient, tx)
	if err != nil {
		return err
	}

	if receipt.Status == 0 {
		return fmt.Errorf("deploy transaction reverted")
	}

	log.Printf("Tracker deployed for %s in block: %d", symbol, receipt.BlockNumber.Uint64())
	return nil
}

// Fetch market data from blockchain
func (s *MarketCapService) GetMarketDataFromBlockchain(symbols []string) ([]MarketData, error) {
	contract := bind.NewBoundContract(s.factoryAddr, s.factoryABI, s.ethClient, s.ethClient, s.ethClient)

	var result []interface{}
	err := contract.Call(&bind.CallOpts{}, &result, "getMultipleLatestData", symbols)
	if err != nil {
		return nil, fmt.Errorf("failed to get blockchain data: %v", err)
	}

	if len(result) == 0 {
		return nil, fmt.Errorf("no result from getMultipleLatestData")
	}

	// Parse result - this needs to be adjusted based on your actual contract ABI
	marketDataArray := make([]MarketData, len(symbols))
	
	// The actual parsing would depend on your contract's return format
	// For now, returning mock data as placeholder
	for i := range symbols {
		marketDataArray[i] = MarketData{
			Timestamp:         big.NewInt(time.Now().Unix()),
			MarketCap:        big.NewInt(1000000000),
			Price:            big.NewInt(50000),
			Volume24h:        big.NewInt(30000000),
			CirculatingSupply: big.NewInt(19500000),
			TotalSupply:      big.NewInt(21000000),
		}
	}

	return marketDataArray, nil
}

// Main update process
func (s *MarketCapService) UpdateAllTokens() error {
	// Read token pairs from file
	tokens, err := s.ReadTokenPairs()
	if err != nil {
		return fmt.Errorf("failed to read token pairs: %v", err)
	}

	if len(tokens) == 0 {
		return fmt.Errorf("no tokens found in file")
	}

	var marketData []CoinGeckoResponse
	var validTokens []string

	// Fetch data for each token
	for _, token := range tokens {
		coinID := s.symbolToCoinGeckoID(token)
		
		log.Printf("Fetching data for %s (ID: %s)", token, coinID)
		
		data, err := s.FetchCurrentData(coinID)
		if err != nil {
			log.Printf("Error fetching data for %s: %v", token, err)
			continue
		}
		
		// Ensure tracker exists
		if err := s.DeployTrackerIfNotExists(strings.ToUpper(token), data.Name); err != nil {
			log.Printf("Error deploying tracker for %s: %v", token, err)
			continue
		}
		
		marketData = append(marketData, *data)
		validTokens = append(validTokens, token)
		
		// Add delay between API calls to respect rate limits
		time.Sleep(200 * time.Millisecond)
	}

	if len(marketData) == 0 {
		return fmt.Errorf("no valid market data fetched")
	}

	log.Printf("Successfully fetched data for %d tokens", len(marketData))

	// Update blockchain with market data
	if err := s.UpdateMarketDataOnChain(validTokens, marketData); err != nil {
		return fmt.Errorf("failed to update blockchain: %v", err)
	}

	log.Printf("Successfully updated %d tokens on blockchain", len(marketData))
	return nil
}

// HTTP Handlers for API endpoints
func (s *MarketCapService) setupRoutes() *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.Default()

	// Add CORS middleware
	r.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")
		
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		
		c.Next()
	})

	// Manually trigger update
	r.POST("/api/update-now", s.handleUpdateNow)
	
	// Get current market data from CoinGecko
	r.GET("/api/coingecko/:symbol", s.handleGetCoinGeckoData)
	
	// Get blockchain data
	r.GET("/api/blockchain-data", s.handleGetBlockchainData)
	
	// Get chart data for frontend
	r.GET("/api/chart/:symbol/:days", s.handleGetChartData)

	return r
}

func (s *MarketCapService) handleUpdateNow(c *gin.Context) {
	log.Println("Manual update triggered")
	
	if err := s.UpdateAllTokens(); err != nil {
		log.Printf("Update failed: %v", err)
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(200, gin.H{"message": "Update completed successfully"})
}

func (s *MarketCapService) handleGetCoinGeckoData(c *gin.Context) {
	symbol := c.Param("symbol")
	coinID := s.symbolToCoinGeckoID(symbol)
	
	data, err := s.FetchCurrentData(coinID)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(200, data)
}

func (s *MarketCapService) handleGetBlockchainData(c *gin.Context) {
	symbols := c.QueryArray("symbols")
	if len(symbols) == 0 {
		tokens, err := s.ReadTokenPairs()
		if err != nil {
			c.JSON(500, gin.H{"error": "Failed to read tokens"})
			return
		}
		symbols = tokens[:5] // Limit to first 5 if no specific symbols requested
	}
	
	// Convert to uppercase
	for i := range symbols {
		symbols[i] = strings.ToUpper(symbols[i])
	}
	
	data, err := s.GetMarketDataFromBlockchain(symbols)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	
	// Convert big.Int to strings for JSON
	result := make([]map[string]interface{}, len(data))
	for i, d := range data {
		result[i] = map[string]interface{}{
			"symbol":            symbols[i],
			"timestamp":         d.Timestamp.String(),
			"marketCap":         d.MarketCap.String(),
			"price":             d.Price.String(),
			"volume24h":         d.Volume24h.String(),
			"circulatingSupply": d.CirculatingSupply.String(),
			"totalSupply":       d.TotalSupply.String(),
		}
	}
	
	c.JSON(200, result)
}

func (s *MarketCapService) handleGetChartData(c *gin.Context) {
	symbol := c.Param("symbol")
	daysParam := c.Param("days")
	
	days, err := strconv.Atoi(daysParam)
	if err != nil {
		days = 7 // Default to 7 days
	}
	
	coinID := s.symbolToCoinGeckoID(symbol)
	
	// This would fetch historical data from your contract
	// For now, returning CoinGecko data
	url := fmt.Sprintf("https://api.coingecko.com/api/v3/coins/%s/market_chart?vs_currency=usd&days=%d", coinID, days)
	
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	if s.apiKey != "" {
		req.Header.Set("X-CG-Pro-API-Key", s.apiKey)
	}

	resp, err := s.client.Do(req)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	var histData HistoricalResponse
	if err := json.Unmarshal(body, &histData); err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	// Format for chart
	chartData := make([]map[string]interface{}, len(histData.MarketCaps))
	for i := range histData.MarketCaps {
		chartData[i] = map[string]interface{}{
			"timestamp": int64(histData.MarketCaps[i][0]),
			"marketCap": histData.MarketCaps[i][1],
			"price":     histData.Prices[i][1],
		}
	}
	
	c.JSON(200, gin.H{
		"symbol": strings.ToUpper(symbol),
		"data":   chartData,
	})
}

// Background service to periodically update market data
func (s *MarketCapService) StartPeriodicUpdates(interval time.Duration) {
	ticker := time.NewTicker(interval)
	
	// Run once immediately
	go func() {
		log.Println("Starting initial update...")
		if err := s.UpdateAllTokens(); err != nil {
			log.Printf("Initial update failed: %v", err)
		}
	}()
	
	// Then run periodically
	go func() {
		for {
			select {
			case <-ticker.C:
				log.Println("Starting periodic market data update...")
				
				if err := s.UpdateAllTokens(); err != nil {
					log.Printf("Periodic update failed: %v", err)
				} else {
					log.Println("Periodic update completed successfully")
				}
			}
		}
	}()
	
	log.Printf("Periodic updates started with interval: %v", interval)
}

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using constants")
	}

	config := Config{
		EthereumRPC:     rpcURL,
		PrivateKey:      privateKeyHex,
		FactoryAddress:  contractAddr,
		CoinGeckoAPIKey: getEnv("COINGECKO_API_KEY", ""),
		Port:           getEnv("PORT", "8080"),
		ChainID:        chainID,
	}

	log.Printf("Starting with config:")
	log.Printf("- RPC URL: %s", config.EthereumRPC)
	log.Printf("- Contract Address: %s", config.FactoryAddress)
	log.Printf("- Chain ID: %d", config.ChainID)

	// Initialize service
	service, err := NewMarketCapService(config)
	if err != nil {
		log.Fatal("Failed to initialize service:", err)
	}

	// Test connection
	blockNumber, err := service.ethClient.BlockNumber(context.Background())
	if err != nil {
		log.Fatal("Failed to connect to blockchain:", err)
	}
	log.Printf("Connected to blockchain, latest block: %d", blockNumber)

	// Start periodic updates every 10 minutes
	service.StartPeriodicUpdates(10 * time.Minute)

	// Setup and start HTTP server
	r := service.setupRoutes()
	
	log.Printf("Starting HTTP server on port %s", config.Port)
	log.Printf("API endpoints:")
	log.Printf("- POST /api/update-now - Manual trigger update")
	log.Printf("- GET /api/coingecko/{symbol} - Get CoinGecko data")
	log.Printf("- GET /api/blockchain-data?symbols=BTC,ETH - Get blockchain data")
	log.Printf("- GET /api/chart/{symbol}/{days} - Get chart data")
	
	if err := r.Run(":" + config.Port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
package main

// import (
// 	"bytes"
// 	"context"
// 	"crypto/ecdsa"
// 	"encoding/json"
// 	"fmt"
// 	"log"
// 	"math/big"
// 	"net/http"
// 	"strconv"
// 	"time"

// 	"github.com/ethereum/go-ethereum/accounts/abi/bind"
// 	"github.com/ethereum/go-ethereum/common"
// 	"github.com/ethereum/go-ethereum/crypto"
// 	"github.com/ethereum/go-ethereum/ethclient"
// )

// // CoinGecko API structures
// type CoinGeckoResponse struct {
// 	MarketCaps [][]float64 `json:"market_caps"`
// 	Prices     [][]float64 `json:"prices"`
// }

// type MarketCapData struct {
// 	Timestamp uint64   `json:"timestamp"`
// 	MarketCap *big.Int `json:"market_cap"`
// 	Price     *big.Int `json:"price"`
// }

// // Binance API structures
// type BinanceTickerResponse struct {
// 	Symbol           string `json:"symbol"`
// 	Price            string `json:"price"`
// 	WeightedAvgPrice string `json:"weightedAvgPrice"`
// }

// type OKXTickerResponse struct {
// 	Data []struct {
// 		InstID    string `json:"instId"`
// 		Last      string `json:"last"`
// 		LastSz    string `json:"lastSz"`
// 		AskPx     string `json:"askPx"`
// 		AskSz     string `json:"askSz"`
// 		BidPx     string `json:"bidPx"`
// 		BidSz     string `json:"bidSz"`
// 		Open24h   string `json:"open24h"`
// 		High24h   string `json:"high24h"`
// 		Low24h    string `json:"low24h"`
// 		VolCcy24h string `json:"volCcy24h"`
// 		Vol24h    string `json:"vol24h"`
// 		Ts        string `json:"ts"`
// 	} `json:"data"`
// }

// // Smart Contract ABI (simplified)
// const contractABI = `[
// 	{
// 		"inputs": [
// 			{"internalType": "uint256", "name": "_timestamp", "type": "uint256"},
// 			{"internalType": "uint256", "name": "_marketCap", "type": "uint256"},
// 			{"internalType": "uint256", "name": "_price", "type": "uint256"}
// 		],
// 		"name": "updateMarketData",
// 		"outputs": [],
// 		"stateMutability": "nonpayable",
// 		"type": "function"
// 	},
// 	{
// 		"inputs": [{"internalType": "uint256", "name": "", "type": "uint256"}],
// 		"name": "marketData",
// 		"outputs": [
// 			{"internalType": "uint256", "name": "timestamp", "type": "uint256"},
// 			{"internalType": "uint256", "name": "marketCap", "type": "uint256"},
// 			{"internalType": "uint256", "name": "price", "type": "uint256"}
// 		],
// 		"stateMutability": "view",
// 		"type": "function"
// 	},
// 	{
// 		"inputs": [],
// 		"name": "getLatestData",
// 		"outputs": [
// 			{"internalType": "uint256", "name": "", "type": "uint256"},
// 			{"internalType": "uint256", "name": "", "type": "uint256"},
// 			{"internalType": "uint256", "name": "", "type": "uint256"}
// 		],
// 		"stateMutability": "view",
// 		"type": "function"
// 	},
// 	{
// 		"inputs": [
// 			{"internalType": "uint256", "name": "_from", "type": "uint256"},
// 			{"internalType": "uint256", "name": "_to", "type": "uint256"}
// 		],
// 		"name": "getHistoricalData",
// 		"outputs": [
// 			{
// 				"components": [
// 					{"internalType": "uint256", "name": "timestamp", "type": "uint256"},
// 					{"internalType": "uint256", "name": "marketCap", "type": "uint256"},
// 					{"internalType": "uint256", "name": "price", "type": "uint256"}
// 				],
// 				"internalType": "struct MarketCapTracker.MarketData[]",
// 				"name": "",
// 				"type": "tuple[]"
// 			}
// 		],
// 		"stateMutability": "view",
// 		"type": "function"
// 	}
// ]`

// type MarketCapService struct {
// 	client      *ethclient.Client
// 	privateKey  *ecdsa.PrivateKey
// 	contractAddr common.Address
// 	chainID     *big.Int
// }

// func NewMarketCapService(rpcURL, privateKeyHex, contractAddress string, chainID int64) (*MarketCapService, error) {
// 	client, err := ethclient.Dial(rpcURL)
// 	if err != nil {
// 		return nil, fmt.Errorf("failed to connect to Ethereum client: %v", err)
// 	}

// 	privateKey, err := crypto.HexToECDSA(privateKeyHex)
// 	if err != nil {
// 		return nil, fmt.Errorf("failed to parse private key: %v", err)
// 	}

// 	contractAddr := common.HexToAddress(contractAddress)

// 	return &MarketCapService{
// 		client:       client,
// 		privateKey:   privateKey,
// 		contractAddr: contractAddr,
// 		chainID:      big.NewInt(chainID),
// 	}, nil
// }

// // Fetch Bitcoin market cap from CoinGecko
// func (s *MarketCapService) fetchFromCoinGecko() (*MarketCapData, error) {
// 	// Lấy dữ liệu 1 năm gần nhất
// 	url := "https://api.coingecko.com/api/v3/coins/bitcoin/market_chart?vs_currency=usd&days=365&interval=daily"
	
// 	resp, err := http.Get(url)
// 	if err != nil {
// 		return nil, fmt.Errorf("failed to fetch from CoinGecko: %v", err)
// 	}
// 	defer resp.Body.Close()

// 	var data CoinGeckoResponse
// 	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
// 		return nil, fmt.Errorf("failed to decode CoinGecko response: %v", err)
// 	}

// 	if len(data.MarketCaps) == 0 || len(data.Prices) == 0 {
// 		return nil, fmt.Errorf("no market cap data available")
// 	}

// 	// Lấy dữ liệu mới nhất
// 	latestMC := data.MarketCaps[len(data.MarketCaps)-1]
// 	latestPrice := data.Prices[len(data.Prices)-1]

// 	timestamp := uint64(latestMC[0] / 1000) // Convert from milliseconds
// 	marketCap := big.NewInt(int64(latestMC[1]))
// 	price := big.NewInt(int64(latestPrice[1] * 1e8)) // Convert to 8 decimal places

// 	return &MarketCapData{
// 		Timestamp: timestamp,
// 		MarketCap: marketCap,
// 		Price:     price,
// 	}, nil
// }

// // Fetch Bitcoin price from Binance (để tính market cap)
// func (s *MarketCapService) fetchFromBinance() (*MarketCapData, error) {
// 	url := "https://api.binance.com/api/v3/ticker/24hr?symbol=BTCUSDT"
	
// 	resp, err := http.Get(url)
// 	if err != nil {
// 		return nil, fmt.Errorf("failed to fetch from Binance: %v", err)
// 	}
// 	defer resp.Body.Close()

// 	var data BinanceTickerResponse
// 	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
// 		return nil, fmt.Errorf("failed to decode Binance response: %v", err)
// 	}

// 	price, err := strconv.ParseFloat(data.Price, 64)
// 	if err != nil {
// 		return nil, fmt.Errorf("failed to parse price: %v", err)
// 	}

// 	// Bitcoin supply ~ 19.7 million (approximate)
// 	const btcSupply = 19700000
// 	marketCap := price * btcSupply

// 	return &MarketCapData{
// 		Timestamp: uint64(time.Now().Unix()),
// 		MarketCap: big.NewInt(int64(marketCap)),
// 		Price:     big.NewInt(int64(price * 1e8)),
// 	}, nil
// }

// // Fetch Bitcoin price from OKX
// func (s *MarketCapService) fetchFromOKX() (*MarketCapData, error) {
// 	url := "https://www.okx.com/api/v5/market/ticker?instId=BTC-USDT"
	
// 	resp, err := http.Get(url)
// 	if err != nil {
// 		return nil, fmt.Errorf("failed to fetch from OKX: %v", err)
// 	}
// 	defer resp.Body.Close()

// 	var data OKXTickerResponse
// 	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
// 		return nil, fmt.Errorf("failed to decode OKX response: %v", err)
// 	}

// 	if len(data.Data) == 0 {
// 		return nil, fmt.Errorf("no data available from OKX")
// 	}

// 	price, err := strconv.ParseFloat(data.Data[0].Last, 64)
// 	if err != nil {
// 		return nil, fmt.Errorf("failed to parse price: %v", err)
// 	}

// 	const btcSupply = 19700000
// 	marketCap := price * btcSupply

// 	return &MarketCapData{
// 		Timestamp: uint64(time.Now().Unix()),
// 		MarketCap: big.NewInt(int64(marketCap)),
// 		Price:     big.NewInt(int64(price * 1e8)),
// 	}, nil
// }

// // Update smart contract với dữ liệu market cap
// func (s *MarketCapService) updateContract(data *MarketCapData) error {
// 	auth, err := bind.NewKeyedTransactorWithChainID(s.privateKey, s.chainID)
// 	if err != nil {
// 		return fmt.Errorf("failed to create transactor: %v", err)
// 	}

// 	// Set gas limit and gas price
// 	auth.GasLimit = uint64(300000)
// 	gasPrice, err := s.client.SuggestGasPrice(context.Background())
// 	if err != nil {
// 		return fmt.Errorf("failed to suggest gas price: %v", err)
// 	}
// 	auth.GasPrice = gasPrice

// 	// Create contract instance
// 	contractAbi, err := bind.NewBoundContract(s.contractAddr, 
// 		bind.NewABI(contractABI), s.client, s.client, s.client).Abi()
// 	if err != nil {
// 		return fmt.Errorf("failed to parse contract ABI: %v", err)
// 	}

// 	// Pack the data
// 	input, err := contractAbi.Pack("updateMarketData", 
// 		big.NewInt(int64(data.Timestamp)), data.MarketCap, data.Price)
// 	if err != nil {
// 		return fmt.Errorf("failed to pack data: %v", err)
// 	}

// 	// Create transaction
// 	tx := &bind.TransactOpts{
// 		From:     auth.From,
// 		Signer:   auth.Signer,
// 		GasPrice: auth.GasPrice,
// 		GasLimit: auth.GasLimit,
// 	}

// 	nonce, err := s.client.PendingNonceAt(context.Background(), auth.From)
// 	if err != nil {
// 		return fmt.Errorf("failed to get nonce: %v", err)
// 	}
// 	tx.Nonce = big.NewInt(int64(nonce))

// 	// Send transaction
// 	transaction, err := s.client.SendTransaction(context.Background(), 
// 		&types.Transaction{
// 			// Transaction details
// 		})
// 	if err != nil {
// 		return fmt.Errorf("failed to send transaction: %v", err)
// 	}

// 	log.Printf("Transaction sent: %s", transaction.Hash().Hex())
// 	return nil
// }

// // Fetch dữ liệu từ contract để vẽ biểu đồ
// func (s *MarketCapService) fetchFromContract(fromTimestamp, toTimestamp uint64) ([]MarketCapData, error) {
// 	// Create contract caller
// 	caller, err := bind.NewBoundContract(s.contractAddr, 
// 		bind.NewABI(contractABI), s.client, nil, nil).Caller()
// 	if err != nil {
// 		return nil, fmt.Errorf("failed to create contract caller: %v", err)
// 	}

// 	// Call getHistoricalData
// 	var results []interface{}
// 	err = caller.Call(&bind.CallOpts{}, &results, "getHistoricalData", 
// 		big.NewInt(int64(fromTimestamp)), big.NewInt(int64(toTimestamp)))
// 	if err != nil {
// 		return nil, fmt.Errorf("failed to call contract: %v", err)
// 	}

// 	// Parse results
// 	var marketData []MarketCapData
// 	// Implementation depends on actual contract response format
// 	// This is a simplified version

// 	return marketData, nil
// }

// // Main function to run the service
// func (s *MarketCapService) Run() {
// 	ticker := time.NewTicker(1 * time.Hour) // Update mỗi giờ
// 	defer ticker.Stop()

// 	for {
// 		select {
// 		case <-ticker.C:
// 			// Fetch from multiple sources
// 			log.Println("Fetching market cap data...")

// 			// Try CoinGecko first
// 			data, err := s.fetchFromCoinGecko()
// 			if err != nil {
// 				log.Printf("CoinGecko error: %v, trying Binance...", err)
				
// 				// Fallback to Binance
// 				data, err = s.fetchFromBinance()
// 				if err != nil {
// 					log.Printf("Binance error: %v, trying OKX...", err)
					
// 					// Fallback to OKX
// 					data, err = s.fetchFromOKX()
// 					if err != nil {
// 						log.Printf("All sources failed: %v", err)
// 						continue
// 					}
// 				}
// 			}

// 			// Update contract
// 			if err := s.updateContract(data); err != nil {
// 				log.Printf("Failed to update contract: %v", err)
// 				continue
// 			}

// 			log.Printf("Successfully updated contract with market cap: %s USD", 
// 				data.MarketCap.String())
// 		}
// 	}
// }

// func main() {
// 	// Configuration
// 	const (
// 		rpcURL         = "https://mainnet.infura.io/v3/YOUR_INFURA_KEY" // hoặc RPC endpoint khác
// 		privateKeyHex  = "YOUR_PRIVATE_KEY"                            // Private key của wallet
// 		contractAddress = "0xYOUR_CONTRACT_ADDRESS"                    // Contract address
// 		chainID        = 1                                             // Mainnet = 1, Testnet khác
// 	)

// 	service, err := NewMarketCapService(rpcURL, privateKeyHex, contractAddress, chainID)
// 	if err != nil {
// 		log.Fatal("Failed to create service:", err)
// 	}

// 	log.Println("Starting Bitcoin Market Cap tracking service...")
// 	service.Run()
// }

// // Utility function để format market cap cho display
// func FormatMarketCap(marketCap *big.Int) string {
// 	// Convert to billions
// 	billions := new(big.Float).SetInt(marketCap)
// 	billions.Quo(billions, big.NewFloat(1e9))
	
// 	return fmt.Sprintf("$%.2fB", billions)
// }

// // HTTP handler để serve dữ liệu cho frontend
// func (s *MarketCapService) ServeChartData(w http.ResponseWriter, r *http.Request) {
// 	// Parse query parameters
// 	fromStr := r.URL.Query().Get("from")
// 	toStr := r.URL.Query().Get("to")
	
// 	var from, to uint64
// 	if fromStr != "" {
// 		from, _ = strconv.ParseUint(fromStr, 10, 64)
// 	}
// 	if toStr != "" {
// 		to, _ = strconv.ParseUint(toStr, 10, 64)
// 	}
	
// 	// Default to last 30 days if not specified
// 	if from == 0 {
// 		from = uint64(time.Now().AddDate(0, 0, -30).Unix())
// 	}
// 	if to == 0 {
// 		to = uint64(time.Now().Unix())
// 	}

// 	// Fetch data from contract
// 	data, err := s.fetchFromContract(from, to)
// 	if err != nil {
// 		http.Error(w, err.Error(), http.StatusInternalServerError)
// 		return
// 	}

// 	// Return as JSON
// 	w.Header().Set("Content-Type", "application/json")
// 	json.NewEncoder(w).Encode(data)
// }
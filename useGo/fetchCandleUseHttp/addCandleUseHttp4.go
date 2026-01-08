package main

// import (
// 	"bytes"
// 	"context"
// 	"crypto/ecdsa"
// 	"crypto/tls"
// 	"encoding/json"
// 	"flag"
// 	"fmt"
// 	"log"
// 	"math/big"
// 	"net/http"
// 	"os"
// 	"strings"
// 	"time"

// 	"github.com/ethereum/go-ethereum/accounts/abi"
// 	"github.com/ethereum/go-ethereum/accounts/abi/bind"
// 	"github.com/ethereum/go-ethereum/common"
// 	"github.com/ethereum/go-ethereum/crypto"
// 	"github.com/ethereum/go-ethereum/ethclient"
// 	"github.com/ethereum/go-ethereum/rpc"
// )

// const (
// 	privateKeyHex = "81fbc6a7028b4f4b1d2b8740a486040fe550818e4311c721763be10b5a59ae55" // ví test
// 	rpcURL        = "https://rpc-proxy-sequoia.iqnb.com:8446"
// 	contractAddr  = "0x0c2dce62F8b53E6217EAffa8D76E0169601f6078"
// 	abiFilePath   = "../abi/CandleFactoryAbi.json"

// 	SYMBOL   = "BTCUSDT"
// 	INTERVAL = "1d"
// )

// type CandleRecord struct {
// 	OpenTime            uint64
// 	OpenPrice           *big.Int
// 	HighPrice           *big.Int
// 	LowPrice            *big.Int
// 	ClosePrice          *big.Int
// 	Volume              *big.Int
// 	CloseTime           uint64
// 	QuoteAssetVolume    *big.Int
// 	NumberOfTrades      uint32
// 	TakerBuyBaseVolume  *big.Int
// 	TakerBuyQuoteVolume *big.Int
// 	Unused              *big.Int
// 	IsClose             bool
// }

// // stringToBigInt: chuyển số thập phân thành big.Int (18 decimals)
// func stringToBigInt(s string) *big.Int {
// 	const decimals = 18
// 	s = strings.TrimSpace(s)
// 	if s == "" || s == "." {
// 		return big.NewInt(0)
// 	}
// 	parts := strings.SplitN(s, ".", 2)
// 	intPart := parts[0]
// 	fracPart := ""
// 	if len(parts) == 2 {
// 		fracPart = parts[1]
// 	}
// 	if strings.HasPrefix(intPart, "+") {
// 		intPart = intPart[1:]
// 	}
// 	neg := false
// 	if strings.HasPrefix(intPart, "-") {
// 		neg = true
// 		intPart = intPart[1:]
// 	}
// 	if len(fracPart) > decimals {
// 		fracPart = fracPart[:decimals]
// 	}
// 	if len(fracPart) < decimals {
// 		fracPart = fracPart + strings.Repeat("0", decimals-len(fracPart))
// 	}
// 	if intPart == "" {
// 		intPart = "0"
// 	}
// 	normalized := strings.TrimLeft(intPart+fracPart, "0")
// 	if normalized == "" {
// 		normalized = "0"
// 	}
// 	n, ok := new(big.Int).SetString(normalized, 10)
// 	if !ok {
// 		return big.NewInt(0)
// 	}
// 	if neg {
// 		n.Neg(n)
// 	}
// 	return n
// }

// // fetchKlinesRange: tải dữ liệu Binance trong khoảng [start, end)
// func fetchKlinesRange(symbol, interval string, start, end int64) ([][]interface{}, error) {
// 	var all [][]interface{}
// 	const limit = 1000

// 	for {
// 		url := fmt.Sprintf(
// 			"https://api.binance.com/api/v3/klines?symbol=%s&interval=%s&limit=%d&startTime=%d&endTime=%d",
// 			symbol, interval, limit, start, end,
// 		)

// 		resp, err := http.Get(url)
// 		if err != nil {
// 			return nil, fmt.Errorf("http get error: %w", err)
// 		}
// 		defer resp.Body.Close()

// 		var batch [][]interface{}
// 		if err := json.NewDecoder(resp.Body).Decode(&batch); err != nil {
// 			return nil, fmt.Errorf("decode error: %w", err)
// 		}
// 		if len(batch) == 0 {
// 			break
// 		}

// 		all = append(all, batch...)

// 		last := batch[len(batch)-1]
// 		nextStart := int64(last[6].(float64)) + 1
// 		if nextStart >= end {
// 			break
// 		}
// 		start = nextStart
// 		time.Sleep(300 * time.Millisecond) // tránh bị rate-limit
// 	}
// 	return all, nil
// }

// func main() {
// 	// --- CLI flags ---
// 	fromStr := flag.String("from", "2024-01-01 00:00:00", "Thời gian bắt đầu (UTC, format: YYYY-MM-DD HH:MM:SS)")
// 	toStr := flag.String("to", "2025-01-02 00:00:00", "Thời gian kết thúc (UTC, format: YYYY-MM-DD HH:MM:SS)")
// 	flag.Parse()

// 	layout := "2006-01-02 15:04:05"
// 	fromTime, err := time.Parse(layout, *fromStr)
// 	if err != nil {
// 		log.Fatalf("Invalid from time: %v", err)
// 	}
// 	toTime, err := time.Parse(layout, *toStr)
// 	if err != nil {
// 		log.Fatalf("Invalid to time: %v", err)
// 	}

// 	startTime := fromTime.UnixMilli()
// 	endTime := toTime.UnixMilli()

// 	fmt.Printf("Fetching klines %s %s from %s to %s...\n",
// 		SYMBOL, INTERVAL,
// 		fromTime.Format(time.RFC3339),
// 		toTime.Format(time.RFC3339),
// 	)

// 	// --- Connect RPC ---
// 	tlsConfig := &tls.Config{InsecureSkipVerify: true}
// 	transport := &http.Transport{TLSClientConfig: tlsConfig}
// 	httpClient := &http.Client{Transport: transport}
// 	rpcClient, err := rpc.DialHTTPWithClient(rpcURL, httpClient)
// 	if err != nil {
// 		log.Fatalf("Failed to create RPC client: %v", err)
// 	}
// 	client := ethclient.NewClient(rpcClient)

// 	// Private key
// 	privateKey, err := crypto.HexToECDSA(privateKeyHex)
// 	if err != nil {
// 		log.Fatal("Invalid private key:", err)
// 	}
// 	publicKey := privateKey.Public()
// 	publicKeyECDSA, _ := publicKey.(*ecdsa.PublicKey)
// 	fromAddress := crypto.PubkeyToAddress(*publicKeyECDSA)

// 	// Load ABI
// 	abiData, err := os.ReadFile(abiFilePath)
// 	if err != nil {
// 		log.Fatal("Failed to read ABI file:", err)
// 	}
// 	parsedAbi, err := abi.JSON(bytes.NewReader(abiData))
// 	if err != nil {
// 		log.Fatal("Failed to parse ABI:", err)
// 	}
// 	contract := bind.NewBoundContract(common.HexToAddress(contractAddr), parsedAbi, client, client, client)

// 	// --- Fetch Binance data ---
// 	raw, err := fetchKlinesRange(SYMBOL, INTERVAL, startTime, endTime)
// 	if err != nil {
// 		log.Fatal("fetchKlinesRange error:", err)
// 	}
// 	fmt.Println("Total klines fetched:", len(raw))

// 	// --- Push vào contract ---
// 	for _, k := range raw {
// 		record := CandleRecord{
// 			OpenTime:            uint64(k[0].(float64)),
// 			OpenPrice:           stringToBigInt(k[1].(string)),
// 			HighPrice:           stringToBigInt(k[2].(string)),
// 			LowPrice:            stringToBigInt(k[3].(string)),
// 			ClosePrice:          stringToBigInt(k[4].(string)),
// 			Volume:              stringToBigInt(k[5].(string)),
// 			CloseTime:           uint64(k[6].(float64)),
// 			QuoteAssetVolume:    stringToBigInt(k[7].(string)),
// 			NumberOfTrades:      uint32(int64(k[8].(float64))),
// 			TakerBuyBaseVolume:  stringToBigInt(k[9].(string)),
// 			TakerBuyQuoteVolume: stringToBigInt(k[10].(string)),
// 			Unused:              stringToBigInt(k[11].(string)),
// 			IsClose:             true,
// 		}

// 		nonce, err := client.PendingNonceAt(context.Background(), fromAddress)
// 		if err != nil {
// 			log.Printf("⚠️ PendingNonceAt error: %v", err)
// 			continue
// 		}
// 		gasPrice, err := client.SuggestGasPrice(context.Background())
// 		if err != nil {
// 			log.Printf("⚠️ SuggestGasPrice error: %v", err)
// 			continue
// 		}

// 		auth, err := bind.NewKeyedTransactorWithChainID(privateKey, big.NewInt(991)) // ChainID của mạng bạn
// 		if err != nil {
// 			log.Printf("⚠️ NewKeyedTransactorWithChainID error: %v", err)
// 			continue
// 		}
// 		auth.Nonce = big.NewInt(int64(nonce))
// 		auth.Value = big.NewInt(0)
// 		auth.GasLimit = uint64(5_000_000)
// 		auth.GasPrice = gasPrice

// 		tx, err := contract.Transact(auth, "createCandle", SYMBOL, INTERVAL, record)
// 		if err != nil {
// 			log.Printf("⚠️ Contract Error: %v", err)
// 			continue
// 		}
// 		fmt.Println("Tx sent:", tx.Hash().Hex())
// 		_, err = bind.WaitMined(context.Background(), client, tx)
// 		if err != nil {
// 			log.Printf("⚠️ WaitMined error: %v", err)
// 			continue
// 		}
// 		fmt.Println("✅ Confirmed")
// 	}
// }

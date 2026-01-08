package main

// import (
// 	"bytes"
// 	"context"
// 	"crypto/ecdsa"
// 	"crypto/tls"
// 	"encoding/json"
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
// 	privateKeyHex = "81fbc6a7028b4f4b1d2b8740a486040fe550818e4311c721763be10b5a59ae55" // vi 22k
// 	rpcURL        = "https://rpc-proxy-sequoia.iqnb.com:8446"
// 	// contractAddr = "0xeb228FBA0675b9Fad13B5752D23cd635A328ae67"
// 	contractAddr = "0x0c2dce62F8b53E6217EAffa8D76E0169601f6078"

// 	abiFilePath = "../abi/CandleFactoryAbi.json"
// 	SYMBOL      = "BTCUSDT"
// 	INTERVAL    = "1m"
// 	LIMIT       = "800"
// )

// var binanceURL = fmt.Sprintf("https://api.binance.com/api/v3/klines?symbol=%s&interval=%s&limit=%s", SYMBOL, INTERVAL, LIMIT)

// // CandleRecord struct phù hợp với smart contract
// type CandleRecord struct {
// 	OpenTime            uint64   // uint64
// 	OpenPrice           *big.Int // uint
// 	HighPrice           *big.Int // uint
// 	LowPrice            *big.Int // uint
// 	ClosePrice          *big.Int // uint
// 	Volume              *big.Int // uint
// 	CloseTime           uint64   // uint64
// 	QuoteAssetVolume    *big.Int // uint
// 	NumberOfTrades      uint32   // uint32
// 	TakerBuyBaseVolume  *big.Int // uint
// 	TakerBuyQuoteVolume *big.Int // uint
// 	Unused              *big.Int // uint
// 	IsClose             bool     // bool
// }

// // stringToBigInt: chuẩn hoá chuỗi thập phân về số nguyên với 18 decimals (chuẩn ERC20).
// // Ví dụ "113191.08" -> 113191080000000000000000
// func stringToBigInt(s string) *big.Int {
// 	const decimals = 18

// 	// Trim spaces
// 	s = strings.TrimSpace(s)
// 	if s == "" || s == "." {
// 		return big.NewInt(0)
// 	}

// 	// Tách phần nguyên/thập phân
// 	parts := strings.SplitN(s, ".", 2)
// 	intPart := parts[0]
// 	fracPart := ""
// 	if len(parts) == 2 {
// 		fracPart = parts[1]
// 	}

// 	// Loại bỏ dấu '+' ở đầu (nếu có)
// 	if strings.HasPrefix(intPart, "+") {
// 		intPart = intPart[1:]
// 	}

// 	// Xử lý dấu âm nếu cần (thường price/volume không âm; để an toàn vẫn hỗ trợ)
// 	neg := false
// 	if strings.HasPrefix(intPart, "-") {
// 		neg = true
// 		intPart = intPart[1:]
// 	}

// 	// Nếu phần thập phân dài hơn 18 → cắt bớt (floor)
// 	if len(fracPart) > decimals {
// 		fracPart = fracPart[:decimals]
// 	}
// 	// Pad thêm 0 cho đủ 18
// 	if len(fracPart) < decimals {
// 		fracPart = fracPart + strings.Repeat("0", decimals-len(fracPart))
// 	}

// 	// Nếu phần nguyên rỗng (ví dụ ".123") → coi là "0"
// 	if intPart == "" {
// 		intPart = "0"
// 	}

// 	normalized := intPart + fracPart
// 	// Xoá leading zeros
// 	normalized = strings.TrimLeft(normalized, "0")
// 	if normalized == "" {
// 		normalized = "0"
// 	}

// 	n, ok := new(big.Int).SetString(normalized, 10)
// 	if !ok {
// 		log.Printf("Failed to convert string to big.Int: %q", s)
// 		return big.NewInt(0)
// 	}
// 	if neg {
// 		n.Neg(n)
// 	}
// 	return n
// }

// func main() {
// 	// Kết nối RPC (skip verify TLS theo code gốc)
// 	tlsConfig := &tls.Config{
// 		InsecureSkipVerify: true, // ⚠️ Không an toàn, chỉ dùng khi tin tưởng endpoint RPC
// 	}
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

// 	// Read ABI
// 	abiData, err := os.ReadFile(abiFilePath)
// 	if err != nil {
// 		log.Fatal("Failed to read ABI file:", err)
// 	}
// 	parsedAbi, err := abi.JSON(bytes.NewReader(abiData))
// 	if err != nil {
// 		log.Fatal("Failed to parse ABI:", err)
// 	}

// 	// Contract binding
// 	contract := bind.NewBoundContract(common.HexToAddress(contractAddr), parsedAbi, client, client, client)

// 	// Load Binance data
// 	resp, err := http.Get(binanceURL)
// 	if err != nil {
// 		log.Fatal("Failed to get Binance data:", err)
// 	}
// 	defer resp.Body.Close()

// 	var raw [][]interface{}
// 	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
// 		log.Fatal("Failed to decode Binance response:", err)
// 	}
// 	fmt.Println("Fetched klines:", len(raw))

// 	for _, k := range raw {
// 		// Lưu ý: Binance trả timestamp bằng milliseconds, contract của bạn cũng đang dùng ms -> giữ nguyên
// 		record := CandleRecord{
// 			OpenTime:            uint64(k[0].(float64)),
// 			OpenPrice:           stringToBigInt(k[1].(string)),
// 			HighPrice:           stringToBigInt(k[2].(string)),
// 			LowPrice:            stringToBigInt(k[3].(string)),
// 			ClosePrice:          stringToBigInt(k[4].(string)),
// 			Volume:              stringToBigInt(k[5].(string)),
// 			CloseTime:           uint64(k[6].(float64)),
// 			QuoteAssetVolume:    stringToBigInt(k[7].(string)),
// 			NumberOfTrades:      uint32(int64(k[8].(float64))), // cast an toàn hơn
// 			TakerBuyBaseVolume:  stringToBigInt(k[9].(string)),
// 			TakerBuyQuoteVolume: stringToBigInt(k[10].(string)),
// 			Unused:              stringToBigInt(k[11].(string)),
// 			IsClose:             true,
// 		}

// 		// Prepare tx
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

// 		auth, err := bind.NewKeyedTransactorWithChainID(privateKey, big.NewInt(991)) // sửa đúng ChainID của mạng bạn
// 		if err != nil {
// 			log.Printf("⚠️ NewKeyedTransactorWithChainID error: %v", err)
// 			continue
// 		}
// 		auth.Nonce = big.NewInt(int64(nonce))
// 		auth.Value = big.NewInt(0)
// 		auth.GasLimit = uint64(50_000_000)
// 		auth.GasPrice = gasPrice

// 		start := time.Now()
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
// 		fmt.Printf("✅ Confirmed in %.2fs\n", time.Since(start).Seconds())
// 	}
// }

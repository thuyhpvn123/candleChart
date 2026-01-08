package main

// import (
// 	"bytes"
// 	"context"
// 	"crypto/ecdsa"
// 	"crypto/tls"
// 	"encoding/json"
// 	"fmt"
// 	"log"
// 	"math"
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
// 	"github.com/gorilla/websocket"
// )

// const (
// 	privateKeyHex = "81fbc6a7028b4f4b1d2b8740a486040fe550818e4311c721763be10b5a59ae55"
// 	rpcURL        = "https://rpc-proxy-sequoia.iqnb.com:8446"
// 	contractAddr  = "0xc53FFe7c3Fb3F91c57485A67fd4Ee47E37D00aE8"
// 	abiFilePath   = "../abi/CandleFactoryAbi.json"

// 	SYMBOL   = "BTCUSDT"
// 	INTERVAL = "1m"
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

// type KlineMessage struct {
// 	E string `json:"e"` // event type
// 	Ev int64  `json:"E"`
// 	S  string `json:"s"`
// 	K  struct {
// 		T  int64  `json:"t"` // open time
// 		TEnd int64 `json:"T"` // close time
// 		Sym string `json:"s"`
// 		I   string `json:"i"` // interval
// 		F   int64  `json:"f"` // first trade ID
// 		L   int64  `json:"L"` // last trade ID
// 		O   string `json:"o"`
// 		C   string `json:"c"`
// 		H   string `json:"h"`
// 		Lw  string `json:"l"`
// 		V   string `json:"v"`
// 		N   int64  `json:"n"` // number of trades
// 		X   bool   `json:"x"` // is closed
// 		Q   string `json:"q"`
// 		Vb  string `json:"V"`
// 		Qb  string `json:"Q"`
// 		B   string `json:"B"`
// 	} `json:"k"`
// }

// func stringToBigInt(s string) *big.Int {
// 	const decimals = 18
// 	s = strings.ReplaceAll(s, ".", "")
// 	n, ok := new(big.Int).SetString(s, 10)
// 	if !ok {
// 		log.Printf("Failed to convert string to big.Int: %s", s)
// 		return big.NewInt(0)
// 	}
// 	return new(big.Int).Mul(n, big.NewInt(int64(math.Pow10(decimals-10))))
// }

// func main() {
// 	// Kết nối RPC Ethereum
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
// 	publicKey := privateKey.Public().(*ecdsa.PublicKey)
// 	fromAddress := crypto.PubkeyToAddress(*publicKey)
// 	log.Println("Using address:", fromAddress.Hex())

// 	// ABI
// 	abiData, err := os.ReadFile(abiFilePath)
// 	if err != nil {
// 		log.Fatal("Failed to read ABI file:", err)
// 	}
// 	parsedAbi, err := abi.JSON(bytes.NewReader(abiData))
// 	if err != nil {
// 		log.Fatal("Failed to parse ABI:", err)
// 	}
// 	contract := bind.NewBoundContract(common.HexToAddress(contractAddr), parsedAbi, client, client, client)

// 	// Kết nối WebSocket Binance
// 	wsURL := fmt.Sprintf("wss://stream.binance.com:9443/ws/%s@kline_%s", strings.ToLower(SYMBOL), INTERVAL)
// 	c, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
// 	if err != nil {
// 		log.Fatal("WS connect error:", err)
// 	}
// 	defer c.Close()
// 	log.Println("Connected to Binance WS:", wsURL)

// 	// Lắng nghe tin nhắn WS
// 	for {
// 		_, msg, err := c.ReadMessage()
// 		if err != nil {
// 			log.Println("WS read error:", err)
// 			time.Sleep(2 * time.Second)
// 			continue
// 		}

// 		var kmsg KlineMessage
// 		if err := json.Unmarshal(msg, &kmsg); err != nil {
// 			log.Println("WS unmarshal error:", err)
// 			continue
// 		}

// 		// Chỉ gửi khi nến đã đóng (X = true)
// 		if !kmsg.K.X {
// 			continue
// 		}

// 		record := CandleRecord{
// 			OpenTime:            uint64(kmsg.K.T),
// 			OpenPrice:           stringToBigInt(kmsg.K.O),
// 			HighPrice:           stringToBigInt(kmsg.K.H),
// 			LowPrice:            stringToBigInt(kmsg.K.Lw),
// 			ClosePrice:          stringToBigInt(kmsg.K.C),
// 			Volume:              stringToBigInt(kmsg.K.V),
// 			CloseTime:           uint64(kmsg.K.TEnd),
// 			QuoteAssetVolume:    stringToBigInt(kmsg.K.Q),
// 			NumberOfTrades:      uint32(kmsg.K.N),
// 			TakerBuyBaseVolume:  stringToBigInt(kmsg.K.Vb),
// 			TakerBuyQuoteVolume: stringToBigInt(kmsg.K.Qb),
// 			Unused:              big.NewInt(0),
// 			IsClose:             true,
// 		}

// 		// Gửi transaction
// 		nonce, _ := client.PendingNonceAt(context.Background(), fromAddress)
// 		gasPrice, _ := client.SuggestGasPrice(context.Background())
// 		auth, _ := bind.NewKeyedTransactorWithChainID(privateKey, big.NewInt(991))
// 		auth.Nonce = big.NewInt(int64(nonce))
// 		auth.Value = big.NewInt(0)
// 		auth.GasLimit = uint64(5000000)
// 		auth.GasPrice = gasPrice

// 		start := time.Now()
// 		tx, err := contract.Transact(auth, "createCandle", SYMBOL, INTERVAL, record)
// 		if err != nil {
// 			log.Printf("⚠️ Contract Error: %v", err)
// 			continue
// 		}
// 		log.Println("Tx sent:", tx.Hash().Hex())
// 		bind.WaitMined(context.Background(), client, tx)
// 		log.Printf("✅ Confirmed in %.2fs\n", time.Since(start).Seconds())
// 	}
// }

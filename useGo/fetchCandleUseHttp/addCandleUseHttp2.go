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
// 	contractAddr  = "0x89B1C44B940A7f4865F0914e8a0fE2A28201DEE7"
// 	abiFilePath   = "../abi/CandleFactoryAbi.json"

// 	INTERVAL = "1m"
// )

// // --- JSON struct cho file exchangeInfo ---
// type ExchangeInfo struct {
// 	Symbols []struct {
// 		Symbol string `json:"symbol"`
// 		Status string `json:"status"`
// 	} `json:"symbols"`
// }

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
// 	E string `json:"e"`
// 	Ev int64  `json:"E"`
// 	S  string `json:"s"`
// 	K  struct {
// 		T    int64  `json:"t"`
// 		TEnd int64  `json:"T"`
// 		Sym  string `json:"s"`
// 		I    string `json:"i"`
// 		F    int64  `json:"f"`
// 		L    int64  `json:"L"`
// 		O    string `json:"o"`
// 		C    string `json:"c"`
// 		H    string `json:"h"`
// 		Lw   string `json:"l"`
// 		V    string `json:"v"`
// 		N    int64  `json:"n"`
// 		X    bool   `json:"x"`
// 		Q    string `json:"q"`
// 		Vb   string `json:"V"`
// 		Qb   string `json:"Q"`
// 		B    string `json:"B"`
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

// // channel để gửi request tx về 1 worker duy nhất
// var txCh = make(chan struct {
// 	Symbol string
// 	Record CandleRecord
// }, 1000)

// func main() {
// 	// --- đọc danh sách symbol từ file ---
// 	data, err := os.ReadFile("exchangeInfo.json")
// 	if err != nil {
// 		log.Fatal("Failed to read JSON:", err)
// 	}

// 	var info ExchangeInfo
// 	if err := json.Unmarshal(data, &info); err != nil {
// 		log.Fatal("Failed to parse JSON:", err)
// 	}

// 	// lọc chỉ lấy những symbol đang TRADING
// 	var symbols []string
// 	for _, s := range info.Symbols {
// 		if s.Status == "TRADING" {
// 			symbols = append(symbols, s.Symbol)
// 		}
// 	}
// 	log.Println("Danh sách SYMBOL:", symbols)

// 	// --- Kết nối Ethereum ---
// 	tlsConfig := &tls.Config{InsecureSkipVerify: true}
// 	transport := &http.Transport{TLSClientConfig: tlsConfig}
// 	httpClient := &http.Client{Transport: transport}
// 	rpcClient, err := rpc.DialHTTPWithClient(rpcURL, httpClient)
// 	if err != nil {
// 		log.Fatalf("Failed to create RPC client: %v", err)
// 	}
// 	client := ethclient.NewClient(rpcClient)

// 	privateKey, _ := crypto.HexToECDSA(privateKeyHex)
// 	publicKey := privateKey.Public().(*ecdsa.PublicKey)
// 	fromAddress := crypto.PubkeyToAddress(*publicKey)
// 	log.Println("Using address:", fromAddress.Hex())

// 	abiData, _ := os.ReadFile(abiFilePath)
// 	parsedAbi, _ := abi.JSON(bytes.NewReader(abiData))
// 	contract := bind.NewBoundContract(common.HexToAddress(contractAddr), parsedAbi, client, client, client)

// 	// start 1 worker duy nhất gửi tx
// 	go txWorker(client, contract, privateKey, fromAddress)

// 	// start goroutine cho từng symbol để lắng nghe WS
// 	for _, symbol := range symbols {
// 		go listenSymbol(symbol)
// 	}

// 	select {} // block mãi
// }

// func listenSymbol(symbol string) {
// 	wsURL := fmt.Sprintf("wss://stream.binance.com:9443/ws/%s@kline_%s", strings.ToLower(symbol), INTERVAL)
// 	c, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
// 	if err != nil {
// 		log.Printf("[%s] WS connect error: %v", symbol, err)
// 		return
// 	}
// 	defer c.Close()
// 	log.Printf("[%s] Connected", symbol)

// 	for {
// 		_, msg, err := c.ReadMessage()
// 		if err != nil {
// 			log.Printf("[%s] WS read error: %v", symbol, err)
// 			time.Sleep(2 * time.Second)
// 			continue
// 		}
// 		var kmsg KlineMessage
// 		if err := json.Unmarshal(msg, &kmsg); err != nil {
// 			continue
// 		}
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
// 		// push vào channel
// 		txCh <- struct {
// 			Symbol string
// 			Record CandleRecord
// 		}{Symbol: symbol, Record: record}
// 	}
// }

// // worker duy nhất gửi transaction
// func txWorker(client *ethclient.Client, contract *bind.BoundContract, privateKey *ecdsa.PrivateKey, from common.Address) {
// 	chainID := big.NewInt(991)
// 	nonce, _ := client.PendingNonceAt(context.Background(), from)

// 	for txReq := range txCh {
// 		gasPrice, _ := client.SuggestGasPrice(context.Background())
// 		auth, _ := bind.NewKeyedTransactorWithChainID(privateKey, chainID)
// 		auth.Nonce = big.NewInt(int64(nonce))
// 		auth.Value = big.NewInt(0)
// 		auth.GasLimit = uint64(5000000)
// 		auth.GasPrice = gasPrice

// 		start := time.Now()
// 		tx, err := contract.Transact(auth, "createCandle", txReq.Symbol, INTERVAL, txReq.Record)
// 		if err != nil {
// 			log.Printf("[%s] ⚠️ Tx error: %v", txReq.Symbol, err)
// 			continue
// 		}
// 		log.Printf("[%s] Tx sent: %s", txReq.Symbol, tx.Hash().Hex())

// 		// chờ confirm rồi mới tăng nonce
// 		bind.WaitMined(context.Background(), client, tx)
// 		nonce++
// 		log.Printf("[%s] ✅ Confirmed in %.2fs", txReq.Symbol, time.Since(start).Seconds())
// 	}
// }

package main

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"encoding/json"
	"log"
	"math"
	"math/big"
	"os"
	"os/signal"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/gorilla/websocket"
)

const (
	// privateKeyHex = "81fbc6a7028b4f4b1d2b8740a486040fe550818e4311c721763be10b5a59ae55"
	privateKeyHex = "81fbc6a7028b4f4b1d2b8740a486040fe550818e4311c721763be10b5a59ae55"
	// rpcURL             = "ws://192.168.1.99:8545"
	rpcURL = "wss://rpc-proxy-sequoia.iqnb.com:8446"
	// rpcURL = "https://bsc-testnet.publicnode.com"

	contractCandleAddr = "0xc53FFe7c3Fb3F91c57485A67fd4Ee47E37D00aE8"
	abiCandleFile      = "./abi/CandleFactoryAbi.json"
	SYMBOL             = "BTCUSDT"
	INTERVAL           = "1m"
	binanceWSURL       = "wss://stream.binance.com:9443/ws/btcusdt@kline_1m"
)

// CandleRecord matches the smart contract struct
type CandleRecord struct {
	OpenTime            uint64   // uint64
	OpenPrice           *big.Int // uint
	HighPrice           *big.Int // uint
	LowPrice            *big.Int // uint
	ClosePrice          *big.Int // uint
	Volume              *big.Int // uint
	CloseTime           uint64   // uint64
	QuoteAssetVolume    *big.Int // uint
	NumberOfTrades      uint32   // uint32
	TakerBuyBaseVolume  *big.Int // uint
	TakerBuyQuoteVolume *big.Int // uint
	Unused              *big.Int // uint
	IsClose             bool     // bool
}

type KlineData struct {
	Timestamp    uint64 `json:"t"` // openTime
	Symbol       string `json:"s"`
	Interval     string `json:"i"`
	FirstTradeId int64  `json:"f"`
	LastTradeId  int64  `json:"L"`
	Open         string `json:"o"`
	High         string `json:"h"`
	Low          string `json:"l"`
	Close        string `json:"c"`
	Volume       string `json:"v"`
	CloseTime    uint64 `json:"T"`
	QuoteVolume  string `json:"q"`
	Trades       uint32 `json:"n"`
	TakerBase    string `json:"V"`
	TakerQuote   string `json:"Q"`
	Ignore       string `json:"B"`
	X            bool   `json:"x"` // Kline closed flag
}

type BinanceMessage struct {
	EventType string    `json:"e"`
	EventTime uint64    `json:"E"`
	Symbol    string    `json:"s"`
	Kline     KlineData `json:"k"`
}

// stringToBigInt converts a decimal string to big.Int, scaling to 18 decimals
func stringToBigInt(s string) *big.Int {
	// Assume 8 decimal places for USDT, scale to 18 decimals
	const decimals = 18
	// Remove decimal point if present
	s = strings.ReplaceAll(s, ".", "")
	// Convert to big.Int
	n, ok := new(big.Int).SetString(s, 10)
	if !ok {
		log.Printf("Failed to convert string to big.Int: %s", s)
		return big.NewInt(0)
	}
	// Scale to 18 decimals by multiplying by 10^(18-8)
	return new(big.Int).Mul(n, big.NewInt(int64(math.Pow10(decimals-10))))
}

func main() {
	// Connect Ethereum client
	client, err := ethclient.Dial(rpcURL)
	if err != nil {
		log.Fatalf("Failed to connect Ethereum client: %v", err)
	}

	// Load private key
	privateKey, err := crypto.HexToECDSA(privateKeyHex)
	if err != nil {
		log.Fatalf("Invalid private key: %v", err)
	}
	publicKey := privateKey.Public()
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		log.Fatal("Cannot assert public key type")
	}
	fromAddress := crypto.PubkeyToAddress(*publicKeyECDSA)

	// Read and parse Candle ABI
	abiCandleBytes, err := os.ReadFile(abiCandleFile)
	if err != nil {
		log.Fatalf("Failed to read Candle ABI file: %v", err)
	}
	parsedAbiCandle, err := abi.JSON(bytes.NewReader(abiCandleBytes))
	if err != nil {
		log.Fatalf("Failed to parse Candle ABI: %v", err)
	}

	// Create contract bindings
	contractCandleAddress := common.HexToAddress(contractCandleAddr)
	candleContract := bind.NewBoundContract(contractCandleAddress, parsedAbiCandle, client, client, client)

	// Verify contract existence
	code, err := client.CodeAt(context.Background(), contractCandleAddress, nil)
	if err != nil {
		log.Fatalf("Failed to get contract code: %v", err)
	}
	if len(code) == 0 {
		log.Fatalf("No contract code at address %s", contractCandleAddr)
	}
	log.Printf("Contract exists at %s with %d bytes of code", contractCandleAddr, len(code))

	// Connect Binance WebSocket
	wsConn, _, err := websocket.DefaultDialer.Dial(binanceWSURL, nil)
	if err != nil {
		log.Fatalf("Failed to connect to Binance WebSocket: %v", err)
	}
	defer wsConn.Close()
	log.Println("Connected to Binance WebSocket")

	// Check balance
	balance, err := client.BalanceAt(context.Background(), fromAddress, nil)
	if err != nil {
		log.Fatalf("Failed to get balance: %v", err)
	}
	log.Printf("Balance: %s wei", balance.String())

	// Graceful shutdown
	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt)

	for {
		select {
		case <-interrupt:
			log.Println("Interrupt signal received, closing connection...")
			wsConn.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""))
			return
		default:
			_, message, err := wsConn.ReadMessage()
			if err != nil {
				log.Printf("WebSocket read error: %v", err)
				return
			}

			var msg BinanceMessage
			err = json.Unmarshal(message, &msg)
			if err != nil {
				log.Printf("JSON unmarshal error: %v", err)
				continue
			}

			// Compose the record struct for contract call
			record := CandleRecord{
				OpenTime:            msg.Kline.Timestamp,
				OpenPrice:           stringToBigInt(msg.Kline.Open),
				HighPrice:           stringToBigInt(msg.Kline.High),
				LowPrice:            stringToBigInt(msg.Kline.Low),
				ClosePrice:          stringToBigInt(msg.Kline.Close),
				Volume:              stringToBigInt(msg.Kline.Volume),
				CloseTime:           msg.Kline.CloseTime,
				QuoteAssetVolume:    stringToBigInt(msg.Kline.QuoteVolume),
				NumberOfTrades:      msg.Kline.Trades,
				TakerBuyBaseVolume:  stringToBigInt(msg.Kline.TakerBase),
				TakerBuyQuoteVolume: stringToBigInt(msg.Kline.TakerQuote),
				Unused:              stringToBigInt(msg.Kline.Ignore),
				IsClose:             msg.Kline.X,
			}

			go func(rec CandleRecord) {
				nonce, err := client.PendingNonceAt(context.Background(), fromAddress)
				if err != nil {
					log.Printf("Failed to get nonce: %v", err)
					return
				}
				gasPrice, err := client.SuggestGasPrice(context.Background())
				if err != nil {
					log.Printf("Failed to get gas price: %v", err)
					return
				}

				auth, err := bind.NewKeyedTransactorWithChainID(privateKey, big.NewInt(991))
				if err != nil {
					log.Printf("Failed to create transactor: %v", err)
					return
				}
				auth.Nonce = big.NewInt(int64(nonce))
				auth.Value = big.NewInt(0)
				auth.GasLimit = uint64(50000000)
				auth.GasPrice = gasPrice

				start := time.Now()
				tx, err := candleContract.Transact(auth, "createCandle", SYMBOL, INTERVAL, rec)
				if err != nil {
					log.Printf("Failed to send tx: %v", err)
					return
				}
				log.Printf("Tx sent: %s", tx.Hash().Hex())

				// Wait for transaction to be mined
				_, err = bind.WaitMined(context.Background(), client, tx)
				if err != nil {
					log.Printf("Error waiting for tx mining: %v", err)
					return
				}
				log.Printf("Tx mined in %.2fs", time.Since(start).Seconds())
			}(record)
		}
	}
}

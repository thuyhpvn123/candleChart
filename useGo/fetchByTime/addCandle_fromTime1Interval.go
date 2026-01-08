package main

// import (
// 	// "bufio"
// 	"bytes"
// 	"context"
// 	"crypto/ecdsa"
// 	"crypto/tls"
// 	"encoding/json"
// 	"errors"
// 	"flag"
// 	"fmt"
// 	"log"
// 	"regexp"
// 	// "unicode"
// 	"math/big"
// 	"net/http"
// 	"os"
// 	"strconv"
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
// 	privateKeyHex = "81fbc6a7028b4f4b1d2b8740a486040fe550818e4311c721763be10b5a59ae55"
// 	rpcURL        = "https://rpc-proxy-sequoia.iqnb.com:8446"
// 	contractAddr  = "0x3688f9DDe7b60F48a2A3866776E9Fe2c92F127c6"
// 	abiFilePath   = "../abi/CandleFactoryAbi.json"
// 	binanceAPIURL = "https://api.binance.com/api/v3/klines"
// )

// // Danh sách INTERVAL hợp lệ Binance
// var INTERVALS = []string{
// 	"1s", "1m", "3m", "5m", "15m", "30m",
// 	"1h", "2h", "4h", "6h", "12h",
// 	"1d", "2d", "3d", "5d",
// 	"1w", "1M", "3M",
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

// // Binance API response structure
// type BinanceKline []interface{}

// // SymbolPair biểu diễn 1 dòng hợp lệ trong file
// type SymbolPair struct {
// 	Raw      string // ví dụ: "BTC/USDT"
// 	Base     string // "BTC"
// 	Quote    string // "USDT"
// 	Combined string // "BTCUSDT" (không có '/')
// }

// // ParseSymbolFile đọc file và trả về danh sách SymbolPair + danh sách Combined (không '/')
// func ParseSymbolFile(path string) ([]SymbolPair, []string, error) {
// 	b, err := os.ReadFile(path)
// 	if err != nil {
// 		return nil, nil, err
// 	}
// 	content := string(b)

// 	// Loại bỏ comment dạng //... hoặc #... ở cuối dòng
// 	// và chuẩn hóa về dòng đơn
// 	lines := normalizeAndStripComments(content)

// 	// Tách theo dấu phẩy hoặc xuống dòng
// 	tokens := splitByCommaOrNewline(lines)

// 	var pairs []SymbolPair
// 	seen := make(map[string]bool) // để tránh trùng lặp theo Combined

// 	for _, t := range tokens {
// 		t = strings.TrimSpace(t)
// 		if t == "" {
// 			continue
// 		}
// 		base, quote, err := parseOne(t)
// 		if err != nil {
// 			return nil, nil, fmt.Errorf("entry '%s' không hợp lệ: %w", t, err)
// 		}
// 		combined := base + quote
// 		if seen[combined] {
// 			continue
// 		}
// 		seen[combined] = true
// 		pairs = append(pairs, SymbolPair{
// 			Raw:      base + "/" + quote,
// 			Base:     base,
// 			Quote:    quote,
// 			Combined: combined,
// 		})
// 	}

// 	// Tạo slice các symbol không có '/'
// 	symbols := make([]string, 0, len(pairs))
// 	for _, p := range pairs {
// 		symbols = append(symbols, p.Combined)
// 	}

// 	return pairs, symbols, nil
// }

// func parseOne(raw string) (string, string, error) {
// 	var base, quote string
// 	if strings.Contains(raw, "/") {
// 		parts := strings.SplitN(raw, "/", 2)
// 		if len(parts) != 2 {
// 			return "", "", errors.New("không tách được BASE/QUOTE")
// 		}
// 		base = strings.TrimSpace(parts[0])
// 		quote = strings.TrimSpace(parts[1])
// 	} else {
// 		fields := strings.Fields(raw)
// 		if len(fields) != 2 {
// 			return "", "", errors.New("thiếu '/' và cũng không đủ 2 trường")
// 		}
// 		base, quote = fields[0], fields[1]
// 	}

// 	// Viết hoa để đồng nhất
// 	base = strings.ToUpper(base)
// 	quote = strings.ToUpper(quote)

// 	// Validate (chỉ chấp nhận chữ, số, gạch dưới, gạch ngang)
// 	valid := regexp.MustCompile(`^[A-Z0-9_\-\.]+$`)
// 	if !valid.MatchString(base) || !valid.MatchString(quote) {
// 		return "", "", errors.New("ký tự không hợp lệ trong base/quote")
// 	}
// 	return base, quote, nil
// }

// func splitByCommaOrNewline(s string) []string {
// 	// Tách bởi , hoặc \n
// 	f := func(r rune) bool {
// 		return r == ',' || r == '\n' || r == '\r'
// 	}
// 	return strings.FieldsFunc(s, f)
// }

// func normalizeAndStripComments(s string) string {
// 	out := make([]string, 0, 64)
// 	for _, line := range strings.Split(s, "\n") {
// 		// bỏ BOM, trim
// 		line = strings.TrimSpace(strings.TrimPrefix(line, "\uFEFF"))
// 		// cắt comment // hoặc #
// 		if i := strings.Index(line, "//"); i >= 0 {
// 			line = line[:i]
// 		}
// 		if i := strings.Index(line, "#"); i >= 0 {
// 			line = line[:i]
// 		}
// 		out = append(out, strings.TrimSpace(line))
// 	}
// 	return strings.Join(out, "\n")
// }

// // stringToBigInt: chuẩn hoá chuỗi thập phân về số nguyên với 18 decimals (chuẩn ERC20).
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

// 	// Xử lý dấu âm nếu cần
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

// // channel để gửi request tx về 1 worker duy nhất
// var txCh = make(chan struct {
// 	Symbol     string
// 	BaseToken  string
// 	QuoteToken string
// 	Record     CandleRecord
// 	Interval   string
// }, 1000)

// // parseTimeString chuyển đổi string thời gian thành Unix timestamp (milliseconds)
// func parseTimeString(timeStr string) (int64, error) {
// 	// Thử parse với các format phổ biến
// 	formats := []string{
// 		"2006-01-02 15:04:05",
// 		"2006-01-02T15:04:05",
// 		"2006-01-02 15:04",
// 		"2006-01-02T15:04",
// 		"2006-01-02",
// 		"01/02/2006 15:04:05",
// 		"01/02/2006 15:04",
// 		"01/02/2006",
// 	}

// 	for _, format := range formats {
// 		if t, err := time.Parse(format, timeStr); err == nil {
// 			return t.UnixMilli(), nil
// 		}
// 	}

// 	// Thử parse Unix timestamp
// 	if timestamp, err := strconv.ParseInt(timeStr, 10, 64); err == nil {
// 		// Nếu là seconds, chuyển thành milliseconds
// 		if timestamp < 1e10 {
// 			timestamp *= 1000
// 		}
// 		return timestamp, nil
// 	}

// 	return 0, fmt.Errorf("không thể parse thời gian: %s", timeStr)
// }

// // fetchHistoricalData lấy dữ liệu lịch sử từ Binance API
// func fetchHistoricalData(symbol, interval string, startTime, endTime int64) ([]BinanceKline, error) {
// 	url := fmt.Sprintf("%s?symbol=%s&interval=%s&startTime=%d&endTime=%d&limit=1000",
// 		binanceAPIURL, symbol, interval, startTime, endTime)

// 	resp, err := http.Get(url)
// 	if err != nil {
// 		return nil, fmt.Errorf("lỗi HTTP request: %v", err)
// 	}
// 	defer resp.Body.Close()

// 	if resp.StatusCode != 200 {
// 		return nil, fmt.Errorf("API trả về status code: %d", resp.StatusCode)
// 	}

// 	var klines []BinanceKline
// 	if err := json.NewDecoder(resp.Body).Decode(&klines); err != nil {
// 		return nil, fmt.Errorf("lỗi decode JSON: %v", err)
// 	}

// 	return klines, nil
// }

// // convertBinanceKlineToCandleRecord chuyển đổi dữ liệu Binance thành CandleRecord
// func convertBinanceKlineToCandleRecord(kline BinanceKline) CandleRecord {
// 	// Binance kline format:
// 	// [0] Open time, [1] Open, [2] High, [3] Low, [4] Close, [5] Volume,
// 	// [6] Close time, [7] Quote asset volume, [8] Number of trades,
// 	// [9] Taker buy base volume, [10] Taker buy quote volume, [11] Ignore
	
// 	getInt64 := func(i int) int64 {
// 		if f, ok := kline[i].(float64); ok {
// 			return int64(f)
// 		}
// 		return 0
// 	}
	
// 	getString := func(i int) string {
// 		if s, ok := kline[i].(string); ok {
// 			return s
// 		}
// 		return "0"
// 	}

// 	return CandleRecord{
// 		OpenTime:            uint64(getInt64(0)),
// 		OpenPrice:           stringToBigInt(getString(1)),
// 		HighPrice:           stringToBigInt(getString(2)),
// 		LowPrice:            stringToBigInt(getString(3)),
// 		ClosePrice:          stringToBigInt(getString(4)),
// 		Volume:              stringToBigInt(getString(5)),
// 		CloseTime:           uint64(getInt64(6)),
// 		QuoteAssetVolume:    stringToBigInt(getString(7)),
// 		NumberOfTrades:      uint32(getInt64(8)),
// 		TakerBuyBaseVolume:  stringToBigInt(getString(9)),
// 		TakerBuyQuoteVolume: stringToBigInt(getString(10)),
// 		Unused:              big.NewInt(0),
// 		IsClose:             true,
// 	}
// }

// func main() {
// 	// Command line flags
// 	var (
// 		filePath  = flag.String("file", "list.txt", "Đường dẫn file chứa danh sách symbol")
// 		fromTime  = flag.String("from", "", "Thời gian bắt đầu (VD: '2024-01-01 00:00:00' hoặc Unix timestamp)")
// 		toTime    = flag.String("to", "", "Thời gian kết thúc (VD: '2024-01-02 00:00:00' hoặc Unix timestamp)")
// 		interval  = flag.String("interval", "1h", "Khoảng thời gian candlestick (1m, 5m, 1h, 1d, etc.)")
// 	)
// 	flag.Parse()

// 	// Kiểm tra tham số bắt buộc
// 	if *fromTime == "" || *toTime == "" {
// 		fmt.Fprintf(os.Stderr, "Lỗi: Vui lòng cung cấp thời gian bắt đầu và kết thúc\n")
// 		fmt.Fprintf(os.Stderr, "Sử dụng: %s -from '2024-01-01 00:00:00' -to '2024-01-02 00:00:00' -interval 1h\n", os.Args[0])
// 		os.Exit(1)
// 	}

// 	// Parse thời gian
// 	startTime, err := parseTimeString(*fromTime)
// 	if err != nil {
// 		fmt.Fprintf(os.Stderr, "Lỗi parse thời gian bắt đầu: %v\n", err)
// 		os.Exit(1)
// 	}

// 	endTime, err := parseTimeString(*toTime)
// 	if err != nil {
// 		fmt.Fprintf(os.Stderr, "Lỗi parse thời gian kết thúc: %v\n", err)
// 		os.Exit(1)
// 	}

// 	if startTime >= endTime {
// 		fmt.Fprintf(os.Stderr, "Lỗi: Thời gian bắt đầu phải nhỏ hơn thời gian kết thúc\n")
// 		os.Exit(1)
// 	}

// 	// Kiểm tra interval hợp lệ
// 	validInterval := false
// 	for _, validInt := range INTERVALS {
// 		if *interval == validInt {
// 			validInterval = true
// 			break
// 		}
// 	}
// 	if !validInterval {
// 		fmt.Fprintf(os.Stderr, "Lỗi: Interval không hợp lệ. Các interval hỗ trợ: %v\n", INTERVALS)
// 		os.Exit(1)
// 	}

// 	// Parse file symbols
// 	pairs, _, err := ParseSymbolFile(*filePath)
// 	if err != nil {
// 		fmt.Fprintf(os.Stderr, "Lỗi đọc file symbols: %v\n", err)
// 		os.Exit(1)
// 	}

// 	if len(pairs) == 0 {
// 		fmt.Fprintf(os.Stderr, "Không tìm thấy symbol nào trong file\n")
// 		os.Exit(1)
// 	}

// 	log.Printf("Sẽ lấy dữ liệu cho %d symbols từ %s đến %s với interval %s",
// 		len(pairs), time.UnixMilli(startTime).Format("2006-01-02 15:04:05"),
// 		time.UnixMilli(endTime).Format("2006-01-02 15:04:05"), *interval)

// 	// Tạo map lookup từ Combined -> SymbolPair
// 	pairMap := make(map[string]SymbolPair)
// 	for _, p := range pairs {
// 		pairMap[p.Combined] = p
// 	}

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

// 	// Start transaction worker
// 	go txWorker(client, contract, privateKey, fromAddress)

// 	// Fetch historical data cho từng symbol
// 	for _, pair := range pairs {
// 		go fetchAndProcessHistoricalData(pair, *interval, startTime, endTime)
// 		// Delay nhỏ để tránh rate limit
// 		time.Sleep(100 * time.Millisecond)
// 	}

// 	// Block chương trình
// 	select {}
// }

// func fetchAndProcessHistoricalData(pair SymbolPair, interval string, startTime, endTime int64) {
// 	log.Printf("[%s] Bắt đầu lấy dữ liệu lịch sử cho interval %s", pair.Combined, interval)

// 	currentStart := startTime
// 	for currentStart < endTime {
// 		// Binance giới hạn 1000 klines mỗi request
// 		currentEnd := currentStart + getIntervalMilliseconds(interval)*1000
// 		if currentEnd > endTime {
// 			currentEnd = endTime
// 		}

// 		klines, err := fetchHistoricalData(pair.Combined, interval, currentStart, currentEnd)
// 		if err != nil {
// 			log.Printf("[%s] Lỗi lấy dữ liệu: %v", pair.Combined, err)
// 			time.Sleep(5 * time.Second)
// 			continue
// 		}

// 		log.Printf("[%s] Lấy được %d candles từ %s đến %s",
// 			pair.Combined, len(klines),
// 			time.UnixMilli(currentStart).Format("2006-01-02 15:04"),
// 			time.UnixMilli(currentEnd).Format("2006-01-02 15:04"))

// 		// Process từng candle
// 		for _, kline := range klines {
// 			record := convertBinanceKlineToCandleRecord(kline)
			
// 			// Gửi vào channel để xử lý transaction
// 			txCh <- struct {
// 				Symbol     string
// 				BaseToken  string
// 				QuoteToken string
// 				Record     CandleRecord
// 				Interval   string
// 			}{
// 				Symbol:     pair.Combined,
// 				BaseToken:  pair.Base,
// 				QuoteToken: pair.Quote,
// 				Record:     record,
// 				Interval:   interval,
// 			}
// 		}

// 		currentStart = currentEnd
// 		// Sleep để tránh rate limit
// 		time.Sleep(200 * time.Millisecond)
// 	}

// 	log.Printf("[%s] Hoàn thành lấy dữ liệu lịch sử", pair.Combined)
// }

// // getIntervalMilliseconds trả về số milliseconds cho một interval
// func getIntervalMilliseconds(interval string) int64 {
// 	switch interval {
// 	case "1s":
// 		return 1000
// 	case "1m":
// 		return 60 * 1000
// 	case "3m":
// 		return 3 * 60 * 1000
// 	case "5m":
// 		return 5 * 60 * 1000
// 	case "15m":
// 		return 15 * 60 * 1000
// 	case "30m":
// 		return 30 * 60 * 1000
// 	case "1h":
// 		return 60 * 60 * 1000
// 	case "2h":
// 		return 2 * 60 * 60 * 1000
// 	case "4h":
// 		return 4 * 60 * 60 * 1000
// 	case "6h":
// 		return 6 * 60 * 60 * 1000
// 	case "12h":
// 		return 12 * 60 * 60 * 1000
// 	case "1d":
// 		return 24 * 60 * 60 * 1000
// 	case "3d":
// 		return 3 * 24 * 60 * 60 * 1000
// 	case "1w":
// 		return 7 * 24 * 60 * 60 * 1000
// 	case "1M":
// 		return 30 * 24 * 60 * 60 * 1000 // Xấp xỉ
// 	default:
// 		return 60 * 60 * 1000 // Default 1 hour
// 	}
// }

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
// 		tx, err := contract.Transact(auth, "createCandle",
// 			txReq.Symbol, txReq.BaseToken, txReq.QuoteToken, txReq.Interval, txReq.Record)
// 		if err != nil {
// 			log.Printf("[%s|%s] ⚠️ Tx error: %v", txReq.Symbol, txReq.Interval, err)
// 			continue
// 		}
// 		log.Printf("[%s|%s] Tx sent: %s (Time: %s)", 
// 			txReq.Symbol, txReq.Interval, tx.Hash().Hex(),
// 			time.UnixMilli(int64(txReq.Record.OpenTime)).Format("2006-01-02 15:04:05"))

// 		bind.WaitMined(context.Background(), client, tx)
// 		nonce++
// 		log.Printf("[%s|%s] ✅ Confirmed in %.2fs", txReq.Symbol, txReq.Interval, time.Since(start).Seconds())
// 	}
// }
// /***
// # Lấy dữ liệu 1 tuần với interval 1 giờ
// go run main.go -from "2024-01-01 00:00:00" -to "2024-01-07 23:59:59" -interval 1h

// # Sử dụng Unix timestamp
// go run main.go -from "1704067200000" -to "1704672000000" -interval 1d

// # Lấy dữ liệu ngắn hạn với interval 5 phút
// go run main.go -from "2024-08-01 09:00:00" -to "2024-08-01 18:00:00" -interval 5m
// ***/
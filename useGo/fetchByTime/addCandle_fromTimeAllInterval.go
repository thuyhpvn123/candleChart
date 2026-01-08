package main

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/tls"
	"database/sql"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"math/big"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/ethereum/go-ethereum/rpc"
	_ "github.com/mattn/go-sqlite3" // SQLite driver
)

const (
	privateKeyHex = "2efaa9c91e226ac04e2ca52a7aa3e39b282a44f97a560a92ff0d51eb53ebbc3e"
	rpcURL        = "https://rpc-proxy-sequoia.iqnb.com:8446"
	contractAddr  = "0xb9b962901766aC6d3227772838a505dcB3dE3663"
	abiFilePath   = "../abi/CandleFactoryAbi.json"
	binanceAPIURL = "https://api.binance.com/api/v3/klines"
	dbPath        = "processed_timestamps.db"
	logRangesPath = "processed_ranges.txt" // File log mới
)

// Danh sách INTERVAL hợp lệ Binance
var INTERVALS = []string{
	"1s", "1m", "3m", "5m", "15m", "30m",
	"1h", "2h", "4h", "6h", "12h",
	"1d", "2d", "3d", "5d",
	"1w", "1M", "3M",
}

type CandleRecord struct {
	OpenTime            uint64
	OpenPrice           *big.Int
	HighPrice           *big.Int
	LowPrice            *big.Int
	ClosePrice          *big.Int
	Volume              *big.Int
	CloseTime           uint64
	QuoteAssetVolume    *big.Int
	NumberOfTrades      uint32
	TakerBuyBaseVolume  *big.Int
	TakerBuyQuoteVolume *big.Int
	Unused              *big.Int
	IsClose             bool
}

// Binance API response structure
type BinanceKline []interface{}

// SymbolPair biểu diễn 1 dòng hợp lệ trong file
type SymbolPair struct {
	Raw        string // ví dụ: "BTC/USDT"
	Base       string // "BTC"
	Quote      string // "USDT"
	Combined   string // "BTCUSDT" (không có '/')
}

var (
	db                 *sql.DB
	dbMutex            sync.Mutex
	txCh               = make(chan struct {
		Symbol     string
		BaseToken  string
		QuoteToken string
		Record     CandleRecord
		Interval   string
	}, 1000)
	inProgressRanges   = make(map[string]*TimeRange)
	rangesMutex        sync.Mutex
	lastMinedNonce     uint64
	nonceMutex         sync.Mutex
)

// TimeRange biểu diễn một khoảng thời gian
type TimeRange struct {
	StartTime uint64
	EndTime   uint64
	Interval  string
}

// Khởi tạo database SQLite
func initDB() error {
	var err error
	db, err = sql.Open("sqlite3", dbPath)
	if err != nil {
		return fmt.Errorf("không thể mở database: %w", err)
	}

	createTableSQL := `CREATE TABLE IF NOT EXISTS processed_candles (
		symbol TEXT NOT NULL,
		interval TEXT NOT NULL,
		open_time INTEGER NOT NULL,
		PRIMARY KEY (symbol, interval, open_time)
	);`

	_, err = db.Exec(createTableSQL)
	if err != nil {
		return fmt.Errorf("không thể tạo bảng: %w", err)
	}
	log.Println("Database khởi tạo thành công.")
	return nil
}

// Kiểm tra timestamp đã được xử lý chưa
func isProcessed(symbol, interval string, openTime uint64) (bool, error) {
	dbMutex.Lock()
	defer dbMutex.Unlock()

	var count int
	err := db.QueryRow("SELECT COUNT(*) FROM processed_candles WHERE symbol = ? AND interval = ? AND open_time = ?",
		symbol, interval, openTime).Scan(&count)
	if err != nil {
		return false, fmt.Errorf("lỗi kiểm tra database: %w", err)
	}
	return count > 0, nil
}

// Lưu timestamp đã được xử lý thành công vào database
func recordProcessedCandle(symbol, interval string, openTime uint64) error {
	dbMutex.Lock()
	defer dbMutex.Unlock()

	_, err := db.Exec("INSERT OR IGNORE INTO processed_candles (symbol, interval, open_time) VALUES (?, ?, ?)",
		symbol, interval, openTime)
	if err != nil {
		return fmt.Errorf("lỗi ghi vào database: %w", err)
	}
	return nil
}

// Ghi khoảng thời gian đã xử lý thành công vào file log
func logProcessedRange(symbol string, timeRange *TimeRange) error {
	rangesMutex.Lock()
	defer rangesMutex.Unlock()

	file, err := os.OpenFile(logRangesPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("không thể mở file log: %w", err)
	}
	defer file.Close()

	start := time.UnixMilli(int64(timeRange.StartTime)).Format("2006-01-02 15:04:05")
	end := time.UnixMilli(int64(timeRange.EndTime)).Format("2006-01-02 15:04:05")
	logLine := fmt.Sprintf("[%s][%s] %s - %s\n", symbol, timeRange.Interval, start, end)
	
	if _, err := file.WriteString(logLine); err != nil {
		return fmt.Errorf("không thể ghi vào file log: %w", err)
	}
	return nil
}

// Cập nhật chuỗi thời gian đang được xử lý
func updateInProgressRanges(symbol, interval string, openTime uint64) {
	rangesMutex.Lock()
	defer rangesMutex.Unlock()

	key := fmt.Sprintf("%s:%s", symbol, interval)
	currentRange, ok := inProgressRanges[key]

	if !ok {
		// Bắt đầu một chuỗi mới
		inProgressRanges[key] = &TimeRange{
			StartTime: openTime,
			EndTime:   openTime,
			Interval:  interval,
		}
		return
	}

	intervalMs := uint64(getIntervalMilliseconds(interval))
	if openTime == currentRange.EndTime+intervalMs {
		// Tiếp tục chuỗi hiện tại
		currentRange.EndTime = openTime
	} else {
		// Chuỗi bị đứt đoạn, ghi lại chuỗi cũ và bắt đầu chuỗi mới
		if currentRange.StartTime != currentRange.EndTime {
			logProcessedRange(symbol, currentRange)
		}
		inProgressRanges[key] = &TimeRange{
			StartTime: openTime,
			EndTime:   openTime,
			Interval:  interval,
		}
	}
}

// Kết thúc tất cả các chuỗi đang xử lý khi chương trình kết thúc
func flushAllRanges() {
	rangesMutex.Lock()
	defer rangesMutex.Unlock()

	for symbolInterval, timeRange := range inProgressRanges {
		if timeRange.StartTime != timeRange.EndTime {
			log.Printf("Ghi lại chuỗi cuối cùng cho %s", symbolInterval)
			logProcessedRange(strings.Split(symbolInterval, ":")[0], timeRange)
		}
		delete(inProgressRanges, symbolInterval)
	}
}

// ... (Các hàm ParseSymbolFile, parseOne, splitByCommaOrNewline, normalizeAndStripComments, stringToBigInt, parseTimeString, fetchHistoricalData, convertBinanceKlineToCandleRecord giữ nguyên)
func ParseSymbolFile(path string) ([]SymbolPair, []string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, err
	}
	content := string(b)
	lines := normalizeAndStripComments(content)
	tokens := splitByCommaOrNewline(lines)
	var pairs []SymbolPair
	seen := make(map[string]bool)
	for _, t := range tokens {
		t = strings.TrimSpace(t)
		if t == "" {
			continue
		}
		base, quote, err := parseOne(t)
		if err != nil {
			return nil, nil, fmt.Errorf("entry '%s' không hợp lệ: %w", t, err)
		}
		combined := base + quote
		if seen[combined] {
			continue
		}
		seen[combined] = true
		pairs = append(pairs, SymbolPair{
			Raw:        base + "/" + quote,
			Base:       base,
			Quote:      quote,
			Combined:   combined,
		})
	}
	symbols := make([]string, 0, len(pairs))
	for _, p := range pairs {
		symbols = append(symbols, p.Combined)
	}
	return pairs, symbols, nil
}

func parseOne(raw string) (string, string, error) {
	var base, quote string
	if strings.Contains(raw, "/") {
		parts := strings.SplitN(raw, "/", 2)
		if len(parts) != 2 {
			return "", "", errors.New("không tách được BASE/QUOTE")
		}
		base = strings.TrimSpace(parts[0])
		quote = strings.TrimSpace(parts[1])
	} else {
		fields := strings.Fields(raw)
		if len(fields) != 2 {
			return "", "", errors.New("thiếu '/' và cũng không đủ 2 trường")
		}
		base, quote = fields[0], fields[1]
	}
	base = strings.ToUpper(base)
	quote = strings.ToUpper(quote)
	valid := regexp.MustCompile(`^[A-Z0-9_\-\.]+$`)
	if !valid.MatchString(base) || !valid.MatchString(quote) {
		return "", "", errors.New("ký tự không hợp lệ trong base/quote")
	}
	return base, quote, nil
}

func splitByCommaOrNewline(s string) []string {
	f := func(r rune) bool {
		return r == ',' || r == '\n' || r == '\r'
	}
	return strings.FieldsFunc(s, f)
}

func normalizeAndStripComments(s string) string {
	out := make([]string, 0, 64)
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimSpace(strings.TrimPrefix(line, "\uFEFF"))
		if i := strings.Index(line, "//"); i >= 0 {
			line = line[:i]
		}
		if i := strings.Index(line, "#"); i >= 0 {
			line = line[:i]
		}
		out = append(out, strings.TrimSpace(line))
	}
	return strings.Join(out, "\n")
}

func stringToBigInt(s string) *big.Int {
	const decimals = 18
	s = strings.TrimSpace(s)
	if s == "" || s == "." {
		return big.NewInt(0)
	}
	parts := strings.SplitN(s, ".", 2)
	intPart := parts[0]
	fracPart := ""
	if len(parts) == 2 {
		fracPart = parts[1]
	}
	if strings.HasPrefix(intPart, "+") {
		intPart = intPart[1:]
	}
	neg := false
	if strings.HasPrefix(intPart, "-") {
		neg = true
		intPart = intPart[1:]
	}
	if len(fracPart) > decimals {
		fracPart = fracPart[:decimals]
	}
	if len(fracPart) < decimals {
		fracPart = fracPart + strings.Repeat("0", decimals-len(fracPart))
	}
	if intPart == "" {
		intPart = "0"
	}
	normalized := intPart + fracPart
	normalized = strings.TrimLeft(normalized, "0")
	if normalized == "" {
		normalized = "0"
	}
	n, ok := new(big.Int).SetString(normalized, 10)
	if !ok {
		log.Printf("Failed to convert string to big.Int: %q", s)
		return big.NewInt(0)
	}
	if neg {
		n.Neg(n)
	}
	return n
}

func parseTimeString(timeStr string) (int64, error) {
	formats := []string{
		"2006-01-02 15:04:05",
		"2006-01-02T15:04:05",
		"2006-01-02 15:04",
		"2006-01-02T15:04",
		"2006-01-02",
		"01/02/2006 15:04:05",
		"01/02/2006 15:04",
		"01/02/2006",
	}

	for _, format := range formats {
		if t, err := time.Parse(format, timeStr); err == nil {
			return t.UnixMilli(), nil
		}
	}

	if timestamp, err := strconv.ParseInt(timeStr, 10, 64); err == nil {
		if timestamp < 1e10 {
			timestamp *= 1000
		}
		return timestamp, nil
	}

	return 0, fmt.Errorf("không thể parse thời gian: %s", timeStr)
}

func fetchHistoricalData(symbol, interval string, startTime, endTime int64) ([]BinanceKline, error) {
	url := fmt.Sprintf("%s?symbol=%s&interval=%s&startTime=%d&endTime=%d&limit=1000",
		binanceAPIURL, symbol, interval, startTime, endTime)

	// Thêm log để in URL bị lỗi
	log.Printf("Đang lấy dữ liệu từ URL: %s", url)

	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("lỗi HTTP request: %v", err)
	}
	defer resp.Body.Close()

	// In ra status code
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("API trả về status code: %d", resp.StatusCode)
	}
	
	var klines []BinanceKline
	if err := json.NewDecoder(resp.Body).Decode(&klines); err != nil {
		return nil, fmt.Errorf("lỗi decode JSON: %v", err)
	}
	return klines, nil
}
func convertBinanceKlineToCandleRecord(kline BinanceKline) CandleRecord {
	getInt64 := func(i int) int64 {
		if f, ok := kline[i].(float64); ok {
			return int64(f)
		}
		return 0
	}
	getString := func(i int) string {
		if s, ok := kline[i].(string); ok {
			return s
		}
		return "0"
	}
	return CandleRecord{
		OpenTime:            uint64(getInt64(0)),
		OpenPrice:           stringToBigInt(getString(1)),
		HighPrice:           stringToBigInt(getString(2)),
		LowPrice:            stringToBigInt(getString(3)),
		ClosePrice:          stringToBigInt(getString(4)),
		Volume:              stringToBigInt(getString(5)),
		CloseTime:           uint64(getInt64(6)),
		QuoteAssetVolume:    stringToBigInt(getString(7)),
		NumberOfTrades:      uint32(getInt64(8)),
		TakerBuyBaseVolume:  stringToBigInt(getString(9)),
		TakerBuyQuoteVolume: stringToBigInt(getString(10)),
		Unused:              big.NewInt(0),
		IsClose:             true,
	}
}

func main() {
	var (
		filePath         = flag.String("file", "list.txt", "Đường dẫn file chứa danh sách symbol")
		fromTime         = flag.String("from", "", "Thời gian bắt đầu (VD: '2024-01-01 00:00:00' hoặc Unix timestamp)")
		toTime           = flag.String("to", "", "Thời gian kết thúc (VD: '2024-01-02 00:00:00' hoặc Unix timestamp)")
		interval         = flag.String("interval", "1h", "Khoảng thời gian candlestick (1m, 5m, 1h, 1d, etc.)")
		allIntervals     = flag.Bool("all-intervals", false, "Chạy tất cả intervals (bỏ qua tham số -interval)")
		excludeIntervals = flag.String("exclude", "", "Loại trừ các intervals (VD: '1s,3M' - phân cách bằng dấu phẩy)")
	)
	flag.Parse()

	if *fromTime == "" || *toTime == "" {
		fmt.Fprintf(os.Stderr, "Lỗi: Vui lòng cung cấp thời gian bắt đầu và kết thúc\n")
		os.Exit(1)
	}

	startTime, err := parseTimeString(*fromTime)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Lỗi parse thời gian bắt đầu: %v\n", err)
		os.Exit(1)
	}

	endTime, err := parseTimeString(*toTime)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Lỗi parse thời gian kết thúc: %v\n", err)
		os.Exit(1)
	}

	if startTime >= endTime {
		fmt.Fprintf(os.Stderr, "Lỗi: Thời gian bắt đầu phải nhỏ hơn thời gian kết thúc\n")
		os.Exit(1)
	}

	if err := initDB(); err != nil {
		log.Fatalf("Lỗi khởi tạo database: %v", err)
	}
	defer func() {
		flushAllRanges()
		db.Close()
	}()

	var intervalsToRun []string
	if *allIntervals {
		intervalsToRun = make([]string, len(INTERVALS))
		copy(intervalsToRun, INTERVALS)
		if *excludeIntervals != "" {
			excludeList := strings.Split(*excludeIntervals, ",")
			excludeMap := make(map[string]bool)
			for _, ex := range excludeList {
				excludeMap[strings.TrimSpace(ex)] = true
			}
			var filtered []string
			for _, intv := range intervalsToRun {
				if !excludeMap[intv] {
					filtered = append(filtered, intv)
				}
			}
			intervalsToRun = filtered
		}
		log.Printf("Sẽ chạy với %d intervals: %v", len(intervalsToRun), intervalsToRun)
	} else {
		validInterval := false
		for _, validInt := range INTERVALS {
			if *interval == validInt {
				validInterval = true
				break
			}
		}
		if !validInterval {
			fmt.Fprintf(os.Stderr, "Lỗi: Interval không hợp lệ. Các interval hỗ trợ: %v\n", INTERVALS)
			os.Exit(1)
		}
		intervalsToRun = []string{*interval}
	}

	pairs, _, err := ParseSymbolFile(*filePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Lỗi đọc file symbols: %v\n", err)
		os.Exit(1)
	}

	if len(pairs) == 0 {
		fmt.Fprintf(os.Stderr, "Không tìm thấy symbol nào trong file\n")
		os.Exit(1)
	}

	log.Printf("Sẽ lấy dữ liệu cho %d symbols từ %s đến %s",
		len(pairs), time.UnixMilli(startTime).Format("2006-01-02 15:04:05"),
		time.UnixMilli(endTime).Format("2006-01-02 15:04:05"))

	tlsConfig := &tls.Config{InsecureSkipVerify: true}
	transport := &http.Transport{TLSClientConfig: tlsConfig}
	httpClient := &http.Client{Transport: transport}
	rpcClient, err := rpc.DialHTTPWithClient(rpcURL, httpClient)
	if err != nil {
		log.Fatalf("Failed to create RPC client: %v", err)
	}
	client := ethclient.NewClient(rpcClient)

	privateKey, _ := crypto.HexToECDSA(privateKeyHex)
	publicKey := privateKey.Public().(*ecdsa.PublicKey)
	fromAddress := crypto.PubkeyToAddress(*publicKey)
	log.Println("Using address:", fromAddress.Hex())

	abiData, _ := os.ReadFile(abiFilePath)
	parsedAbi, _ := abi.JSON(bytes.NewReader(abiData))
	contract := bind.NewBoundContract(common.HexToAddress(contractAddr), parsedAbi, client, client, client)

	go txWorker(client, contract, privateKey, fromAddress)

	totalJobs := len(pairs) * len(intervalsToRun)
	log.Printf("Tổng cộng sẽ xử lý %d jobs (%d symbols × %d intervals)", totalJobs, len(pairs), len(intervalsToRun))

	jobIndex := 0
	for _, intv := range intervalsToRun {
		for _, pair := range pairs {
			jobIndex++
			go fetchAndProcessHistoricalData(pair, intv, startTime, endTime, jobIndex, totalJobs)
			delay := time.Duration(100+(len(intervalsToRun)*50)) * time.Millisecond
			time.Sleep(delay)
		}
		if len(intervalsToRun) > 1 {
			log.Printf("Hoàn thành khởi tạo jobs cho interval %s, chuyển sang interval tiếp theo...", intv)
			time.Sleep(2 * time.Second)
		}
	}

	select {}
}

func fetchAndProcessHistoricalData(pair SymbolPair, interval string, startTime, endTime int64, jobIndex, totalJobs int) {
	log.Printf("[%d/%d][%s|%s] Bắt đầu lấy dữ liệu lịch sử", jobIndex, totalJobs, pair.Combined, interval)

	currentStart := startTime
	for currentStart < endTime {
		currentEnd := currentStart + getIntervalMilliseconds(interval)*1000
		if currentEnd > endTime {
			currentEnd = endTime
		}

		klines, err := fetchHistoricalData(pair.Combined, interval, currentStart, currentEnd)
		if err != nil {
			log.Printf("[%s|%s] Lỗi lấy dữ liệu: %v", pair.Combined, interval, err)
			time.Sleep(5 * time.Second)
			continue
		}

		log.Printf("[%d/%d][%s|%s] Lấy được %d candles từ %s đến %s",
			jobIndex, totalJobs, pair.Combined, interval, len(klines),
			time.UnixMilli(currentStart).Format("2006-01-02 15:04"),
			time.UnixMilli(currentEnd).Format("2006-01-02 15:04"))

		for _, kline := range klines {
			record := convertBinanceKlineToCandleRecord(kline)

			isP, err := isProcessed(pair.Combined, interval, record.OpenTime)
			if err != nil {
				log.Printf("[%s|%s] Lỗi kiểm tra database: %v", pair.Combined, interval, err)
				continue
			}
			if isP {
				log.Printf("[%s|%s] ➡️ Bỏ qua: %s đã tồn tại trong DB.",
					pair.Combined, interval, time.UnixMilli(int64(record.OpenTime)).Format("2006-01-02 15:04:05"))
				continue
			}

			txCh <- struct {
				Symbol     string
				BaseToken  string
				QuoteToken string
				Record     CandleRecord
				Interval   string
			}{
				Symbol:     pair.Combined,
				BaseToken:  pair.Base,
				QuoteToken: pair.Quote,
				Record:     record,
				Interval:   interval,
			}
		}

		currentStart = currentEnd
		time.Sleep(200 * time.Millisecond)
	}

	log.Printf("[%d/%d][%s|%s] ✅ Hoàn thành lấy dữ liệu lịch sử", jobIndex, totalJobs, pair.Combined, interval)
}

func getIntervalMilliseconds(interval string) int64 {
	switch interval {
	case "1s":
		return 1000
	case "1m":
		return 60 * 1000
	case "3m":
		return 3 * 60 * 1000
	case "5m":
		return 5 * 60 * 1000
	case "15m":
		return 15 * 60 * 1000
	case "30m":
		return 30 * 60 * 1000
	case "1h":
		return 60 * 60 * 1000
	case "2h":
		return 2 * 60 * 60 * 1000
	case "4h":
		return 4 * 60 * 60 * 1000
	case "6h":
		return 6 * 60 * 60 * 1000
	case "12h":
		return 12 * 60 * 60 * 1000
	case "1d":
		return 24 * 60 * 60 * 1000
	case "3d":
		return 3 * 24 * 60 * 60 * 1000
	case "1w":
		return 7 * 24 * 60 * 60 * 1000
	case "1M":
		return 30 * 24 * 60 * 60 * 1000
	default:
		return 60 * 60 * 1000
	}
}

func txWorker(client *ethclient.Client, contract *bind.BoundContract, privateKey *ecdsa.PrivateKey, from common.Address) {
	chainID := big.NewInt(991)
	nonce, _ := client.PendingNonceAt(context.Background(), from)

	for txReq := range txCh {
		gasPrice, _ := client.SuggestGasPrice(context.Background())
		auth, _ := bind.NewKeyedTransactorWithChainID(privateKey, chainID)
		auth.Nonce = big.NewInt(int64(nonce))
		auth.Value = big.NewInt(0)
		auth.GasLimit = uint64(5000000)
		auth.GasPrice = gasPrice

		start := time.Now()
		tx, err := contract.Transact(auth, "createCandle",
			txReq.Symbol, txReq.BaseToken, txReq.QuoteToken, txReq.Interval, txReq.Record)

		if err != nil {
			if strings.Contains(err.Error(), "Duplicate timestamp") {
				log.Printf("[%s|%s] ⚠️ Tx skipped due to Duplicate timestamp. Recording in DB.", txReq.Symbol, txReq.Interval)
				if err := recordProcessedCandle(txReq.Symbol, txReq.Interval, txReq.Record.OpenTime); err != nil {
					log.Printf("[%s|%s] ⚠️ Lỗi ghi DB: %v", txReq.Symbol, txReq.Interval, err)
				}
				continue
			}
			log.Printf("[%s|%s] ⚠️ Tx error: %v", txReq.Symbol, txReq.Interval, err)
			continue
		}

		log.Printf("[%s|%s] Tx sent: %s (Time: %s)",
			txReq.Symbol, txReq.Interval, tx.Hash().Hex(),
			time.UnixMilli(int64(txReq.Record.OpenTime)).Format("2006-01-02 15:04:05"))

		receipt, err := bind.WaitMined(context.Background(), client, tx)
		if err != nil {
			log.Printf("[%s|%s] ❌ WaitMined error: %v", txReq.Symbol, txReq.Interval, err)
			continue
		}

		if receipt.Status == 1 {
			log.Printf("[%s|%s] ✅ Confirmed in %.2fs. Block: %d",
				txReq.Symbol, txReq.Interval, time.Since(start).Seconds(), receipt.BlockNumber.Uint64())
			if err := recordProcessedCandle(txReq.Symbol, txReq.Interval, txReq.Record.OpenTime); err != nil {
				log.Printf("[%s|%s] ⚠️ Lỗi ghi DB sau khi xác nhận: %v", txReq.Symbol, txReq.Interval, err)
			}
			// Cập nhật chuỗi thời gian đang được xử lý
			updateInProgressRanges(txReq.Symbol, txReq.Interval, txReq.Record.OpenTime)
		} else {
			log.Printf("[%s|%s] ❌ Tx failed. Block: %d", txReq.Symbol, txReq.Interval, receipt.BlockNumber.Uint64())
		}
		nonce++
	}
}
/***
# Production với thời gian dài, loại trừ intervals ít dùng  
go run main.go -from "2024-01-01 00:00:00" -to "2024-08-01 00:00:00" -all-intervals -exclude "1s,2d,3d,5d,3M"
go run main.go -from "2025-08-26 00:00:00" -to "2025-08-28 15:25:00"
***/
package main

// import (
// 	"bufio"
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
// 	"sort"
// 	"unicode"

// 	// "math"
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
// 	contractAddr  = "0xb0ee8130d8e9fc8ef3dd5b7a24f90fe176f9884f"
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
// 	Stream string `json:"stream"`
// 	Data   struct {
// 		E string `json:"e"`
// 		Ev int64  `json:"E"`
// 		S  string `json:"s"`
// 		K  struct {
// 			T    int64  `json:"t"`
// 			TEnd int64  `json:"T"`
// 			Sym  string `json:"s"`
// 			I    string `json:"i"`
// 			F    int64  `json:"f"`
// 			L    int64  `json:"L"`
// 			O    string `json:"o"`
// 			C    string `json:"c"`
// 			H    string `json:"h"`
// 			Lw   string `json:"l"`
// 			V    string `json:"v"`
// 			N    int64  `json:"n"`
// 			X    bool   `json:"x"`
// 			Q    string `json:"q"`
// 			Vb   string `json:"V"`
// 			Qb   string `json:"Q"`
// 			B    string `json:"B"`
// 		} `json:"k"`
// 	} `json:"data"`
// }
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
// 	// Chấp nhận dạng có hoặc không dấu '/', nhưng yêu cầu có 2 phần
// 	// Ở đây ưu tiên dạng BASE/QUOTE; nếu không có '/', thử tách theo khoảng trắng.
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

// // channel để gửi request tx về 1 worker duy nhất
// var txCh = make(chan struct {
// 	Symbol string
// 	BaseToken string
// 	QuoteToken string
// 	Record CandleRecord
// }, 1000)

// // chia pairs thành batch n-size
// func chunkPairs(pairs []SymbolPair, chunkSize int) [][]SymbolPair {
// 	var chunks [][]SymbolPair
// 	for i := 0; i < len(pairs); i += chunkSize {
// 		end := i + chunkSize
// 		if end > len(pairs) {
// 			end = len(pairs)
// 		}
// 		chunks = append(chunks, pairs[i:end])
// 	}
// 	return chunks
// }
// // ReadSymbolsFromFile đọc file văn bản có các symbol phân tách bởi dấu phẩy và/hoặc xuống dòng.
// // - Tự động trim khoảng trắng.
// // - Bỏ phần tử rỗng.
// // - Bỏ trùng nhưng giữ thứ tự xuất hiện đầu tiên.
// // - Chỉ giữ ký tự chữ/số/underscore (nếu có ký tự lạ sẽ bị loại bỏ ở 2 đầu bằng trim).
// func ReadSymbolsFromFile(path string) ([]string, error) {
// 	f, err := os.Open(path)
// 	if err != nil {
// 		return nil, err
// 	}
// 	defer f.Close()

// 	var out []string
// 	seen := make(map[string]bool)

// 	sc := bufio.NewScanner(f)
// 	for sc.Scan() {
// 		line := sc.Text()
// 		// Cho phép nhiều symbol trên một dòng, ngăn cách bởi dấu phẩy hoặc dấu chấm phẩy
// 		fields := splitByCommaOrSemicolon(line)
// 		for _, raw := range fields {
// 			s := strings.TrimSpace(raw)
// 			// loại comment kiểu # ... ở cuối mục (nếu có)
// 			if i := strings.IndexByte(s, '#'); i >= 0 {
// 				s = strings.TrimSpace(s[:i])
// 			}
// 			if s == "" {
// 				continue
// 			}
// 			// Chuẩn hóa: loại khoảng trắng ẩn/ký tự không in được ở hai đầu
// 			s = strings.TrimFunc(s, func(r rune) bool { return !unicode.IsGraphic(r) || unicode.IsSpace(r) })

// 			if s == "" || seen[s] {
// 				continue
// 			}
// 			seen[s] = true
// 			out = append(out, s)
// 		}
// 	}
// 	if err := sc.Err(); err != nil {
// 		return nil, err
// 	}
// 	return out, nil
// }

// func splitByCommaOrSemicolon(s string) []string {
// 	// Tách theo ',' hoặc ';'
// 	// Dùng FieldsFunc để xử lý cả trường hợp có khoảng trắng lẫn không có
// 	return strings.FieldsFunc(s, func(r rune) bool {
// 		return r == ',' || r == ';'
// 	})
// }
// func main() {
// 	const pathVar = "list.txt"
// 	path := flag.String("file", "list.txt", pathVar)
// 	flag.Parse()

// 	pairs, symbols, err := ParseSymbolFile(*path)
// 	if err != nil {
// 		fmt.Fprintf(os.Stderr, "Lỗi: %v\n", err)
// 		os.Exit(1)
// 	}
// 	// tạo map lookup từ Combined -> SymbolPair
// 	pairMap := make(map[string]SymbolPair)
// 	// In ra kết quả
// 	fmt.Println("Danh sách cặp (Base | Quote | Combined):")
// 	for _, p := range pairs {
// 		fmt.Printf("- %-8s | %-8s | %s\n", p.Base, p.Quote, p.Combined)
// 		 pairMap[p.Combined] = p
// 	}

// 	// Sắp xếp và in danh sách symbol không có '/'
// 	sort.Strings(symbols)
// 	fmt.Println("\nSymbols (không có '/'), đã sắp xếp:")
// 	for _, s := range symbols {
// 		fmt.Println(s)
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

// 	// start 1 worker duy nhất gửi tx
// 	go txWorker(client, contract, privateKey, fromAddress)

// 	// chia pairs thành batch 50
// 	batches := chunkPairs(pairs, 50)
// 	for _, batch := range batches {
// 		go listenSymbolsBatch(batch,pairMap)
// 	}

// 	select {} // block mãi
// }

// func listenSymbolsBatch(symbols []SymbolPair, pairMap map[string]SymbolPair) {
// 	var streams []string
// 	for _, s := range symbols {
// 		streams = append(streams, fmt.Sprintf("%s@kline_%s", strings.ToLower(s.Combined), INTERVAL))
// 	}
// 	wsURL := "wss://stream.binance.com:9443/stream?streams=" + strings.Join(streams, "/")

// 	for {
// 		c, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
// 		if err != nil {
// 			log.Printf("WS connect error batch(%d): %v", len(symbols), err)
// 			time.Sleep(5 * time.Second)
// 			continue
// 		}
// 		log.Printf("Connected batch with %d symbols", len(symbols))

// 		for {
// 			_, msg, err := c.ReadMessage()
// 			if err != nil {
// 				log.Printf("WS read error batch(%d): %v", len(symbols), err)
// 				c.Close()
// 				time.Sleep(5 * time.Second)
// 				break
// 			}
// 			var kmsg KlineMessage
// 			if err := json.Unmarshal(msg, &kmsg); err != nil {
// 				continue
// 			}
// 			if !kmsg.Data.K.X {
// 				continue
// 			}
// 			fmt.Println("kmsg:",kmsg)
// 			record := CandleRecord{
// 				OpenTime:            uint64(kmsg.Data.K.T),
// 				OpenPrice:           stringToBigInt(kmsg.Data.K.O),
// 				HighPrice:           stringToBigInt(kmsg.Data.K.H),
// 				LowPrice:            stringToBigInt(kmsg.Data.K.Lw),
// 				ClosePrice:          stringToBigInt(kmsg.Data.K.C),
// 				Volume:              stringToBigInt(kmsg.Data.K.V),
// 				CloseTime:           uint64(kmsg.Data.K.TEnd),
// 				QuoteAssetVolume:    stringToBigInt(kmsg.Data.K.Q),
// 				NumberOfTrades:      uint32(kmsg.Data.K.N),
// 				TakerBuyBaseVolume:  stringToBigInt(kmsg.Data.K.Vb),
// 				TakerBuyQuoteVolume: stringToBigInt(kmsg.Data.K.Qb),
// 				Unused:              big.NewInt(0),
// 				IsClose:             true,
// 			}
// 			// lookup Base/Quote
//             p, ok := pairMap[kmsg.Data.S]
//             if !ok {
//                 log.Printf("⚠️ Không tìm thấy SymbolPair cho %s", kmsg.Data.S)
//                 continue
//             }
// 			txCh <- struct {
// 				Symbol string
// 				BaseToken string
// 				QuoteToken string
// 				Record CandleRecord
// 			}{Symbol: kmsg.Data.S,BaseToken:p.Base,QuoteToken:p.Quote, Record: record}
// 		}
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
// 		tx, err := contract.Transact(auth, "createCandle", txReq.Symbol,txReq.BaseToken,txReq.QuoteToken, INTERVAL, txReq.Record)
// 		if err != nil {
// 			log.Printf("[%s] ⚠️ Tx error: %v", txReq.Symbol, err)
// 			continue
// 		}
// 		log.Printf("[%s] Tx sent: %s", txReq.Symbol, tx.Hash().Hex())

// 		bind.WaitMined(context.Background(), client, tx)
// 		nonce++
// 		log.Printf("[%s] ✅ Confirmed in %.2fs", txReq.Symbol, time.Since(start).Seconds())
// 	}
// }

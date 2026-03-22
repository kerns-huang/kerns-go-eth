// main_test.go - main 包中可测试方法的测试用例
package main

import (
	"context"
	"crypto/ecdsa"
	"fmt"
	"math/big"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
)

// GetLastBlockHeight 获取最新的区块高度（需设置环境变量 RPC_URL）
//cd /Users/uin/work/solidity/kerns-go-eth && go test -run TestGetLastBlockHeight -v
func TestGetLastBlockHeight(t *testing.T) {
	rpcUrl := os.Getenv("ETH_RPC_URL") // 从环境变量中获取 url
	if rpcUrl == "" {
		t.Skip("ETH_RPC_URL not set, skipping integration test")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	client, err := ethclient.DialContext(ctx, rpcUrl)
	if err != nil {
		t.Fatalf("Failed to connect to Ethereum node: %v", err)
	}
	defer client.Close()
	// 获取链ID
	chainID, err := client.ChainID(ctx)
	if err != nil {
		t.Fatalf("Failed to get chain ID: %v", err)
	}
	fmt.Println("Chain ID:", chainID.Int64())
	// 获取最新的区块头信息
	header, err := client.HeaderByNumber(ctx, nil)
	if err != nil {
		t.Fatalf("Failed to get latest block header: %v", err)
	}
	fmt.Println("Latest block height:", header.Number.Int64())
}

//交易的流程，发起一笔转账，
func TestGetTransactionByHash(t *testing.T) {
	rpcUrl := os.Getenv("ETH_RPC_URL") // 从环境变量中获取 url
	if rpcUrl == "" {
		t.Skip("ETH_RPC_URL not set, skipping integration test")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	client, err := ethclient.DialContext(ctx, rpcUrl)
	if err != nil {
		t.Fatalf("Failed to connect to Ethereum node: %v", err)	
	}
	defer client.Close()
	txHash := common.HexToHash("0x5c504ed432cb51138bcf09aa5e8a410dd4a1e204ef84bfed1be16dfba1b22060")
	tx, isPending, err := client.TransactionByHash(ctx, txHash)
	if err != nil {
		t.Fatalf("Failed to get transaction by hash: %v", err)
	}
	fmt.Println("Transaction:", tx)	
	fmt.Println("Is pending:", isPending)
	// 获取交易回执
	receipt, err := client.TransactionReceipt(ctx, txHash)
	if err != nil {
		t.Fatalf("Failed to get transaction receipt: %v", err)
	}
	fmt.Println("Transaction receipt:", receipt)
	// 获取交易状态：receipt.Status 为 1 表示成功，0 表示失败（Byzantium 之后）
	status := receipt.Status
	fmt.Println("Transaction status:", status, "(1=success, 0=failed)")
	if status != types.ReceiptStatusSuccessful {
		t.Logf("Transaction failed (status=%d)", status)
	}
}

//cd /Users/uin/work/solidity/kerns-go-eth && go test -run TestSendTransaction -v
// 测试发送一笔交易
func TestSendTransaction(t *testing.T) {
	rpcUrl := os.Getenv("ETH_RPC_URL") // 从环境变量中获取 url
	if rpcUrl == "" {
		t.Skip("ETH_RPC_URL not set, skipping integration test")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	client, err := ethclient.DialContext(ctx, rpcUrl)
	if err != nil {
		t.Fatalf("Failed to connect to Ethereum node: %v", err)
	}
	defer client.Close()
	privateKeyHex := os.Getenv("PRIVATE_KEY") //获取私钥
	if privateKeyHex == "" {
		t.Skip("PRIVATE_KEY not set, skipping integration test")
	}
	// 将十六进制私钥转换为 *ecdsa.PrivateKey
	privateKey, err := crypto.HexToECDSA(privateKeyHex)
	if err != nil {
		t.Fatalf("Failed to decode private key: %v", err)
	}
	publicKey := privateKey.Public()
	fmt.Println("Public key:", publicKey)
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		t.Fatal("cannot assert type *ecdsa.PublicKey")
	}
	// 将公钥转换为地址
	fromAddress := crypto.PubkeyToAddress(*publicKeyECDSA)
	fmt.Println("From address:", fromAddress.Hex())
	// 钱转给谁的钱包地址
	toAddress := common.HexToAddress("0xf3646655665059fCDf8DD4dcD7b38D75A436cf36")

	nonce, err := client.PendingNonceAt(ctx, fromAddress) // 获取非重复交易数
	if err != nil {
		t.Fatalf("Failed to get pending nonce: %v", err)
	}
	fmt.Println("Pending nonce:", nonce)

	gasTipPrice,err := client.SuggestGasTipCap(ctx) //获取建议的建议的优先费（小费）
	if err != nil {
		t.Fatalf("Failed to get suggest gas tip cap: %v", err)
	}
	fmt.Println("Suggest gas tip cap:", gasTipPrice)
	gasPrice, err := client.SuggestGasPrice(ctx) //获取建议的总 gas 单价
	if err != nil {
		t.Fatalf("Failed to get suggest gas price: %v", err)
	}
	fmt.Println("Suggest gas price:", gasPrice)
	header,err := client.HeaderByNumber(ctx, nil) //获取最新的区块头
	if err != nil {
		t.Fatalf("Failed to get latest block header: %v", err)
	}
	baseFee := header.BaseFee
	if baseFee == nil {
		t.Fatalf("Failed to get base fee: %v", err)
	}
	amountEth := 0.01 // 转账金额
	// 将以太币转换为 Wei，wei是交易的基本单位
	amountWei := new(big.Float).Mul(
		big.NewFloat(amountEth),
		big.NewFloat(1e18),
	)
	valueWei, _ := amountWei.Int(nil)
	chainID, err := client.ChainID(ctx)
	if err != nil {
		t.Fatalf("Failed to get chain ID: %v", err)
	}
	// 检查余额是否足够
	balance, err := client.BalanceAt(ctx, fromAddress, nil)
	if err != nil {
		t.Fatalf("Failed to get balance: %v", err)
	}
	// 大整数比较
	if balance.Cmp(valueWei) < 0 {
		t.Fatalf("Insufficient balance: %v < %v", balance, valueWei)
	}
	// GasFeeCap 必须 >= GasTipCap，且通常设为 baseFee*2 + GasTipCap 以应对下一块 base fee 上涨
	gasFeeCap := new(big.Int).Add(new(big.Int).Mul(baseFee, big.NewInt(2)), gasTipPrice)
	// 构建交易内容
	txData := &types.DynamicFeeTx{
		ChainID:   chainID,
		Nonce:     nonce,
		Gas:       21000,
		GasTipCap: gasTipPrice,
		GasFeeCap: gasFeeCap,
		To:        &toAddress,
		Value:     valueWei,
	}
	// 构建交易
	tx := types.NewTx(txData)
	fmt.Println("Transaction:", tx)
	// 签名
	signer := types.NewLondonSigner(chainID)
	signedTx, err := types.SignTx(tx, signer, privateKey)
	if err != nil {
		t.Fatalf("Failed to sign transaction: %v", err)
	}
	fmt.Println("Signed transaction:", signedTx)
	txHash := signedTx.Hash()
	// 发送交易
	err = client.SendTransaction(ctx, signedTx)
	if err != nil {
		t.Fatalf("Failed to send transaction: %v", err)
	}
	fmt.Println("Transaction sent:", txHash.Hex())
	// 轮询等待交易被打包（链上确认需要时间）
	waitCtx, waitCancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer waitCancel()
	var receipt *types.Receipt
	for {
		receipt, err = client.TransactionReceipt(waitCtx, txHash)
		if err == nil {
			break
		}
		if waitCtx.Err() != nil {
			t.Fatalf("Timeout waiting for transaction receipt: %v", err)
		}
		time.Sleep(2 * time.Second)
	}
	// 输出交易信息
	fmt.Println("=== Transaction Sent ===")
	fmt.Printf("From       : %s\n", fromAddress.Hex())
	fmt.Printf("To         : %s\n", toAddress.Hex())
	fmt.Printf("Value      : %s ETH (%s Wei)\n", fmt.Sprintf("%.6f", amountEth), valueWei.String())
	fmt.Printf("Gas Limit  : %d\n", header.GasLimit)
	fmt.Printf("Gas Tip Cap: %s Wei\n", gasTipPrice.String())
	fmt.Printf("Nonce      : %d\n", nonce)
	fmt.Printf("Tx Hash    : %s\n", signedTx.Hash().Hex())
	fmt.Println("\nTransaction is pending. Use --tx flag to query status:")
	fmt.Printf("  go run main.go --tx %s\n", signedTx.Hash().Hex())
	fmt.Println("Transaction receipt:", receipt)
}

//cd /Users/uin/work/solidity/kerns-go-eth && go test -run TestSubscribeBlocks -v
// 测试订阅区块
func TestSubscribeBlocks(t *testing.T) {
	rpcUrl := os.Getenv("ETH_WS_URL")
	if rpcUrl == "" {
		t.Skip("ETH_WS_URL not set, skipping integration test")
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	client, err := ethclient.DialContext(ctx, rpcUrl)
	if err != nil {
		t.Fatalf("Failed to connect to Ethereum node: %v", err)
	}
	defer client.Close()
	// 创建一个通道来接收新区块头信息
	headers := make(chan *types.Header)
	// 订阅新区块
	sub,err:=client.SubscribeNewHead(ctx,headers)
	if err != nil {
		t.Fatalf("Failed to subscribe to new heads: %v", err)
	}
	// 最终取消订阅
	defer sub.Unsubscribe()
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	for {
		select {
		case header := <-headers: //读取新区块头信息
		    if header == nil {
				continue
			}
			fmt.Println("New block:", header.Number.Int64())
			fmt.Println("New block:", header.Hash().Hex())
			fmt.Println("New block:", header.ParentHash.Hex())
			fmt.Println("New block:", header.Time)
			fmt.Println("New block:", header.Difficulty.Int64())
			fmt.Println("New block:", header.GasLimit)
			fmt.Println("New block:", header.GasUsed)
			fmt.Println("New block:", header.Nonce)
		case err := <-sub.Err(): //订阅错误
			t.Fatalf("Subscription error: %v", err)
			return
		case sig := <-sigCh: //收到信号
		    fmt.Println("Signal received:", sig," shutting down...")
			return
		case <-ctx.Done():
			fmt.Println("context cancelled, exiting...")
			return	
		}
	}			
}


//cd /Users/uin/work/solidity/kerns-go-eth && go test -run TestSubscribeLogs -v
func TestSubscribeLogs(t *testing.T) {
  // ERC-20 标准 ABI（包含 Transfer 事件定义）
	const erc20ABIJSON = `[
		{
		"anonymous": false,
		"inputs": [
			{"indexed": true, "name": "from", "type": "address"},
			{"indexed": true, "name": "to", "type": "address"},
			{"indexed": false, "name": "value", "type": "uint256"}
		],
		"name": "Transfer",
		"type": "event"
		},
		{
		"anonymous": false,
		"inputs": [
			{"indexed": true, "name": "owner", "type": "address"},
			{"indexed": true, "name": "spender", "type": "address"},
			{"indexed": false, "name": "value", "type": "uint256"}
		],
		"name": "Approval",
		"type": "event"
		}
	]`
	// 合约地址
    contractAddress := common.HexToAddress("0x0000000000000000000000000000000000000000")

	rpcUrl := os.Getenv("ETH_WS_URL")
	if rpcUrl == "" {
		t.Skip("ETH_WS_URL not set, skipping integration test")
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	client, err := ethclient.DialContext(ctx, rpcUrl)
	if err != nil {
		t.Fatalf("Failed to connect to Ethereum node: %v", err)
	}
	defer client.Close()
	// 解析 ABI
	abi, err := abi.JSON(strings.NewReader(erc20ABIJSON))
	if err != nil {
		t.Fatalf("Failed to parse ABI: %v", err)
	}
	fmt.Println("ABI:", abi)
	transferEvent, ok := abi.Events["Transfer"]
	if !ok {
		t.Fatal("ABI has no Transfer event")
	}
	// 创建一个通道来接收日志（SubscribeFilterLogs 要求 chan types.Log，非指针）
	logs := make(chan types.Log)
	// 订阅日志
	sub, err := client.SubscribeFilterLogs(ctx, ethereum.FilterQuery{
		Addresses: []common.Address{contractAddress},
		Topics: [][]common.Hash{
			{transferEvent.ID},
		},
	}, logs)
	if err != nil {
		t.Fatalf("Failed to subscribe to logs: %v", err)
	}
	defer sub.Unsubscribe()
	// 设置推出信息
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	for {
		select {
		case vLog := <-logs:
			// 解析日志事件
			parseLogEvent(&vLog, abi)
		case err := <-sub.Err():
			fmt.Printf("subscription error: %v", err)
			return
		case sig := <-sigCh:
			fmt.Printf("received signal %s, shutting down...\n", sig.String())
			return
		case <-ctx.Done():
			fmt.Println("context cancelled, exiting...")
			return
		}
	}
}

func parseLogEvent(log *types.Log, parsedABI abi.ABI) {
	fmt.Println("Log:", log)
	//没有事件类型，则直接返回
	if(len(log.Topics) < 1) {
		fmt.Printf("no topics in log: %v", log)
		return
	}
	// 步骤 1: 识别事件类型
	// Topics[0] 是事件签名的 keccak256 哈希值
	// 例如: Transfer(address,address,uint256) 的哈希
	eventTopic := log.Topics[0]

	// 尝试识别是哪个事件（通过比较 Topics[0] 和事件签名的哈希）
	var eventName string
	var eventSig abi.Event

	// 遍历 ABI 中定义的所有事件，查找匹配的事件签名
	for name, event := range parsedABI.Events {
		// 计算事件的签名哈希
		eventSigHash := crypto.Keccak256Hash([]byte(event.Sig))
		if eventSigHash == eventTopic {
			eventName = name
			eventSig = event
			break
		}
	}
	if eventName == "" {
		// 如果无法识别事件类型，打印原始信息
		fmt.Printf("[%s] Unknown Event - Block: %d, Tx: %s, Topic[0]: %s\n",
			time.Now().Format(time.RFC3339),
			log.BlockNumber,
			log.TxHash.Hex(),
			eventTopic.Hex(),
		)
		return
	}

	// 步骤 2: 解析事件参数
	fmt.Printf("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n")
	fmt.Printf("[%s] Event: %s\n", time.Now().Format(time.RFC3339), eventName)
	fmt.Printf("  Block Number: %d\n", log.BlockNumber)
	fmt.Printf("  Tx Hash     : %s\n", log.TxHash.Hex())
	fmt.Printf("  Log Index   : %d\n", log.Index)
	fmt.Printf("  Contract    : %s\n", log.Address.Hex())
	fmt.Printf("  Topics Count: %d\n", len(log.Topics))

	// 步骤 3: 解析 indexed 参数（从 Topics 中解析）
	// Topics[0] 是事件签名哈希，Topics[1..N] 是 indexed 参数
	// 注意：只有前 3 个 indexed 参数会放在 Topics 中（Ethereum 限制）
	fmt.Printf("\n  Indexed Parameters (from Topics):\n")

	// Topics[0] 是事件签名，所以 indexed 参数从 Topics[1] 开始
	// 注意：topicIndex 只针对 indexed 参数计数，不考虑非 indexed 参数
	indexedParamIndex := 0
	for i, input := range eventSig.Inputs {
		if !input.Indexed {
			continue
		}
		// indexed 参数在 Topics 中的位置 = 1 + indexed 参数的索引
		topicIndex := 1 + indexedParamIndex
		indexedParamIndex++

		if topicIndex >= len(log.Topics) {
			continue
		}

		topic := log.Topics[topicIndex]
		fmt.Printf("    [%d] %s (%s): ", i+1, input.Name, input.Type)

		// 根据类型解析 indexed 参数
		switch input.Type.T {
		case abi.AddressTy:
			// address 类型：去除前 12 字节的 0 填充，后 20 字节是地址
			addr := common.BytesToAddress(topic.Bytes())
			fmt.Printf("%s\n", addr.Hex())
		case abi.IntTy, abi.UintTy:
			// 整数类型：直接转换为 big.Int
			value := new(big.Int).SetBytes(topic.Bytes())
			fmt.Printf("%s\n", value.String())
		case abi.BoolTy:
			// bool 类型：检查最后一个字节
			fmt.Printf("%t\n", topic[31] != 0)
		case abi.BytesTy, abi.FixedBytesTy:
			// bytes 类型：直接显示十六进制
			fmt.Printf("%s\n", topic.Hex())
		default:
			// 其他类型：显示原始十六进制
			fmt.Printf("%s (raw)\n", topic.Hex())
		}
	}

	// 步骤 4: 解析非 indexed 参数（从 Data 字段中解析）
	// Data 字段包含所有非 indexed 参数的编码数据
	if len(log.Data) > 0 {
		fmt.Printf("\n  Non-Indexed Parameters (from Data):\n")

		// 创建一个结构体来接收解码后的参数
		// 注意：这里使用通用方法，实际应用中可能需要根据具体事件定义结构体
		nonIndexedInputs := make([]abi.Argument, 0)
		for _, input := range eventSig.Inputs {
			if !input.Indexed {
				nonIndexedInputs = append(nonIndexedInputs, input)
			}
		}

		if len(nonIndexedInputs) > 0 {
			// 使用 ABI 解码 Data 字段
			// 方法 1: 使用 UnpackIntoInterface（需要预定义结构体）
			// 方法 2: 使用 Unpack（返回 []interface{}）
			values, err := parsedABI.Unpack(eventName, log.Data)
			if err != nil {
				fmt.Printf("    Error decoding data: %v\n", err)
			} else {
				// 只输出非 indexed 参数
				nonIndexedIdx := 0
				for i, input := range eventSig.Inputs {
					if !input.Indexed {
						if nonIndexedIdx < len(values) {
							value := values[nonIndexedIdx]
							fmt.Printf("    [%d] %s (%s): ", i+1, input.Name, input.Type)

							// 根据类型格式化输出
							switch v := value.(type) {
							case *big.Int:
								fmt.Printf("%s\n", v.String())
							case common.Address:
								fmt.Printf("%s\n", v.Hex())
							case []byte:
								fmt.Printf("0x%x\n", v)
							default:
								fmt.Printf("%v\n", v)
							}
							nonIndexedIdx++
						}
					}
				}
			}
		}
	} else {
		fmt.Printf("\n  Non-Indexed Parameters: None\n")
	}

	fmt.Printf("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n\n")
}


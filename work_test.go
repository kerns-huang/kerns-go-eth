// 任务说明见注释（以下为占位测试，需配置 ETH_RPC_URL 后运行）
package main

import (
	"context"
	"fmt"
	"math/big"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
)

// 任务 1：区块链读写 任务目标
// 使用 Sepolia 测试网络实现基础的区块链交互，包括查询区块和发送交易。 具体任务
//
// 环境搭建
// 安装必要的开发工具，如 Go 语言环境、 go-ethereum 库。
// 注册 Infura 账户，获取 Sepolia 测试网络的 API Key。
// 查询区块
// 编写 Go 代码，使用 ethclient 连接到 Sepolia 测试网络。
// 实现查询指定区块号的区块信息，包括区块的哈希、时间戳、交易数量等。
// 输出查询结果到控制台。
// 发送交易
// 准备一个 Sepolia 测试网络的以太坊账户，并获取其私钥。
// 编写 Go 代码，使用 ethclient 连接到 Sepolia 测试网络。
// 构造一笔简单的以太币转账交易，指定发送方、接收方和转账金额。
// 对交易进行签名，并将签名后的交易发送到网络。
// 输出交易的交易哈希值。

//cd /Users/uin/work/solidity/kerns-go-eth && go test -run TestTask1 -v
func TestTask1(t *testing.T) {
	rpcUrl := os.Getenv("ETH_RPC_URL")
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
	header, err := client.HeaderByNumber(ctx, nil)
	if err != nil {
		t.Fatalf("Failed to get latest block header: %v", err)
	}
	fmt.Println("Latest block height:", header.Number.Int64())
	fmt.Println("Latest block hash:", header.Hash().Hex())
	fmt.Println("Latest block time:", header.Time)
	fmt.Println("Latest block difficulty:", header.Difficulty.Int64())
	fmt.Println("Latest block gas limit:", header.GasLimit)
	fmt.Println("Latest block gas used:", header.GasUsed)
	fmt.Println("Latest block nonce:", header.Nonce)
	fmt.Println("Latest block parent hash:", header.ParentHash.Hex())
	fmt.Println("Latest block receipts root:", header.ReceiptHash.Hex())
	fmt.Println("Latest block transactions root:", header.TxHash.Hex())
	fmt.Println("Latest block state root:", header.Root.Hex())
	fmt.Println("Latest block logs bloom:", header.Bloom)
	fmt.Println("Latest block extra data:", header.Extra)
}

// 使用 abigen 工具自动生成 Go 绑定代码，用于与 Sepolia 测试网络上的智能合约进行交互。 具体任务

// 编写智能合约
// 使用 Solidity 编写一个简单的智能合约，例如一个计数器合约。
// 编译智能合约，生成 ABI 和字节码文件。
// 使用 abigen 生成 Go 绑定代码
// 安装 abigen 工具。
// 使用 abigen 工具根据 ABI 和字节码文件生成 Go 绑定代码。
// 使用生成的 Go 绑定代码与合约交互
// 编写 Go 代码，使用生成的 Go 绑定代码连接到 Sepolia 测试网络上的智能合约。
// 调用合约的方法，例如增加计数器的值。
// 输出调用结果
//cd /Users/uin/work/solidity/kerns-go-eth && go test -run TestTask2 -v
func TestTask2(t *testing.T) {
	//math.sol合约的ABI
	const mathABIJSON = `[
    {
      "inputs": [
        {
          "internalType": "uint256",
          "name": "a",
          "type": "uint256"
        },
        {
          "internalType": "uint256",
          "name": "b",
          "type": "uint256"
        }
      ],
      "name": "add",
      "outputs": [
        {
          "internalType": "uint256",
          "name": "",
          "type": "uint256"
        }
      ],
      "stateMutability": "pure",
      "type": "function"
    }
  ]`
  //math.sol合约的地址
  contractAddress := common.HexToAddress("0xC632b40945A41D29c2BEfA86cb7e1FE220B630ac")
  // 从环境变量中获取 url
  rpcUrl := os.Getenv("ETH_RPC_URL")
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
  // 解析 ABI
  abi, err := abi.JSON(strings.NewReader(mathABIJSON))
  if err != nil {
		t.Fatalf("Failed to parse ABI: %v", err)
  }
  fmt.Println("ABI:", abi)
	// 编码 add(uint256,uint256) 调用数据
	data, err := abi.Pack("add", big.NewInt(1), big.NewInt(2))
	if err != nil {
		t.Fatalf("Failed to pack add call: %v", err)
	}
	// 调用 add 函数（链上 eth_call）
	result, err := client.CallContract(ctx, ethereum.CallMsg{
		To:   &contractAddress,
		Data: data,
	}, nil)
  if err != nil {
		t.Fatalf("Failed to call add function: %v", err)
  }
  fmt.Println("Result:", result)
}

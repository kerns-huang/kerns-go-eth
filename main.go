// main.go - kerns-go-eth 入口
package main

import (
	"fmt"

	"github.com/ethereum/go-ethereum/common"
)

func main() {
	addr := HexToAddressOrZero("0x0000000000000000000000000000000000000000")
	fmt.Println("go-ethereum loaded, example address:", addr.Hex())
}

// HexToAddressOrZero 将十六进制字符串转为 common.Address，非法时返回零地址
func HexToAddressOrZero(hex string) common.Address {
	if !common.IsHexAddress(hex) {
		return common.Address{}
	}
	return common.HexToAddress(hex)
}

// IsZeroAddress 判断是否为零地址
func IsZeroAddress(addr common.Address) bool {
	return addr == common.Address{}
}

// AddressHex 返回地址的 0x 前缀十六进制字符串
func AddressHex(addr common.Address) string {
	return addr.Hex()
}

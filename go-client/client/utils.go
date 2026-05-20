package client

import (
	"fast-updates-client/logger"
	"fast-updates-client/provider"
	"math/big"
	"time"
)

func WaitForBlock(txQueue *TransactionQueue, blockNum uint64) error {
	start := time.Now()
	warned := false
	for {
		if txQueue.CurrentBlockNum < blockNum {
			if !warned && time.Since(start) > 10*time.Second {
				logger.Warn("WaitForBlock: waiting for block %d for %v (current block: %d)", blockNum, time.Since(start).Round(time.Second), txQueue.CurrentBlockNum)
				warned = true
			}
			time.Sleep(200 * time.Millisecond)
		} else {
			return nil
		}
	}
}

// rawChainPricesToFloats converts prices with decimals to float64 values.
func RawChainValuesToFloats(rawChainValues provider.ValuesDecimals) []float64 {
	floatValues := make([]float64, len(rawChainValues.Feeds))
	for i, feedValue := range rawChainValues.Feeds {
		decimals := big.NewInt(int64(rawChainValues.Decimals[i]))
		exp := decimals.Exp(big.NewInt(10), decimals, nil)
		floatValues[i], _ = big.NewRat(feedValue.Int64(), exp.Int64()).Float64()
	}
	return floatValues
}

func CheckBalances(balances []*big.Int, minBalance float64) bool {
	for _, balance := range balances {
		balanceFloat, _ := balance.Float64()
		if balanceFloat < minBalance {
			return false
		}
	}

	return true
}

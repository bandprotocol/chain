package price

import (
	"errors"

	"github.com/bandprotocol/chain/v3/pkg/obi"
)

const DefaultMultiplier = uint64(1000000000)

type CommonOutput struct {
	Symbols    []string
	Rates      []uint64
	Multiplier uint64
}

type LegacyInput struct {
	Symbols    []string `json:"symbols"`
	Multiplier uint64   `json:"multiplier"`
}

type LegacyOutput struct {
	Rates []uint64 `json:"rates"`
}

type Input struct {
	Symbols            []string
	MinimumSourceCount uint8
}

type Output struct {
	Responses []Response
}

type Response struct {
	Symbol       string
	ResponseCode uint8
	Rate         uint64
}

func DecodeStandardResult(calldata, result []byte) (CommonOutput, error) {
	commonOutput, err := DecodeResult(result)
	if err == nil {
		return commonOutput, nil
	}

	return DecodeLegacyResult(calldata, result)
}

func MustDecodeResult(calldata, result []byte) CommonOutput {
	commonOutput, err := DecodeStandardResult(calldata, result)
	if err != nil {
		panic(err)
	}

	return commonOutput
}

func DecodeLegacyResult(calldata, result []byte) (CommonOutput, error) {
	var legacyInput LegacyInput
	var legacyOutput LegacyOutput

	err := obi.Decode(calldata, &legacyInput)
	if err != nil {
		return CommonOutput{}, err
	}

	if legacyInput.Multiplier == 0 {
		return CommonOutput{}, errors.New("legacy multiplier must be positive")
	}

	err = obi.Decode(result, &legacyOutput)
	if err != nil {
		return CommonOutput{}, err
	}

	if len(legacyInput.Symbols) != len(legacyOutput.Rates) {
		return CommonOutput{}, errors.New("symbols and rates length mismatch")
	}

	return CommonOutput{
		Symbols:    legacyInput.Symbols,
		Rates:      legacyOutput.Rates,
		Multiplier: legacyInput.Multiplier,
	}, nil
}

func DecodeResult(result []byte) (CommonOutput, error) {
	var out Output
	var symbols []string
	var rates []uint64

	err := obi.Decode(result, &out)
	if err != nil {
		return CommonOutput{}, err
	}

	for _, r := range out.Responses {
		if r.ResponseCode != 0 {
			continue
		}

		symbols = append(symbols, r.Symbol)
		rates = append(rates, r.Rate)
	}

	return CommonOutput{
		Symbols:    symbols,
		Rates:      rates,
		Multiplier: DefaultMultiplier,
	}, nil
}

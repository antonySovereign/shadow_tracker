package parser

import (
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"strings"

	"github.com/antonysovereign/shadow_tracker/internal/domain"
	"github.com/antonysovereign/shadow_tracker/pkg/base58"
)

func ParseSwapEvent(logs []string) (*domain.SwapEvent, error) {
	for _, line := range logs {
		if strings.Contains(line, "Program data: ") {
			parts := strings.Split(line, "Program data: ")
			if len(parts) < 2 {
				continue
			}
			base64Str := strings.TrimSpace(parts[1])
			data, err := base64.StdEncoding.DecodeString(base64Str)
			if err != nil {
				continue
			}

			if len(data) < 97 {
				continue
			}

			mintBytes := data[8:40]
			solAmount := binary.LittleEndian.Uint64(data[40:48])
			actualIsBuy := data[56] != 0
			userBytes := data[57:89]
			timestamp := int64(binary.LittleEndian.Uint64(data[89:97]))

			return &domain.SwapEvent{
				WalletAddress: base58.EncodeBase58(userBytes),
				TokenMint:     base58.EncodeBase58(mintBytes),
				IsBuy:         actualIsBuy,
				SolAmount:     solAmount,
				Timestamp:     timestamp,
			}, nil
		}
	}
	return nil, fmt.Errorf("no valid program trade data structure found in logs")
}

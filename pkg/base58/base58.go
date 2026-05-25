package base58

import "math/big"

var b58Alphabet = []byte("123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz")

func EncodeBase58(input []byte) string {
	x := new(big.Int).SetBytes(input)
	base := big.NewInt(58)
	zero := big.NewInt(0)
	mod := new(big.Int)
	var result []byte
	for x.Cmp(zero) > 0 {
		x.DivMod(x, base, mod)
		result = append(result, b58Alphabet[mod.Int64()])
	}
	for _, b := range input {
		if b != 0x00 {
			break
		}
		result = append(result, '1')
	}
	for i, j := 0, len(result)-1; i < j; i, j = i+1, j-1 {
		result[i], result[j] = result[j], result[i]
	}
	return string(result)
}

func DecodeBase58(input string) []byte {
	result := big.NewInt(0)
	base := big.NewInt(58)
	for i := 0; i < len(input); i++ {
		charIndex := -1
		for j, b := range b58Alphabet {
			if input[i] == b {
				charIndex = j
				break
			}
		}
		if charIndex == -1 {
			continue
		}
		result.Mul(result, base)
		result.Add(result, big.NewInt(int64(charIndex)))
	}
	var zeroes []byte
	for i := 0; i < len(input); i++ {
		if input[i] != b58Alphabet[0] {
			break
		}
		zeroes = append(zeroes, 0x00)
	}
	return append(zeroes, result.Bytes()...)
}

func DecodeBase58To32Bytes(input string) []byte {
	decoded := DecodeBase58(input)
	if len(decoded) < 32 {
		padded := make([]byte, 32)
		copy(padded[32-len(decoded):], decoded)
		return padded
	}
	return decoded[:32]
}

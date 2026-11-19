package dcrypto

import (
	"crypto/cipher"
)

func encryptCBC(block cipher.Block, data []byte, IV []byte, pad Padding) ([]byte, error) {
	blockSize := block.BlockSize()
	if len(IV) != blockSize {
		return nil, ErrIVLen
	}
	padded, err := applyPadding(data, blockSize, pad)
	if err != nil {
		return nil, err
	}
	out := make([]byte, len(padded))
	cipher.NewCBCEncrypter(block, IV).CryptBlocks(out, padded)
	return out, nil
}

func decryptCBC(block cipher.Block, data []byte, IV []byte, pad Padding) ([]byte, error) {
	blockSize := block.BlockSize()
	if len(IV) != blockSize {
		return nil, ErrIVLen
	}
	if len(data) == 0 || len(data)%blockSize != 0 {
		return nil, ErrCiphertext
	}
	out := make([]byte, len(data))
	cipher.NewCBCDecrypter(block, IV).CryptBlocks(out, data)
	return removePadding(out, blockSize, pad)
}

func encryptECB(block cipher.Block, data []byte, pad Padding) ([]byte, error) {
	blockSize := block.BlockSize()
	padded, err := applyPadding(data, blockSize, pad)
	if err != nil {
		return nil, err
	}
	out := make([]byte, len(padded))
	for offset := 0; offset < len(padded); offset += blockSize {
		block.Encrypt(out[offset:offset+blockSize], padded[offset:offset+blockSize])
	}
	return out, nil
}

func decryptECB(block cipher.Block, data []byte, pad Padding) ([]byte, error) {
	blockSize := block.BlockSize()
	if len(data) == 0 || len(data)%blockSize != 0 {
		return nil, ErrCiphertext
	}
	out := make([]byte, len(data))
	for offset := 0; offset < len(data); offset += blockSize {
		block.Decrypt(out[offset:offset+blockSize], data[offset:offset+blockSize])
	}
	return removePadding(out, blockSize, pad)
}

func applyPadding(data []byte, blockSize int, pad Padding) ([]byte, error) {
	pad = normalizePadding(pad)
	switch pad {
	case PKCS7:
		return pkcs7Pad(data, blockSize), nil
	case Zero:
		return zeroPad(data, blockSize), nil
	case None:
		if len(data)%blockSize != 0 {
			return nil, ErrPadding
		}
		return data, nil
	default:
		return pkcs7Pad(data, blockSize), nil
	}
}

func removePadding(data []byte, blockSize int, pad Padding) ([]byte, error) {
	pad = normalizePadding(pad)
	switch pad {
	case PKCS7:
		return pkcs7Unpad(data, blockSize)
	case Zero:
		return zeroUnpad(data), nil
	case None:
		return data, nil
	default:
		return pkcs7Unpad(data, blockSize)
	}
}

func zeroPad(data []byte, blockSize int) []byte {
	r := len(data) % blockSize
	if r == 0 {
		return data
	}
	out := make([]byte, len(data)+(blockSize-r))
	copy(out, data)
	return out
}

func zeroUnpad(data []byte) []byte {
	i := len(data) - 1
	for i >= 0 && data[i] == 0 {
		i--
	}
	return data[:i+1]
}

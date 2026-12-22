package hashing

import (
	"crypto/md5"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"hash"
	"io"
	"log/slog"
	"os"
	"path/filepath"
)

type FileHashes struct {
	FileName         string `json:"file_name"`
	Sha256Base64Hash string `json:"sha256_base64_hash"`
	Md5Base64Hash    string `json:"md5_base64_hash"`
}

func NewFileHashes(pathName string) (*FileHashes, error) {
	hashes := &FileHashes{FileName: filepath.Base(pathName)}

	if sha256hash, err := computeSha256Hash(pathName); err != nil {
		return nil, err
	} else {
		hashes.Sha256Base64Hash = sha256hash
	}

	if md5hash, err := computeMd5Hash(pathName); err != nil {
		return nil, err
	} else {
		hashes.Md5Base64Hash = md5hash
	}

	return hashes, nil
}

func (hashes *FileHashes) Match(otherHashes *FileHashes) bool {
	if hashes.FileName != otherHashes.FileName {
		return false
	}

	if hashes.Sha256Base64Hash != otherHashes.Sha256Base64Hash {
		return false
	}

	if hashes.Md5Base64Hash != otherHashes.Md5Base64Hash {
		return false
	}

	return true
}

func (hashes *FileHashes) String() string {
	return fmt.Sprintf("%s,%s,%s", hashes.FileName, hashes.Sha256Base64Hash, hashes.Md5Base64Hash)
}

func computeSha256Hash(fileName string) (string, error) {
	return computeBase64Hash(fileName, sha256.New())
}

func computeMd5Hash(fileName string) (string, error) {
	return computeBase64Hash(fileName, md5.New())
}

func (hashes *FileHashes) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("file_name", hashes.FileName),
		slog.String("sha256_base64_hash", hashes.Sha256Base64Hash),
		slog.String("md5_base64_hash", hashes.Md5Base64Hash),
	)
}

func computeBase64Hash(fileName string, hasher hash.Hash) (string, error) {
	f, err := os.Open(fileName)
	if err != nil {
		return "", err
	}
	defer f.Close()

	if _, err := io.Copy(hasher, f); err != nil {
		return "", err
	}

	return base64.StdEncoding.EncodeToString(hasher.Sum(nil)), nil
}

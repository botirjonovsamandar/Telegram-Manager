package utils

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"

	"golang.org/x/crypto/scrypt"
)

// Encrypted backup container format ("TGCPENC1"):
//
//	[8]  magic
//	[16] scrypt salt
//	[4]  plaintext chunk size (big endian)
//	repeated chunks: [12] nonce | [n+16] AES-256-GCM ciphertext+tag
//
// Each chunk's GCM additional data is its index, so chunks cannot be
// reordered, dropped or duplicated without failing authentication.

var encMagic = []byte("TGCPENC1")

const (
	encSaltSize     = 16
	encChunkSize    = 1 << 20 // 1 MiB plaintext per chunk
	encNonceSize    = 12
	scryptN         = 1 << 15
	scryptR         = 8
	scryptP         = 1
	encKeySize      = 32
)

var ErrWrongPassword = errors.New("wrong password or corrupted archive")

func deriveKey(password string, salt []byte) ([]byte, error) {
	if password == "" {
		return nil, errors.New("password is empty")
	}
	return scrypt.Key([]byte(password), salt, scryptN, scryptR, scryptP, encKeySize)
}

// EncryptFile encrypts src into dst using AES-256-GCM with a key derived
// from password. dst must not exist.
func EncryptFile(src, dst, password string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}

	salt := make([]byte, encSaltSize)
	if _, err := rand.Read(salt); err != nil {
		out.Close()
		return err
	}
	key, err := deriveKey(password, salt)
	if err != nil {
		out.Close()
		return err
	}
	gcm, err := newGCM(key)
	if err != nil {
		out.Close()
		return err
	}

	header := make([]byte, 0, len(encMagic)+encSaltSize+4)
	header = append(header, encMagic...)
	header = append(header, salt...)
	header = binary.BigEndian.AppendUint32(header, uint32(encChunkSize))
	if _, err := out.Write(header); err != nil {
		out.Close()
		return err
	}

	buf := make([]byte, encChunkSize)
	var index uint64
	for {
		n, rerr := io.ReadFull(in, buf)
		if n > 0 {
			nonce := make([]byte, encNonceSize)
			if _, err := rand.Read(nonce); err != nil {
				out.Close()
				return err
			}
			aad := binary.BigEndian.AppendUint64(nil, index)
			sealed := gcm.Seal(nil, nonce, buf[:n], aad)
			if _, err := out.Write(nonce); err != nil {
				out.Close()
				return err
			}
			if _, err := out.Write(sealed); err != nil {
				out.Close()
				return err
			}
			index++
		}
		if rerr == io.EOF || rerr == io.ErrUnexpectedEOF {
			break
		}
		if rerr != nil {
			out.Close()
			return rerr
		}
	}
	return out.Close()
}

// DecryptFile decrypts a TGCPENC1 container into dst. dst must not exist.
func DecryptFile(src, dst, password string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	header := make([]byte, len(encMagic)+encSaltSize+4)
	if _, err := io.ReadFull(in, header); err != nil {
		return fmt.Errorf("not an encrypted backup: %w", err)
	}
	if string(header[:len(encMagic)]) != string(encMagic) {
		return errors.New("not an encrypted backup (bad magic)")
	}
	salt := header[len(encMagic) : len(encMagic)+encSaltSize]
	chunkSize := binary.BigEndian.Uint32(header[len(encMagic)+encSaltSize:])
	if chunkSize == 0 || chunkSize > 1<<26 {
		return errors.New("invalid chunk size in encrypted backup")
	}

	key, err := deriveKey(password, salt)
	if err != nil {
		return err
	}
	gcm, err := newGCM(key)
	if err != nil {
		return err
	}

	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}

	sealedBuf := make([]byte, int(chunkSize)+gcm.Overhead())
	nonce := make([]byte, encNonceSize)
	var index uint64
	for {
		if _, err := io.ReadFull(in, nonce); err == io.EOF {
			break
		} else if err != nil {
			out.Close()
			os.Remove(dst)
			return ErrWrongPassword
		}
		n, err := io.ReadFull(in, sealedBuf)
		if err != nil && err != io.ErrUnexpectedEOF {
			out.Close()
			os.Remove(dst)
			return ErrWrongPassword
		}
		if n <= gcm.Overhead() {
			out.Close()
			os.Remove(dst)
			return ErrWrongPassword
		}
		aad := binary.BigEndian.AppendUint64(nil, index)
		plain, oerr := gcm.Open(nil, nonce, sealedBuf[:n], aad)
		if oerr != nil {
			out.Close()
			os.Remove(dst)
			return ErrWrongPassword
		}
		if _, err := out.Write(plain); err != nil {
			out.Close()
			os.Remove(dst)
			return err
		}
		index++
	}
	return out.Close()
}

func newGCM(key []byte) (cipher.AEAD, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

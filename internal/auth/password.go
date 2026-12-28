package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"golang.org/x/crypto/argon2"
)

const (
	argonMemory            uint32 = 64 * 1024
	argonIterations        uint32 = 3
	argonParallelism       uint8  = 2
	argonSaltLength               = 16
	argonKeyLength         uint32 = 32
	maxPasswordBytes              = 1024
	generatedPasswordBytes        = 32
)

type argonParams struct {
	memory      uint32
	iterations  uint32
	parallelism uint8
	salt        []byte
	hash        []byte
}

// GeneratePassword returns a 256-bit cryptographically random, URL-safe password.
func GeneratePassword() (string, error) {
	buf := make([]byte, generatedPasswordBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate password: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

// HashPassword encodes a password as an Argon2id PHC string.
func HashPassword(password string) (string, error) {
	if password == "" {
		return "", errors.New("password must not be empty")
	}
	if len(password) > maxPasswordBytes {
		return "", errors.New("password is too long")
	}
	salt := make([]byte, argonSaltLength)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("generate salt: %w", err)
	}
	hash := argon2.IDKey([]byte(password), salt, argonIterations, argonMemory, argonParallelism, argonKeyLength)
	b64 := base64.RawStdEncoding
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, argonMemory, argonIterations, argonParallelism,
		b64.EncodeToString(salt), b64.EncodeToString(hash)), nil
}

// ValidatePasswordHash verifies that encoded is a supported Argon2id PHC string.
func ValidatePasswordHash(encoded string) error {
	_, err := decodeHash(encoded)
	return err
}

// VerifyPassword checks a password against an encoded Argon2id PHC string.
func VerifyPassword(encoded, password string) (bool, error) {
	if len(password) > maxPasswordBytes {
		return false, nil
	}
	params, err := decodeHash(encoded)
	if err != nil {
		return false, err
	}
	key := argon2.IDKey([]byte(password), params.salt, params.iterations, params.memory, params.parallelism, uint32(len(params.hash)))
	return subtle.ConstantTimeCompare(key, params.hash) == 1, nil
}

func decodeHash(encoded string) (*argonParams, error) {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[0] != "" || parts[1] != "argon2id" {
		return nil, errors.New("unsupported password hash format")
	}
	if parts[2] != fmt.Sprintf("v=%d", argon2.Version) {
		return nil, errors.New("unsupported argon2 version")
	}
	var memory, iterations uint32
	var parallelism uint8
	for _, item := range strings.Split(parts[3], ",") {
		kv := strings.SplitN(item, "=", 2)
		if len(kv) != 2 {
			return nil, errors.New("invalid argon2 parameters")
		}
		switch kv[0] {
		case "m":
			v, err := strconv.ParseUint(kv[1], 10, 32)
			if err != nil {
				return nil, errors.New("invalid argon2 memory parameter")
			}
			memory = uint32(v)
		case "t":
			v, err := strconv.ParseUint(kv[1], 10, 32)
			if err != nil {
				return nil, errors.New("invalid argon2 iterations parameter")
			}
			iterations = uint32(v)
		case "p":
			v, err := strconv.ParseUint(kv[1], 10, 8)
			if err != nil {
				return nil, errors.New("invalid argon2 parallelism parameter")
			}
			parallelism = uint8(v)
		default:
			return nil, errors.New("unknown argon2 parameter")
		}
	}
	if memory < 8*1024 || memory > 512*1024 || iterations < 1 || iterations > 10 || parallelism < 1 || parallelism > 8 {
		return nil, errors.New("argon2 parameters are outside supported bounds")
	}
	b64 := base64.RawStdEncoding
	salt, err := b64.DecodeString(parts[4])
	if err != nil || len(salt) < 8 || len(salt) > 64 {
		return nil, errors.New("invalid password hash salt")
	}
	hash, err := b64.DecodeString(parts[5])
	if err != nil || len(hash) < 16 || len(hash) > 64 {
		return nil, errors.New("invalid password hash value")
	}
	return &argonParams{memory: memory, iterations: iterations, parallelism: parallelism, salt: salt, hash: hash}, nil
}

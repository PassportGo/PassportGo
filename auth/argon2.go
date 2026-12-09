// auth/argon2.go
package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

// Parâmetros recomendados (OWASP 2026, perfil servidor moderno)
const (
	argonTime    = 3
	argonMemory  = 64 * 1024 // 64 MiB em KiB
	argonThreads = 4
	argonKeyLen  = 32
	argonSaltLen = 16
)

var (
	ErrInvalidHash         = errors.New("hash invalido")
	ErrIncompatibleVersion = errors.New("versao do argon2 incompativel")
)

// HashPassword gera o hash Argon2id e retorna a string PHC.
func HashPassword(password string) (string, error) {
	salt := make([]byte, argonSaltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}

	hash := argon2.IDKey(
		[]byte(password),
		salt,
		argonTime,
		argonMemory,
		argonThreads,
		argonKeyLen,
	)

	// Formato PHC: $argon2id$v=19$m=65536,t=3,p=4$salt$hash
	encodedSalt := base64.RawStdEncoding.EncodeToString(salt)
	encodedHash := base64.RawStdEncoding.EncodeToString(hash)

	return fmt.Sprintf(
		"$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, argonMemory, argonTime, argonThreads,
		encodedSalt, encodedHash,
	), nil
}

// VerifyPassword compara a senha com o hash PHC em tempo constante.
func VerifyPassword(password, encodedHash string) (bool, error) {
	parts := strings.Split(encodedHash, "$")
	if len(parts) != 6 {
		return false, ErrInvalidHash
	}

	var version int
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil {
		return false, ErrInvalidHash
	}
	if version != argon2.Version {
		return false, ErrIncompatibleVersion
	}

	var memory, time uint32
	var threads uint8
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &time, &threads); err != nil {
		return false, ErrInvalidHash
	}

	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return false, ErrInvalidHash
	}
	hash, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		return false, ErrInvalidHash
	}

	// Recalcula com os MESMOS parâmetros que estão no hash (tuning futuro não quebra hashes antigos)
	// O hash do Argon2id SEMPRE tem argonKeyLen bytes. Se tiver outro tamanho, é adulterado.
	if len(hash) != argonKeyLen {
		return false, ErrInvalidHash
	}
	comparison := argon2.IDKey(
		[]byte(password), salt,
		time, memory, threads,
		uint32(argonKeyLen), // ← constante, não len()
	)

	if subtle.ConstantTimeCompare(hash, comparison) == 1 {
		return true, nil
	}
	return false, nil
}

package external

type HashSalt struct {
	Hash []byte
	Salt []byte
}

type PasswordHash interface {
	GenerateHash(password, salt []byte) (*HashSalt, error)
	Compare(hash, salt, password []byte) error
}

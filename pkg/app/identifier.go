package app

import (
	"crypto/rand"
	"encoding/base32"
	"encoding/binary"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"
)

// Encoding is lower-case base32 with no padding used for encoding and decoding strings representation of identifier values
var Encoding = base32.NewEncoding("abcdefghijklmnopqrstuvwxyz234567").WithPadding(base32.NoPadding)

// Endianness is used to encode and decode integer representations of identifier values
var Endianness = binary.BigEndian

// Identifier stores a 64-bit primary key value for a stored object
type Identifier [8]byte

// GenerateID generates a new random Identifier
func GenerateID() (id Identifier) {
	rand.Read(id[:])
	return
}

// NewID loads an Identifier from an int64
func NewID(value int64) (id Identifier) {
	Endianness.PutUint64(id[:], uint64(value))
	return
}

// ParseID decodes a base32 representation of an Identifier
func ParseID(str string) (id Identifier, err error) {
	buf, err := Encoding.DecodeString(str)
	if err != nil {
		return
	}

	if len(buf) != 8 {
		return id, fmt.Errorf("Invalid identifier length: expected 8 bytes, received %d (%q)", len(buf), str)
	}

	copy(id[:], buf)
	return
}

// String encodes the Identifier to a base32 string
func (id Identifier) String() string {
	return Encoding.EncodeToString(id[:])
}

// MarshalText implements encoding.TextMarshaler for Identifiers
func (id Identifier) MarshalText() (out []byte, _ error) {
	out = Encoding.AppendEncode(out, id[:])
	return
}

// UnmarshalText implements encoding.TextUnmarshaler for Identifiers
func (id *Identifier) UnmarshalText(text []byte) (err error) {
	var buf []byte
	buf, err = Encoding.AppendDecode(buf, text)
	if err != nil {
		return
	}

	if len(buf) != 8 {
		return fmt.Errorf("Invalid identifier length: expected 8 bytes, received %d (%q)", len(buf), string(text))
	}

	copy(id[:], buf)
	return
}

// Int64 returns a big-endian encoded int64 representation of the Identifier
func (id Identifier) Int64() (out int64) {
	return int64(Endianness.Uint64(id[:]))
}

// Int8t returns a pgtype.Int8 wrapping the int64 representation of the Identifier
func (id Identifier) Int8t() pgtype.Int8 {
	return pgtype.Int8{Int64: id.Int64(), Valid: true}
}

package domain

import (
	"fmt"
	"strconv"
	"time"

	"github.com/c2h5oh/hide"
)

type TimeStamps struct {
	CreatedAt time.Time  `db:"created_at"`
	UpdatedAt time.Time  `db:"updated_at"`
	DeletedAt *time.Time `db:"deleted_at"`
}

type Id uint64

func (id Id) MarshalJSON() ([]byte, error) {
	obfuscated := hide.Default.Uint64Obfuscate(uint64(id))
	return fmt.Appendf(nil, `%d`, obfuscated), nil
}

func (id *Id) UnmarshalJSON(data []byte) error {
	str := string(data)
	decoded, err := strconv.ParseUint(str, 10, 64)
	if err != nil {
		return err
	}
	deobfuscated := hide.Default.Uint64Deobfuscate(decoded)
	*id = Id(deobfuscated)
	return nil
}

func (id *Id) UnmarshalParam(param string) error {
	decoded, err := strconv.ParseUint(param, 10, 64)
	if err != nil {
		return err
	}
	deobfuscated := hide.Default.Uint64Deobfuscate(decoded)
	*id = Id(deobfuscated)
	return nil
}
